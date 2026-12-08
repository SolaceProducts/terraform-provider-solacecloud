package connectionendpoint_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"terraform-provider-solacecloud/internal/provider/apiclient"
	"terraform-provider-solacecloud/internal/provider/connectionendpoint"
	"terraform-provider-solacecloud/missioncontrol"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// MockAPIClient implements the CRUDClientWithResponses interface
type MockAPIClient struct {
	updateResponse *missioncontrol.UpdateConnectionEndpointResponse
	updateError    error
	opResponse     *missioncontrol.GetServiceOperationResponse
	opError        error
	opCallCount    int
}

// Implement all required methods from CRUDClientWithResponses interface
func (m *MockAPIClient) CreateServiceWithResponse(ctx context.Context, body missioncontrol.CreateServiceJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.CreateServiceResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) GetServiceWithResponse(ctx context.Context, id string, params *missioncontrol.GetServiceParams, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.GetServiceResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) DeleteServiceWithResponse(ctx context.Context, id string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.DeleteServiceResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) UpdateServiceWithBodyWithResponse(ctx context.Context, id string, contentType string, body io.Reader, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.UpdateServiceResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) UpdateMessageSpoolWithBodyWithResponse(ctx context.Context, serviceId string, contentType string, body io.Reader, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.UpdateMessageSpoolResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) GetServiceOperationWithResponse(ctx context.Context, serviceId string, operationId string, params *missioncontrol.GetServiceOperationParams, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.GetServiceOperationResponse, error) {
	m.opCallCount++
	return m.opResponse, m.opError
}

func (m *MockAPIClient) ResetBrokerPasswordsWithResponse(ctx context.Context, serviceId string, body missioncontrol.ResetBrokerPasswordsJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.ResetBrokerPasswordsResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) EnableDmrClusterWithResponse(ctx context.Context, serviceId string, body missioncontrol.EnableDmrClusterJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.EnableDmrClusterResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) DeleteDmrClusterWithResponse(ctx context.Context, serviceId string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.DeleteDmrClusterResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) UpdateMateLinkEncryptionWithResponse(ctx context.Context, serviceId string, body missioncontrol.UpdateMateLinkEncryptionJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.UpdateMateLinkEncryptionResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) GetLdapManagementAccessWithResponse(ctx context.Context, serviceId string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.GetLdapManagementAccessResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) CreateLdapManagementAccessWithResponse(ctx context.Context, serviceId string, body missioncontrol.CreateLdapManagementAccessJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.CreateLdapManagementAccessResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) UpdateLdapManagementAccessWithResponse(ctx context.Context, serviceId string, body missioncontrol.UpdateLdapManagementAccessJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.UpdateLdapManagementAccessResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) DeleteLdapManagementAccessWithResponse(ctx context.Context, serviceId string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.DeleteLdapManagementAccessResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) GetLdapAuthenticationProfilesWithResponse(ctx context.Context, serviceId string, params *missioncontrol.GetLdapAuthenticationProfilesParams, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.GetLdapAuthenticationProfilesResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) GetLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, profileName string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.GetLdapAuthenticationProfileResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) CreateLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, body missioncontrol.CreateLdapAuthenticationProfileJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.CreateLdapAuthenticationProfileResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) UpdateLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, profileName string, body missioncontrol.UpdateLdapAuthenticationProfileJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.UpdateLdapAuthenticationProfileResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) DeleteLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, profileName string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.DeleteLdapAuthenticationProfileResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) CreateConnectionEndpointWithResponse(ctx context.Context, serviceId string, body missioncontrol.CreateConnectionEndpointJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.CreateConnectionEndpointResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) GetConnectionEndpointsWithResponse(ctx context.Context, serviceId string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.GetConnectionEndpointsResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) GetConnectionEndpointWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.GetConnectionEndpointResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) UpdateConnectionEndpointWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, body missioncontrol.UpdateConnectionEndpointJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.UpdateConnectionEndpointResponse, error) {
	return m.updateResponse, m.updateError
}

