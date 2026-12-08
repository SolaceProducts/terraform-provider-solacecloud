package service

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"terraform-provider-solacecloud/internal/model"
	"terraform-provider-solacecloud/internal/provider/apiclient"
	"terraform-provider-solacecloud/internal/provider/connectionendpoint"
	"terraform-provider-solacecloud/internal/shared"
	"terraform-provider-solacecloud/internal/util"
	"terraform-provider-solacecloud/missioncontrol"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Error message constants
const (
	errReadingDefaultConnectionEndpoint = "Error Reading Default Connection Endpoint"
	errServiceHasNoBroker               = "Service Has No Broker"
)

// Ensure provider defined types fully satisfy framework interfaces.
func (r *ServiceResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	providerConfig := req.ProviderData.(shared.ProviderConfig)

	//r.APIClient = providerConfig.APIClient
	r.APIClient = apiclient.NewRetryableClient(providerConfig.APIClient, 3, 10)
	r.APIPollingInterval = providerConfig.APIPollingInterval
	r.endpointManager = connectionendpoint.NewEndpointManager(r.APIClient, r.APIPollingInterval)
}

func (r *ServiceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ServiceResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	///////////////////////////////////////////////
	// Send SCService Create Request
	///////////////////////////////////////////////
	varServiceBody := r.buildCreateServiceRequest(ctx, &data)

	apiClientCreateResp, err := r.APIClient.CreateServiceWithResponse(ctx, varServiceBody)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error calling Solace Cloud API",
			"Could not create/get service, unexpected error: "+err.Error(),
		)
		return
	}

	errorHandler := shared.NewMissionControlErrorResponseAdaptor(
		http.StatusAccepted,
		apiClientCreateResp.Body,
		apiClientCreateResp.HTTPResponse,
		apiClientCreateResp.JSON400,
		apiClientCreateResp.JSON401,
		apiClientCreateResp.JSON403,
		nil, // JSON404 not available for CreateServiceResponse
		apiClientCreateResp.JSON503,
	)
	if errorHandler.HandleError(&resp.Diagnostics) {
		return
	}

	tflog.Trace(ctx, fmt.Sprintf("Service CREATED Http Response body: %s", apiClientCreateResp.Body))

	var resData = apiClientCreateResp.JSON202.Data
	var serviceResourceID = *resData.ResourceId

	data.Id = types.StringValue(serviceResourceID)

	tflog.Info(ctx, fmt.Sprintf("Service Resource ID: %s", serviceResourceID))

	// The service exists from here on. Record it now, so a create that does not complete is kept
	// in state (Terraform marks it tainted) and the next apply or destroy deletes it.
	resp.Diagnostics.Append(saveAcceptedService(ctx, &resp.State, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.waitForServiceCreation(ctx, serviceResourceID)...)
	if resp.Diagnostics.HasError() {
		resp.Diagnostics.AddWarning("Service Kept in State as Tainted",
			fmt.Sprintf("Service %s was created but did not complete. Terraform keeps it in the state as tainted: "+
				"the next terraform apply deletes it and creates a new one, and terraform destroy deletes it.", serviceResourceID))
		return
	}

	var assumedState ServiceResourceModel
	assumedState.Id = types.StringValue(serviceResourceID)
	diags := r.readDataInternal(ctx, &assumedState, &data)
	resp.Diagnostics.Append(*diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A service package that always enables DMR ignores dmr_enabled = false at creation. The
	// update below then disables DMR so the service matches the configuration; say so first.
	warnWhenServicePackageIgnoredDmr(&data, assumedState.DmrEnabled, &resp.Diagnostics)

	///////////////////////////////////////////////
	// After SCService creation has been COMPLETED
	// Apply what the create request cannot carry (owner, lock, DMR, mate-link, endpoint)
	///////////////////////////////////////////////

	// Create never rotates: the first readDataInternal has already copied the planned rotation
	// block into state, so the trigger is unchanged and the first trigger is only recorded.
	_, updateDiags := r.updateInternal(ctx, &assumedState, &data)
	resp.Diagnostics.Append(updateDiags...)
	if resp.Diagnostics.HasError() {
		// The service exists. Record it so Terraform tracks it (as tainted) instead of leaking it.
		resp.Diagnostics.Append(resp.State.Set(ctx, assumedState)...)
		return
	}

	// Read the updated service to data after potential updates and endpoint creation
	diags = r.readDataInternal(ctx, &assumedState, &data)
	resp.Diagnostics.Append(*diags...)
	if resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, assumedState)...)
		return
	}

	verifyDmrMatchesPlan(&data, assumedState.DmrEnabled, &resp.Diagnostics)
	verifyMateLinkMatchesPlan(&data, assumedState.MateLinkEncryption, &resp.Diagnostics)

	// update state with data
	resp.Diagnostics.Append(resp.State.Set(ctx, assumedState)...)
	tflog.Trace(ctx, "##### Created Solace Cloud Resources #####")
}

