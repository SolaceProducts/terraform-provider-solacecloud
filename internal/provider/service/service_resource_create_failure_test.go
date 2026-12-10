package service

import (
	"context"
	"errors"
	"testing"

	"terraform-provider-solacecloud/internal"
	"terraform-provider-solacecloud/internal/provider/apiclient"
	"terraform-provider-solacecloud/internal/provider/connectionendpoint"
	"terraform-provider-solacecloud/internal/provider/validators"
	"terraform-provider-solacecloud/missioncontrol"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/jarcoal/httpmock"
)

const (
	failedCreateServiceId = "svc-create-failed"
	failedCreateCreateUrl = dmrTestBaseUrl + "/api/v2/missionControl/eventBrokerServices"
	failedCreateGetUrl    = failedCreateCreateUrl + "/" + failedCreateServiceId
	failedCreateAccepted  = `{"data":{"id":"op-create","type":"operation","operationType":"createService","resourceId":"` +
		failedCreateServiceId + `","resourceType":"service","status":"PENDING","error":null}}`
	failedServiceBody = `{"data":{"id":"` + failedCreateServiceId + `","name":"dmr-plan-test","creationState":"FAILED"}}`
)

func failedCreateResource(t *testing.T) *ServiceResource {
	t.Helper()
	client, err := missioncontrol.NewClientWithResponses(dmrTestBaseUrl)
	if err != nil {
		t.Fatalf("failed to create mission control client: %v", err)
	}
	r := &ServiceResource{APIClient: apiclient.NewRetryableClient(client, 1, 0)}
	r.endpointManager = connectionendpoint.NewEndpointManager(r.APIClient, 0)
	return r
}

func failedCreateSchema(ctx context.Context, r *ServiceResource) (schema.Schema, tftypes.Object) {
	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	return schemaResp.Schema, schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
}

// failedCreateConfig sets the attributes whose plan checks compare against the state.
func failedCreateConfig(objectType tftypes.Object, overrides map[string]tftypes.Value) map[string]tftypes.Value {
	return serviceAttributes(map[string]tftypes.Value{
		"custom_router_name":       tftypes.NewValue(tftypes.String, "failedrouter"),
		"broker_password_rotation": rotationValue(objectType, strPtr("v1"), brokerUserViewer),
	}, overrides)
}

// runFailedCreate calls Create with a plan whose computed attributes are unknown, as Terraform sends it.
func runFailedCreate(t *testing.T, poll httpmock.Responder) *resource.CreateResponse {
	t.Helper()
	httpmock.RegisterResponder(methodPost, failedCreateCreateUrl, internal.JsonResponder(202, failedCreateAccepted))
	httpmock.RegisterResponder("GET", failedCreateGetUrl, poll)

	ctx := context.Background()
	r := failedCreateResource(t)
	serviceSchema, objectType := failedCreateSchema(ctx, r)
	plan := serviceObjectValue(objectType, failedCreateConfig(objectType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"message_vpn": tftypes.NewValue(objectType.AttributeTypes["message_vpn"], tftypes.UnknownValue),
		"owned_by":    tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	}))
	resp := &resource.CreateResponse{State: tfsdk.State{Raw: tftypes.NewValue(objectType, nil), Schema: serviceSchema}}

	r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Raw: plan, Schema: serviceSchema}}, resp)
	return resp
}

func TestCreateSavesServiceIdWhenCreationDoesNotComplete(t *testing.T) {
	cases := []struct {
		name      string
		poll      httpmock.Responder
		wantError string
	}{
		{"creation state FAILED", internal.JsonResponder(200, failedServiceBody), "Resource Creation FAILED"},
		{"status poll gets a non-200", internal.JsonResponder(500, `{"message":"boom"}`), "Expected HTTP 200 but received 500"},
		{"status poll gets a transport error", httpmock.NewErrorResponder(errors.New("connection reset by peer")), "connection reset by peer"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			httpmock.Activate()
			defer httpmock.DeactivateAndReset()

			resp := runFailedCreate(t, tc.poll)

			if !diagnosticsContain(resp.Diagnostics.Errors(), tc.wantError) {
				t.Fatalf("expected an error containing %q, got %v", tc.wantError, resp.Diagnostics)
			}
			if resp.State.Raw.IsNull() {
				t.Fatal("the service exists in Solace Cloud, so Create must save it to state")
			}
			if !resp.State.Raw.IsFullyKnown() {
				t.Errorf("state saved after a failed create must hold no unknown values: %v", resp.State.Raw)
			}
			var id types.String
			resp.Diagnostics.Append(resp.State.GetAttribute(context.Background(), path.Root("id"), &id)...)
			if id.ValueString() != failedCreateServiceId {
				t.Errorf("expected id %q in state, got %q", failedCreateServiceId, id.ValueString())
			}
		})
	}
}

