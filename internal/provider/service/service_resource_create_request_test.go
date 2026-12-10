package service

import (
	"context"
	"testing"

	"terraform-provider-solacecloud/internal"
	"terraform-provider-solacecloud/missioncontrol"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jarcoal/httpmock"
)

func TestBuildCreateServiceRequestMapsEveryKnownAttribute(t *testing.T) {
	data := &ServiceResourceModel{
		Name:               types.StringValue("svc"),
		DatacenterId:       types.StringValue("dc-1"),
		MateLinkEncryption: types.BoolValue(true),
		MessageVpnName:     types.StringValue("vpn"),
		MaxSpoolUsage:      types.Int64Value(20),
		EventBrokerVersion: types.StringValue("10.8"),
		ClusterName:        types.StringValue("cluster"),
		DmrEnabled:         types.BoolValue(true),
		CustomRouterName:   types.StringValue("router"),
		ServiceClassId:     types.StringValue("ENTERPRISE_250_STANDALONE"),
		EnvironmentId:      types.StringValue("env-1"),
		Locked:             types.BoolValue(false),
	}

	body := (&ServiceResource{}).buildCreateServiceRequest(context.Background(), data)

	if body.Name != "svc" || body.DatacenterId != "dc-1" {
		t.Errorf("unexpected name or datacenter: %+v", body)
	}
	if body.ServiceConnectionEndpoints != nil {
		t.Errorf("no connection endpoint is configured, got %+v", body.ServiceConnectionEndpoints)
	}
	if body.RedundancyGroupSslEnabled == nil || !*body.RedundancyGroupSslEnabled {
		t.Error("mate_link_encryption not mapped")
	}
	if body.MsgVpnName == nil || *body.MsgVpnName != "vpn" {
		t.Error("message_vpn_name not mapped")
	}
	if body.MaxSpoolUsage == nil || *body.MaxSpoolUsage != 20 {
		t.Error("max_spool_usage not mapped")
	}
	if body.EventBrokerVersion == nil || *body.EventBrokerVersion != "10.8" {
		t.Error("event_broker_version not mapped")
	}
	if body.ClusterName == nil || *body.ClusterName != "cluster" {
		t.Error("cluster_name not mapped")
	}
	if body.DmrEnabled == nil || !*body.DmrEnabled {
		t.Error("dmr_enabled not mapped")
	}
	if body.CustomRouterName == nil || *body.CustomRouterName != "router" {
		t.Error("custom_router_name not mapped")
	}
	if body.ServiceClassId != missioncontrol.ServiceClassId("ENTERPRISE_250_STANDALONE") {
		t.Error("service_class_id not mapped")
	}
	if body.EnvironmentId == nil || *body.EnvironmentId != "env-1" {
		t.Error("environment_id not mapped")
	}
	if body.Locked == nil || *body.Locked {
		t.Error("locked not mapped")
	}
}

func TestBuildCreateServiceRequestLeavesUnsetAttributesOut(t *testing.T) {
	data := &ServiceResourceModel{
		Name:               types.StringValue("svc"),
		DatacenterId:       types.StringValue("dc-1"),
		MessageVpnName:     types.StringUnknown(),
		MaxSpoolUsage:      types.Int64Null(),
		EventBrokerVersion: types.StringNull(),
		Locked:             types.BoolUnknown(),
	}

	body := (&ServiceResource{}).buildCreateServiceRequest(context.Background(), data)

	if body.MsgVpnName != nil || body.MaxSpoolUsage != nil || body.EventBrokerVersion != nil || body.Locked != nil {
		t.Errorf("null or unknown attributes must not be sent: %+v", body)
	}
}

func TestWaitForServiceCreationPollsUntilCompleted(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	inProgress := `{"data":{"id":"` + failedCreateServiceId + `","creationState":"INPROGRESS"}}`
	completed := `{"data":{"id":"` + failedCreateServiceId + `","creationState":"COMPLETED"}}`
	httpmock.RegisterResponder("GET", failedCreateGetUrl,
		internal.JsonResponder(200, inProgress).Then(internal.JsonResponder(200, completed)))

	diags := failedCreateResource(t).waitForServiceCreation(context.Background(), failedCreateServiceId)

	if diags.HasError() {
		t.Fatalf("expected no error, got %v", diags)
	}
	if calls := httpmock.GetCallCountInfo()["GET "+failedCreateGetUrl]; calls != 2 {
		t.Errorf("expected 2 status polls, got %d", calls)
	}
}

func TestAddCreationStatusErrorReportsExpiredToken(t *testing.T) {
	var diags diag.Diagnostics
	addCreationStatusError(&diags, 401)
	if !diagnosticsContain(diags.Errors(), "Authentication Failed During Service Status Check") {
		t.Fatalf("expected the authentication error, got %v", diags)
	}
}

func TestCreationStateOfMissingState(t *testing.T) {
	if got := creationStateOf(missioncontrol.Service{}); got != "unknown" {
		t.Errorf("expected unknown, got %q", got)
	}
	state := missioncontrol.FAILED
	if got := creationStateOf(missioncontrol.Service{CreationState: &state}); got != string(missioncontrol.FAILED) {
		t.Errorf("expected FAILED, got %q", got)
	}
}

func TestKeepServiceWithoutBrokerIgnoresOtherErrors(t *testing.T) {
	var readDiags, respDiags diag.Diagnostics
	readDiags.AddError("Some Other Error", "detail")
	if keepServiceWithoutBroker(&readDiags, &respDiags) {
		t.Error("only the no-broker error keeps the prior state")
	}
	if respDiags.WarningsCount() != 0 {
		t.Errorf("expected no warning, got %v", respDiags)
	}
}
