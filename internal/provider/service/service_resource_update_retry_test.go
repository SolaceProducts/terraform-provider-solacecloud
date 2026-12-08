package service

import (
	"context"
	"io"
	"net/http"
	"testing"

	"terraform-provider-solacecloud/internal"
	"terraform-provider-solacecloud/internal/provider/apiclient"
	"terraform-provider-solacecloud/missioncontrol"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jarcoal/httpmock"
)

const (
	retryTestServiceId     = "svc-update-retry"
	retryServiceUrl        = dmrTestBaseUrl + "/api/v2/missionControl/eventBrokerServices/" + retryTestServiceId
	retrySpoolUrl          = retryServiceUrl + "/messageSpool"
	datacenterNotInService = "The datacenter is not in service."
	maasCoreEmptyBodyError = "Bad request."
)

func retryTestResource(t *testing.T) *ServiceResource {
	t.Helper()
	client, err := missioncontrol.NewClientWithResponses(dmrTestBaseUrl)
	if err != nil {
		t.Fatalf("failed to create mission control client: %v", err)
	}
	return &ServiceResource{APIClient: apiclient.NewRetryableClient(client, 3, 0)}
}

// maas-core answers a PATCH with an empty body with 400 "Bad request.", which the provider does not retry.
func maasCoreResponder(t *testing.T, sent *[]string, statuses []int, okBody string) httpmock.Responder {
	return func(req *http.Request) (*http.Response, error) {
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			t.Fatalf("could not read the request body: %v", err)
		}
		*sent = append(*sent, string(raw))
		if len(raw) == 0 {
			return internal.JsonResponder(400, `{"message":"`+maasCoreEmptyBodyError+`","errorId":"empty"}`)(req)
		}
		status := statuses[min(len(*sent), len(statuses))-1]
		if status == http.StatusServiceUnavailable {
			return internal.JsonResponder(503, `{"message":"`+datacenterNotInService+`","errorId":"dc"}`)(req)
		}
		return internal.JsonResponder(status, okBody)(req)
	}
}

func retryTestState() *ServiceResourceModel {
	return &ServiceResourceModel{Id: types.StringValue(retryTestServiceId)}
}

func assertEveryAttemptSent(t *testing.T, sent []string, want string, attempts int) {
	t.Helper()
	if len(sent) != attempts {
		t.Fatalf("expected %d attempts, got %d: %q", attempts, len(sent), sent)
	}
	for i, body := range sent {
		if body != want {
			t.Errorf("attempt %d sent %q, want %q", i+1, body, want)
		}
	}
}

func TestPatchServiceRetriesWithFullBodyAndShowsThe503(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	var sent []string
	httpmock.RegisterResponder(methodPatch, retryServiceUrl, maasCoreResponder(t, &sent, []int{503}, ""))

	name := "renamed"
	diags := retryTestResource(t).patchService(context.Background(), retryTestState(), &missioncontrol.UpdateServiceRequest{Name: &name})

	assertEveryAttemptSent(t, sent, `{"name":"renamed"}`, 3)
	if !diagnosticsContain(diags.Errors(), datacenterNotInService) {
		t.Errorf("expected the 503 message, got %v", diags.Errors())
	}
	if diagnosticsContain(diags.Errors(), maasCoreEmptyBodyError) {
		t.Errorf("expected no %q, got %v", maasCoreEmptyBodyError, diags.Errors())
	}
}

func TestPatchServiceSucceedsWhenRetryGets200(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	var sent []string
	httpmock.RegisterResponder(methodPatch, retryServiceUrl,
		maasCoreResponder(t, &sent, []int{503, 200}, `{"data":{"id":"`+retryTestServiceId+`"}}`))

	name := "renamed"
	diags := retryTestResource(t).patchService(context.Background(), retryTestState(), &missioncontrol.UpdateServiceRequest{Name: &name})

	if diags.HasError() {
		t.Fatalf(unexpectedDiags, diags)
	}
	assertEveryAttemptSent(t, sent, `{"name":"renamed"}`, 2)
}

func TestUpdateStorageSizeRetriesWithFullBodyAndShowsThe503(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	var sent []string
	httpmock.RegisterResponder(methodPatch, retrySpoolUrl, maasCoreResponder(t, &sent, []int{503}, ""))

	plan := retryTestState()
	plan.MaxSpoolUsage = types.Int64Value(50)
	diags := retryTestResource(t).updateStorageSize(context.Background(), *retryTestState(), *plan)

	assertEveryAttemptSent(t, sent, `{"messageSpoolSizeInGB":50}`, 3)
	if !diagnosticsContain(diags.Errors(), datacenterNotInService) {
		t.Errorf("expected the 503 message, got %v", diags.Errors())
	}
	if diagnosticsContain(diags.Errors(), maasCoreEmptyBodyError) {
		t.Errorf("expected no %q, got %v", maasCoreEmptyBodyError, diags.Errors())
	}
}