// buildCreateServiceRequest maps the planned attributes to the create request body.
func (r *ServiceResource) buildCreateServiceRequest(ctx context.Context, data *ServiceResourceModel) missioncontrol.CreateServiceRequest {
	varServiceBody := missioncontrol.CreateServiceRequest{
		Name:         data.Name.ValueString(),
		DatacenterId: data.DatacenterId.ValueString(),
	}

	// Add default connection endpoint if configured for service create (POST request)
	if defaultEndpoint := r.buildConnectionEndpointRequest(ctx, data); defaultEndpoint != nil {
		varServiceBody.ServiceConnectionEndpoints = &[]missioncontrol.ConnectionEndpoint{*defaultEndpoint}
	}
	if util.IsKnown(data.MateLinkEncryption) {
		varServiceBody.RedundancyGroupSslEnabled = data.MateLinkEncryption.ValueBoolPointer()
	}
	if util.IsKnown(data.MessageVpnName) {
		varServiceBody.MsgVpnName = data.MessageVpnName.ValueStringPointer()
	}
	if util.IsKnown(data.MaxSpoolUsage) {
		maxSpoolUsage := int32(data.MaxSpoolUsage.ValueInt64())
		varServiceBody.MaxSpoolUsage = &maxSpoolUsage
	}
	if util.IsKnown(data.EventBrokerVersion) {
		varServiceBody.EventBrokerVersion = data.EventBrokerVersion.ValueStringPointer()
	}
	if util.IsKnown(data.ClusterName) {
		varServiceBody.ClusterName = data.ClusterName.ValueStringPointer()
	}
	if util.IsKnown(data.DmrEnabled) {
		varServiceBody.DmrEnabled = data.DmrEnabled.ValueBoolPointer()
	}
	if util.IsKnown(data.CustomRouterName) {
		varServiceBody.CustomRouterName = data.CustomRouterName.ValueStringPointer()
	}
	if util.IsKnown(data.ServiceClassId) {
		varServiceBody.ServiceClassId = missioncontrol.ServiceClassId(data.ServiceClassId.ValueString())
	}
	if util.IsKnown(data.EnvironmentId) {
		varServiceBody.EnvironmentId = data.EnvironmentId.ValueStringPointer()
	}
	if util.IsKnown(data.Locked) {
		varServiceBody.Locked = data.Locked.ValueBoolPointer()
	}
	return varServiceBody
}

// saveAcceptedService records the id and the required attributes of a service whose create was
// accepted. Every other attribute stays null until the service is read back. custom_router_name
// is kept too, because its plan modifier rejects any change from the state, null included.
func saveAcceptedService(ctx context.Context, state *tfsdk.State, plan *ServiceResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	diags.Append(state.SetAttribute(ctx, path.Root("id"), plan.Id)...)
	diags.Append(state.SetAttribute(ctx, path.Root("name"), plan.Name)...)
	diags.Append(state.SetAttribute(ctx, path.Root("datacenter_id"), plan.DatacenterId)...)
	if util.IsKnown(plan.CustomRouterName) {
		diags.Append(state.SetAttribute(ctx, path.Root("custom_router_name"), plan.CustomRouterName)...)
	}
	return diags
}