// After a failed create, the refresh that runs before destroy or replace must keep the resource,
// and Delete must call the delete API for its id.
func TestFailedServiceIsRefreshedAndDeleted(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	createResp := runFailedCreate(t, internal.JsonResponder(200, failedServiceBody))
	if createResp.State.Raw.IsNull() {
		t.Fatal("expected the failed create to be saved to state")
	}

	ctx := context.Background()
	r := failedCreateResource(t)
	readResp := &resource.ReadResponse{State: tfsdk.State{Raw: createResp.State.Raw, Schema: createResp.State.Schema}}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("refreshing a FAILED service must not fail, got %v", readResp.Diagnostics)
	}
	if readResp.State.Raw.IsNull() {
		t.Fatal("refreshing a FAILED service must keep it in state so it is deleted")
	}
	if !diagnosticsContain(readResp.Diagnostics.Warnings(), "creationState: FAILED") {
		t.Errorf("expected a warning naming the FAILED creation state, got %v", readResp.Diagnostics)
	}

	httpmock.RegisterResponder(methodDelete, failedCreateGetUrl, internal.JsonResponder(202, failedCreateAccepted))
	deleteResp := &resource.DeleteResponse{State: readResp.State}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf(unexpectedDiags, deleteResp.Diagnostics)
	}
	if calls := httpmock.GetCallCountInfo()[methodDelete+" "+failedCreateGetUrl]; calls != 1 {
		t.Errorf("expected one delete call for %s, got %d", failedCreateServiceId, calls)
	}
}

func TestDeleteTreatsAnAlreadyDeletedServiceAsDeleted(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()
	httpmock.RegisterResponder(methodDelete, failedCreateGetUrl,
		internal.JsonResponder(404, `{"message":"Could not find event broker service with id `+failedCreateServiceId+`"}`))

	ctx := context.Background()
	r := failedCreateResource(t)
	serviceSchema, objectType := failedCreateSchema(ctx, r)
	state := tfsdk.State{Raw: serviceObjectValue(objectType, serviceAttributes(map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, failedCreateServiceId),
	})), Schema: serviceSchema}
	resp := &resource.DeleteResponse{State: state}

	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a service that is already gone is deleted, got %v", resp.Diagnostics)
	}
}

// The next apply first plans the tainted resource against the state the failed create left; an
// error there would stop Terraform from replacing it.
func TestPlanAfterFailedCreateHasNoErrors(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	createResp := runFailedCreate(t, internal.JsonResponder(200, failedServiceBody))

	ctx := context.Background()
	r := failedCreateResource(t)
	serviceSchema, objectType := failedCreateSchema(ctx, r)
	config := serviceObjectValue(objectType, failedCreateConfig(objectType, nil))
	planReq := resource.ModifyPlanRequest{
		Config: tfsdk.Config{Raw: config, Schema: serviceSchema},
		Plan:   tfsdk.Plan{Raw: config, Schema: serviceSchema},
		State:  createResp.State,
	}
	planResp := &resource.ModifyPlanResponse{Plan: planReq.Plan}
	r.ModifyPlan(ctx, planReq, planResp)
	if planResp.Diagnostics.HasError() {
		t.Fatalf("planning against a failed create's state must not fail, got %v", planResp.Diagnostics)
	}

	var routerName types.String
	createResp.State.GetAttribute(ctx, path.Root("custom_router_name"), &routerName)
	modifierReq := planmodifier.StringRequest{
		Path: path.Root("custom_router_name"), State: createResp.State, Plan: planReq.Plan,
		PlanValue: types.StringValue("failedrouter"), StateValue: routerName,
	}
	modifierResp := &planmodifier.StringResponse{PlanValue: modifierReq.PlanValue}
	validators.NewCustomRouterNamePlanModifier().PlanModifyString(ctx, modifierReq, modifierResp)
	if modifierResp.Diagnostics.HasError() {
		t.Errorf("custom_router_name must be kept in a failed create's state, got %v", modifierResp.Diagnostics)
	}
}

func TestDeleteFailsOnA404WithoutAnApiAnswer(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()
	httpmock.RegisterResponder(methodDelete, failedCreateGetUrl, httpmock.NewStringResponder(404, "404 page not found"))

	ctx := context.Background()
	r := failedCreateResource(t)
	serviceSchema, objectType := failedCreateSchema(ctx, r)
	state := tfsdk.State{Raw: serviceObjectValue(objectType, serviceAttributes(map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, failedCreateServiceId),
	})), Schema: serviceSchema}
	resp := &resource.DeleteResponse{State: state}

	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a 404 that is not an API answer (for example a wrong base_url) must not count as deleted")
	}
}