func (m *MockAPIClient) DeleteConnectionEndpointWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.DeleteConnectionEndpointResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) GetConnectionEndpointDnsNamesWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.GetConnectionEndpointDnsNamesResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) CreateConnectionEndpointDnsNameWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, body missioncontrol.CreateConnectionEndpointDnsNameJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.CreateConnectionEndpointDnsNameResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) DeleteConnectionEndpointDnsNameWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, dnsName string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.DeleteConnectionEndpointDnsNameResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) MoveConnectionEndpointDnsNameWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, dnsName string, body missioncontrol.MoveConnectionEndpointDnsNameJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.MoveConnectionEndpointDnsNameResponse, error) {
	return nil, errors.New("not implemented")
}

// Helper functions
func operationStatusPtr(status missioncontrol.OperationStatus) *missioncontrol.OperationStatus {
	return &status
}

func TestUpdateEndpoint_Success(t *testing.T) {
	// Setup mock client
	operationId := "test-operation-id"
	mockClient := &MockAPIClient{
		updateResponse: &missioncontrol.UpdateConnectionEndpointResponse{
			HTTPResponse: &http.Response{StatusCode: 202},
			Body:         []byte(`{"data": {"id": "test-operation-id"}}`),
			JSON202: &missioncontrol.OperationResponse{
				Data: missioncontrol.Operation{
					Id: &operationId,
				},
			},
		},
		updateError: nil,
		opResponse: &missioncontrol.GetServiceOperationResponse{
			HTTPResponse: &http.Response{StatusCode: 200},
			JSON200: &missioncontrol.OperationResponse{
				Data: missioncontrol.Operation{
					Status: operationStatusPtr(missioncontrol.OperationStatusSUCCEEDED),
				},
			},
		},
		opError: nil,
	}

	// Create endpoint manager with wrapped mock client
	wrappedClient := apiclient.NewRetryableClient(mockClient, 1, 0)
	manager := connectionendpoint.NewEndpointManager(wrappedClient, 0)

	// Setup endpoint config
	port := int32(8080)
	description := "Test description"
	config := connectionendpoint.EndpointConfig{
		Name:        "Test Endpoint",
		Description: &description,
		AccessType:  missioncontrol.ConnectionEndpointAccessTypePUBLIC,
		Ports: []missioncontrol.ServiceConnectionEndpointPort{
			{
				Protocol: missioncontrol.ServiceSmfPlainTextListenPort,
				Port:     &port,
			},
		},
	}

	// Execute update
	diagnostics := &diag.Diagnostics{}
	manager.UpdateEndpoint(
		context.Background(),
		"test-service-id",
		"test-endpoint-id",
		config,
		diagnostics,
	)

	// Verify no errors
	if diagnostics.HasError() {
		t.Errorf("Expected no errors, but got: %v", diagnostics.Errors())
	}

	// Verify operation polling happened
	if mockClient.opCallCount < 1 {
		t.Errorf("Expected at least 1 operation status check, but got %d", mockClient.opCallCount)
	}
}

func (m *MockAPIClient) GetClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.GetClientCertificateAuthorityResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) CreateClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, body missioncontrol.CreateClientCertificateAuthorityJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.CreateClientCertificateAuthorityResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) UpdateClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, body missioncontrol.UpdateClientCertificateAuthorityJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.UpdateClientCertificateAuthorityResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) DeleteClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.DeleteClientCertificateAuthorityResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) GetDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.GetDomainCertificateAuthorityResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) CreateDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, body missioncontrol.CreateDomainCertificateAuthorityJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.CreateDomainCertificateAuthorityResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) UpdateDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, body missioncontrol.UpdateDomainCertificateAuthorityJSONRequestBody, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.UpdateDomainCertificateAuthorityResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *MockAPIClient) DeleteDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...missioncontrol.RequestEditorFn) (*missioncontrol.DeleteDomainCertificateAuthorityResponse, error) {
	return nil, errors.New("not implemented")
}