// waitForServiceCreation polls the service until its creationState is COMPLETED.
func (r *ServiceResource) waitForServiceCreation(ctx context.Context, serviceResourceID string) diag.Diagnostics {
	var diags diag.Diagnostics
	//Send Empty Params, we only need basic Info
	createServParam := missioncontrol.GetServiceParams{}

	for {
		apiClientStatusResp, err := r.APIClient.GetServiceWithResponse(ctx, serviceResourceID, &createServParam)
		if err != nil {
			diags.AddError(
				"Failed to get service while waiting for service creation to complete.",
				fmt.Sprintf("Could not get the status of service %s: %s", serviceResourceID, err),
			)
			return diags
		}

		if apiClientStatusResp.StatusCode() != http.StatusOK {
			addCreationStatusError(&diags, apiClientStatusResp.StatusCode())
			return diags
		}

		var SCServiceStatus = *apiClientStatusResp.JSON200.Data.CreationState

		tflog.Trace(ctx, fmt.Sprintf("Service STATUS Http Response body: %s", apiClientStatusResp.Body))

		if SCServiceStatus == missioncontrol.FAILED {
			diags.AddError(
				"Resource Creation FAILED",
				fmt.Sprintf("Received creationState as: %s from the GetService API Request", SCServiceStatus),
			)
			return diags
		}
		if SCServiceStatus == missioncontrol.COMPLETED {
			tflog.Info(ctx, fmt.Sprintf("Service Status reported as %s, finished Waiting", missioncontrol.OperationStatusSUCCEEDED))
			return diags
		}

		tflog.Info(ctx, fmt.Sprintf("Waiting for Service Status: %s to Complete", SCServiceStatus))
		time.Sleep(time.Duration(r.APIPollingInterval) * time.Second)
	}
}

func addCreationStatusError(diags *diag.Diagnostics, statusCode int) {
	if statusCode == http.StatusUnauthorized {
		diags.AddError(
			"Authentication Failed During Service Status Check",
			"Received HTTP 401 Unauthorized while checking service creation status. "+
				"This may indicate that your API token has expired or been revoked during the service creation process. "+
				"Verify your authentication configuration and try again.",
		)
		return
	}
	diags.AddError(
		"Failed to get service while waiting for service creation to complete.",
		fmt.Sprintf("Expected HTTP 200 but received %d while waiting for service to complete", statusCode),
	)
}

// Reads the data and sets the data on the "data" object. if DefaultEndpointIsDefined, then reads and sets that also.
func (r *ServiceResource) readDataInternal(ctx context.Context, currentState *ServiceResourceModel, initialPlan *ServiceResourceModel) *diag.Diagnostics {
	serviceResourceID := currentState.Id.ValueString()
	varExpand := []missioncontrol.GetServiceParamsExpand{missioncontrol.GetServiceParamsExpandBroker}
	varExpand = append(varExpand, missioncontrol.GetServiceParamsExpandServiceConnectionEndpoints)
	varExpand = append(varExpand, missioncontrol.GetServiceParamsExpandMessageSpoolDetails)
	getCredServParam := missioncontrol.GetServiceParams{Expand: &varExpand}
	diagnostics := diag.Diagnostics{}

	apiClientGetCredResp, err := r.APIClient.GetServiceWithResponse(ctx, serviceResourceID, &getCredServParam)
	if err != nil {
		diagnostics.AddError("Error Reading Service", fmt.Sprintf("Could not read service %s: %s", serviceResourceID, err))
		return &diagnostics
	}

	errorHandler := shared.NewMissionControlErrorResponseAdaptor(
		http.StatusOK,
		apiClientGetCredResp.Body,
		apiClientGetCredResp.HTTPResponse,
		nil,
		apiClientGetCredResp.JSON401,
		apiClientGetCredResp.JSON403,
		apiClientGetCredResp.JSON404,
		apiClientGetCredResp.JSON503,
	)

	if errorHandler.HandleError(&diagnostics) {
		return &diagnostics
	}

	tflog.Trace(ctx, fmt.Sprintf("SC Service Broker Details Http Response body: %s", apiClientGetCredResp.Body))

	var diags diag.Diagnostics
	var respData = apiClientGetCredResp.JSON200.Data
	tflog.Info(ctx, fmt.Sprintf("Response Data: %+v", respData))

	var respBroker = respData.Broker
	if !hasMessageVpn(respBroker) {
		// A service whose create FAILED can have no broker or Message VPN yet.
		diagnostics.AddError(errServiceHasNoBroker, fmt.Sprintf("Service %s has no broker details (creationState: %s).",
			serviceResourceID, creationStateOf(respData)))
		return &diagnostics
	}

	var respMsgVPN = (*respBroker.MsgVpns)[0]

	// Check if MissionControlManagerLoginCredential is available
	var managerManagementCredential basetypes.ObjectValue
	if respMsgVPN.MissionControlManagerLoginCredential == nil {
		tflog.Warn(ctx, "MissionControlManagerLoginCredential is not supported in this broker version. Setting null credentials.")
		managerManagementCredential = types.ObjectNull(model.BasicAuthCredentialObjectType().AttrTypes)
	} else {
		var diags diag.Diagnostics
		managerManagementCredential, diags = model.BasicAuthCredentialModel{
			Username: types.StringValue(*respMsgVPN.MissionControlManagerLoginCredential.Username),
			Password: types.StringValue(*respMsgVPN.MissionControlManagerLoginCredential.Password),
		}.ToObjectValue()
		diagnostics.Append(diags...)
		if diagnostics.HasError() {
			return &diagnostics
		}
	}

	editorManagementCredential, diags := model.BasicAuthCredentialModel{
		Username: types.StringValue(*respMsgVPN.ManagementAdminLoginCredential.Username),
		Password: types.StringValue(*respMsgVPN.ManagementAdminLoginCredential.Password),
	}.ToObjectValue()
	diagnostics.Append(diags...)
	if diagnostics.HasError() {
		return &diagnostics
	}

	viewerManagementCredential, diags := model.BasicAuthCredentialModel{
		Username: types.StringValue(*respData.Broker.ManagementReadOnlyLoginCredential.Username),
		Password: types.StringValue(*respData.Broker.ManagementReadOnlyLoginCredential.Password),
	}.ToObjectValue()
	diagnostics.Append(diags...)
	if diagnostics.HasError() {
		return &diagnostics
	}

	messagingClientCredential, diags := model.BasicAuthCredentialModel{
		Username: types.StringValue(*respMsgVPN.ServiceLoginCredential.Username),
		Password: types.StringValue(*respMsgVPN.ServiceLoginCredential.Password),
	}.ToObjectValue()
	diagnostics.Append(diags...)
	if diagnostics.HasError() {
		return &diagnostics
	}

	// Check if the broker has a DMR cluster. Services created with DMR off have no cluster object.
	var dmrClusterInfo basetypes.ObjectValue
	if respBroker.Cluster == nil {
		tflog.Info(ctx, "Broker has no DMR cluster (DMR is off). Setting null DMR cluster attributes.")
		dmrClusterInfo = types.ObjectNull(model.DmrClusterInfoObjectType().AttrTypes)
	} else {
		supportedDmrAuthenticationModes, diags := types.ListValueFrom(ctx, types.StringType, respBroker.Cluster.SupportedAuthenticationMode)
		diagnostics.Append(diags...)
		if diagnostics.HasError() {
			return &diagnostics
		}

		dmrClusterInfo, diags = model.DmrClusterInfoModel{
			Name:                         types.StringValue(*respBroker.Cluster.Name),
			Password:                     types.StringValue(*respBroker.Cluster.Password),
			RemoteAddress:                types.StringValue(*respBroker.Cluster.RemoteAddress),
			PrimaryRouterName:            types.StringValue(*respBroker.Cluster.PrimaryRouterName),
			SupportedAuthenticationModes: supportedDmrAuthenticationModes,
		}.ToObjectValue()
		diagnostics.Append(diags...)
		if diagnostics.HasError() {
			return &diagnostics
		}
	}

	messageVpn := model.MessageVpnModel{
		Name:                            types.StringValue(*respMsgVPN.MsgVpnName),
		AuthenticationBasicEnabled:      types.BoolValue(*respMsgVPN.AuthenticationBasicEnabled),
		AuthenticationBasicType:         types.StringValue(string(*respMsgVPN.AuthenticationBasicType)),
		AuthenticationClientCertEnabled: types.BoolValue(*respMsgVPN.AuthenticationClientCertEnabled),
		AuthenticationClientCertValidateDateEnabled: types.BoolValue(*respMsgVPN.AuthenticationClientCertValidateDateEnabled),
		MaxConnectionCount:                          types.Int64Value(int64(*respMsgVPN.MaxConnectionCount)),
		MaxEgressFlowCount:                          types.Int64Value(int64(*respMsgVPN.MaxEgressFlowCount)),
		MaxEndpointCount:                            types.Int64Value(int64(*respMsgVPN.MaxEndpointCount)),
		MaxIngressFlowCount:                         types.Int64Value(int64(*respMsgVPN.MaxIngressFlowCount)),
		MaxMsgSpoolUsage:                            types.Int64Value(int64(*respMsgVPN.MaxMsgSpoolUsage)),
		MaxSubscriptionCount:                        types.Int64Value(int64(*respMsgVPN.MaxSubscriptionCount)),
		MaxTransactedSessionCount:                   types.Int64Value(int64(*respMsgVPN.MaxTransactedSessionCount)),
		MaxTransactionCount:                         types.Int64Value(int64(*respMsgVPN.MaxTransactionCount)),
		TruststoreUri:                               types.StringPointerValue(respMsgVPN.TruststoreUri),
		ManagerManagementCredential:                 managerManagementCredential,
		EditorManagementCredential:                  editorManagementCredential,
		ViewerManagementCredential:                  viewerManagementCredential,
		MessagingClientCredential:                   messagingClientCredential,
	}
	currentState.MessageVpn, diags = messageVpn.ToObjectValue()
	diagnostics.Append(diags...)
	if diagnostics.HasError() {
		return &diagnostics
	}

	currentState.DatacenterId = types.StringValue(*respData.DatacenterId)
	currentState.ServiceClassId = types.StringValue(string(*respData.ServiceClassId))
	currentState.Name = types.StringValue(*respData.Name)
	currentState.EventBrokerVersion = types.StringValue(respData.EventBrokerServiceVersion)
	currentState.MessageVpnName = types.StringPointerValue(respMsgVPN.MsgVpnName)
	currentState.MaxSpoolUsage = types.Int64Value(int64(*respBroker.MaxSpoolUsage))
	currentState.Locked = types.BoolPointerValue(respData.Locked)
	currentState.EnvironmentId = types.StringPointerValue(respData.EnvironmentId)
	currentState.MateLinkEncryption = types.BoolPointerValue(respBroker.RedundancyGroupSslEnabled)
	currentState.OwnedBy = types.StringValue(*respData.OwnedBy)
	currentState.DmrClusterInfo = dmrClusterInfo
	currentState.DmrEnabled = types.BoolValue(respBroker.Cluster != nil)
	if respBroker.Cluster == nil {
		currentState.ClusterName = types.StringNull()
		// custom_router_name is Optional and not Computed: without a cluster there is
		// nothing to derive it from, so carry the planned value through on Create/Update.
		if initialPlan != nil {
			currentState.CustomRouterName = initialPlan.CustomRouterName
		}
	} else {
		currentState.ClusterName = types.StringPointerValue(respBroker.Cluster.Name)
		name := determineCustomRouterName(respBroker.Cluster.PrimaryRouterName)
		if name != "" {
			currentState.CustomRouterName = types.StringValue(name)
		}
	}
	// broker_password_rotation is configuration only; the API does not report it. Take it from
	// the plan on Create/Update. On refresh (no plan) the prior state is kept.
	if initialPlan != nil {
		currentState.BrokerPasswordRotation = initialPlan.BrokerPasswordRotation
	}
	// A zero-value ObjectValue has no attribute types, which means nothing has set this attribute.
	// Store a typed null instead, because an object without a type cannot be saved to state.
	if len(currentState.BrokerPasswordRotation.AttributeTypes(ctx)) == 0 {
		currentState.BrokerPasswordRotation = types.ObjectNull(brokerPasswordRotationAttrTypes())
	}
	readDefaultDiags := r.readDefaultConnectionEndpoint(ctx, currentState, initialPlan)
	diagnostics.Append(*readDefaultDiags...)
	if diagnostics.HasError() {
		return &diagnostics
	}
	tflog.Info(ctx, fmt.Sprintf("ResourceId: %s - ResourceVPNName: %s - ResourceServiceClass: %s - ResourceDatacenterId: %s - ",
		serviceResourceID,
		*respMsgVPN.MsgVpnName,
		*apiClientGetCredResp.JSON200.Data.ServiceClassId,
		*apiClientGetCredResp.JSON200.Data.DatacenterId))
	return &diagnostics
}

// updates the ConnectionEndpoint state.
func (r *ServiceResource) readDefaultConnectionEndpoint(ctx context.Context,
	currentState *ServiceResourceModel,
	initialPlan *ServiceResourceModel,
) *diag.Diagnostics {
	var resp diag.Diagnostics

	createOrUpdateOperation := initialPlan != nil

	// if it is not readonly, and the initial plan does not have a default connection endpoint, skip
	if createOrUpdateOperation && !util.IsKnown(initialPlan.ConnectionEndpoint) {
		currentState.ConnectionEndpoint = types.ObjectNull(model.NestedConnectionEndpointTypes())
		return &diag.Diagnostics{}
	}

	// if it is readonly, and the current state does not have a default connection endpoint, skip
	if !createOrUpdateOperation && !util.IsKnown(currentState.ConnectionEndpoint) {
		currentState.ConnectionEndpoint = types.ObjectNull(model.NestedConnectionEndpointTypes())
		return &diag.Diagnostics{}
	}

	id, diagnostics, done := r.findEndpointId(ctx, currentState, initialPlan, createOrUpdateOperation, resp)
	if done {
		return diagnostics
	}

	endpoint := r.endpointManager.GetEndpointById(ctx, currentState.Id.ValueString(), id, &resp)
	if resp.HasError() {
		return &resp
	}
	if endpoint == nil {
		resp.AddError(errReadingDefaultConnectionEndpoint, fmt.Sprintf("Could not read default connection endpoint %s", id))
		return &resp
	}
	// convert to default endpoint
	portsObject, diags := model.ToObjectValue(endpoint.Ports)
	if diags.HasError() {
		return &diags
	}
	defaultConnectionEndpointModel := model.NestedConnectionEndpointModel{
		Id:             types.StringPointerValue(endpoint.Id),
		ServiceId:      types.StringPointerValue(currentState.Id.ValueStringPointer()),
		Name:           types.StringValue(endpoint.Name),
		Description:    types.StringPointerValue(endpoint.Description),
		AccessType:     types.StringValue(string(endpoint.AccessType)),
		K8SServiceType: types.StringValue(string(*endpoint.K8sServiceType)),
		K8SServiceId:   types.StringPointerValue(endpoint.K8sServiceId),
		Ports:          portsObject,
	}

	currentState.ConnectionEndpoint, diags = defaultConnectionEndpointModel.ToObjectValue()
	resp.Append(diags...)
	if resp.HasError() {
		return &resp
	}

	return &diag.Diagnostics{}
}

func (r *ServiceResource) findEndpointId(ctx context.Context, currentState *ServiceResourceModel, initialPlan *ServiceResourceModel, createOrUpdateOperation bool, resp diag.Diagnostics) (string, *diag.Diagnostics, bool) {
	var id string
	if createOrUpdateOperation {
		// needs to fetch connection endpoints
		name := initialPlan.ConnectionEndpoint.Attributes()["name"].(types.String).ValueString()
		endpoint := r.endpointManager.FindEndpointByName(ctx, currentState.Id.ValueString(), name, &resp)
		if resp.HasError() {
			return "", &resp, true
		}
		if endpoint == nil {
			resp.AddError(errReadingDefaultConnectionEndpoint, fmt.Sprintf("Could not find default connection endpoint with name %s", name))
			return "", &resp, true
		}
		id = *endpoint.Id
	} else {
		id = currentState.ConnectionEndpoint.Attributes()["id"].(types.String).ValueString()
		if id == "" {
			resp.AddError(errReadingDefaultConnectionEndpoint, "Default connection endpoint id is not set in state.")
			return "", &resp, true
		}
	}
	return id, nil, false
}

func hasMessageVpn(broker *missioncontrol.Broker) bool {
	return broker != nil && broker.MsgVpns != nil && len(*broker.MsgVpns) > 0
}

func creationStateOf(service missioncontrol.Service) string {
	if service.CreationState == nil {
		return "unknown"
	}
	return string(*service.CreationState)
}

func determineCustomRouterName(primaryRouterName *string) string {
	if strings.Contains(*primaryRouterName, "primarycn") {
		return strings.Split(*primaryRouterName, "primarycn")[0]
	}

	return ""
}

func (r *ServiceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ServiceResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(resp.State.Get(ctx, &data)...)

	diags := r.readDataInternal(ctx, &data, nil)
	if keepServiceWithoutBroker(diags, &resp.Diagnostics) {
		return
	}
	if diags.HasError() {
		// Check if the error is because the service doesn't exist
		for _, diagnostic := range *diags {
			// Check for "Not Found" summary or message containing "Could not find"
			if diagnostic.Summary() == "Not Found" || strings.Contains(diagnostic.Detail(), "Could not find") {
				// Service no longer exists, remove it from state
				// Don't return the could not find service error
				resp.State.RemoveResource(ctx)
				return
			} else {
				resp.Diagnostics.Append(diagnostic)
			}
		}
		return
	}
	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// keepServiceWithoutBroker leaves the prior state as it is when the service has no broker, which
// is what a failed create leaves behind, so the next apply replaces it or destroy deletes it.
func keepServiceWithoutBroker(readDiags, respDiags *diag.Diagnostics) bool {
	for _, d := range readDiags.Errors() {
		if d.Summary() == errServiceHasNoBroker {
			respDiags.AddWarning(errServiceHasNoBroker, d.Detail()+
				" The service is kept in state as it is. Run terraform apply to replace it, or terraform destroy to delete it.")
			return true
		}
	}
	return false
}

func (r *ServiceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ServiceResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	// Write logs using the tflog package
	// Documentation: https://terraform.io/plugin/log

	var serviceId = data.Id.ValueString()
	tflog.Info(ctx, fmt.Sprintf("About to delete SC ResourceID ID: %s", serviceId))

	apiClientResp, err := r.APIClient.DeleteServiceWithResponse(ctx, serviceId)
	if err != nil {
		resp.Diagnostics.AddError("An internal error has occurred", err.Error())
		return
	}

	// Only an API "not found" answer means the service is gone; a bare 404 (a wrong base_url) still fails.
	if apiClientResp.StatusCode() == http.StatusNotFound && apiClientResp.JSON404 != nil {
		tflog.Warn(ctx, fmt.Sprintf("Service %s is already deleted", serviceId))
		return
	}

	errorHandler := shared.NewMissionControlErrorResponseAdaptor(
		http.StatusAccepted,
		apiClientResp.Body,
		apiClientResp.HTTPResponse,
		apiClientResp.JSON400,
		apiClientResp.JSON401,
		apiClientResp.JSON403,
		apiClientResp.JSON404,
		apiClientResp.JSON503,
	)

	if errorHandler.HandleError(&resp.Diagnostics) {
		return
	}

	tflog.Trace(ctx, fmt.Sprintf("SC Service DELETE Http Response body: %s", apiClientResp.Body))

	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *ServiceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// Converts the default connection endpoint configuration from the Terraform model
// to the Mission Control API model for creating the service.
func (r *ServiceResource) buildConnectionEndpointRequest(ctx context.Context, s *ServiceResourceModel) *missioncontrol.ConnectionEndpoint {
	// Check if default connection endpoint is configured
	if s.ConnectionEndpoint.IsNull() || s.ConnectionEndpoint.IsUnknown() {
		return nil
	}

	// Extract attributes from the default connection endpoint object
	attrs := s.ConnectionEndpoint.Attributes()

	// Extract name (required)
	nameAttr := attrs["name"]
	if nameAttr.IsNull() || nameAttr.IsUnknown() {
		return nil
	}
	name := nameAttr.(types.String).ValueString()

	// Extract access type (required)
	accessTypeAttr := attrs["access_type"]
	if accessTypeAttr.IsNull() || accessTypeAttr.IsUnknown() {
		return nil
	}
	accessType := missioncontrol.ConnectionEndpointAccessType(accessTypeAttr.(types.String).ValueString())

	// Build the connection endpoint
	endpoint := &missioncontrol.ConnectionEndpoint{
		Name:       name,
		AccessType: accessType,
	}

	// Extract description (optional)
	if descAttr, exists := attrs["description"]; exists && !descAttr.IsNull() && !descAttr.IsUnknown() {
		desc := descAttr.(types.String).ValueString()
		endpoint.Description = &desc
	}

	// Extract ports (optional)
	if portsAttr, exists := attrs["ports"]; exists && !portsAttr.IsNull() && !portsAttr.IsUnknown() {
		portsObj := portsAttr.(types.Object)
		if ports, diags := r.endpointManager.ConvertObjectValueToPorts(ctx, portsObj); !diags.HasError() {
			endpoint.Ports = ports
		}
	}

	return endpoint
}
