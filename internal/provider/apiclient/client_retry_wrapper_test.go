package apiclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	mc "terraform-provider-solacecloud/missioncontrol"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockApiError implements the ApiError interface for testing
type MockApiError struct {
	statusCode int
}

func (m MockApiError) Error() string {
	return "mock API error"
}

func (m MockApiError) StatusCode() int {
	return m.statusCode
}

// MockResponse implements the ApiError interface for testing responses
type MockResponse struct {
	statusCode int
	data       string
}

func (m *MockResponse) StatusCode() int {
	return m.statusCode
}

// MockCRUDClient is a mock implementation of CRUDClientWithResponses
type MockCRUDClient struct {
	mock.Mock
}

func (m *MockCRUDClient) CreateServiceWithResponse(ctx context.Context, body mc.CreateServiceJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateServiceResponse, error) {
	args := m.Called(ctx, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.CreateServiceResponse), args.Error(1)
}

func (m *MockCRUDClient) GetServiceWithResponse(ctx context.Context, id string, params *mc.GetServiceParams, reqEditors ...mc.RequestEditorFn) (*mc.GetServiceResponse, error) {
	args := m.Called(ctx, id, params, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.GetServiceResponse), args.Error(1)
}

func (m *MockCRUDClient) DeleteServiceWithResponse(ctx context.Context, id string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteServiceResponse, error) {
	args := m.Called(ctx, id, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.DeleteServiceResponse), args.Error(1)
}

func (m *MockCRUDClient) UpdateServiceWithBodyWithResponse(ctx context.Context, id string, contentType string, body io.Reader, reqEditors ...mc.RequestEditorFn) (*mc.UpdateServiceResponse, error) {
	args := m.Called(ctx, id, contentType, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.UpdateServiceResponse), args.Error(1)
}

func (m *MockCRUDClient) UpdateMessageSpoolWithBodyWithResponse(ctx context.Context, serviceId string, contentType string, body io.Reader, reqEditors ...mc.RequestEditorFn) (*mc.UpdateMessageSpoolResponse, error) {
	args := m.Called(ctx, serviceId, contentType, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.UpdateMessageSpoolResponse), args.Error(1)
}

func (m *MockCRUDClient) EnableDmrClusterWithResponse(ctx context.Context, serviceId string, body mc.EnableDmrClusterJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.EnableDmrClusterResponse, error) {
	args := m.Called(ctx, serviceId, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.EnableDmrClusterResponse), args.Error(1)
}

func (m *MockCRUDClient) DeleteDmrClusterWithResponse(ctx context.Context, serviceId string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteDmrClusterResponse, error) {
	args := m.Called(ctx, serviceId, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.DeleteDmrClusterResponse), args.Error(1)
}

func (m *MockCRUDClient) UpdateMateLinkEncryptionWithResponse(ctx context.Context, serviceId string, body mc.UpdateMateLinkEncryptionJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateMateLinkEncryptionResponse, error) {
	args := m.Called(ctx, serviceId, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.UpdateMateLinkEncryptionResponse), args.Error(1)
}

func (m *MockCRUDClient) GetLdapManagementAccessWithResponse(ctx context.Context, serviceId string, reqEditors ...mc.RequestEditorFn) (*mc.GetLdapManagementAccessResponse, error) {
	args := m.Called(ctx, serviceId, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.GetLdapManagementAccessResponse), args.Error(1)
}

func (m *MockCRUDClient) CreateLdapManagementAccessWithResponse(ctx context.Context, serviceId string, body mc.CreateLdapManagementAccessJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateLdapManagementAccessResponse, error) {
	args := m.Called(ctx, serviceId, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.CreateLdapManagementAccessResponse), args.Error(1)
}

func (m *MockCRUDClient) UpdateLdapManagementAccessWithResponse(ctx context.Context, serviceId string, body mc.UpdateLdapManagementAccessJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateLdapManagementAccessResponse, error) {
	args := m.Called(ctx, serviceId, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.UpdateLdapManagementAccessResponse), args.Error(1)
}

func (m *MockCRUDClient) DeleteLdapManagementAccessWithResponse(ctx context.Context, serviceId string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteLdapManagementAccessResponse, error) {
	args := m.Called(ctx, serviceId, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.DeleteLdapManagementAccessResponse), args.Error(1)
}

func (m *MockCRUDClient) GetLdapAuthenticationProfilesWithResponse(ctx context.Context, serviceId string, params *mc.GetLdapAuthenticationProfilesParams, reqEditors ...mc.RequestEditorFn) (*mc.GetLdapAuthenticationProfilesResponse, error) {
	args := m.Called(ctx, serviceId, params, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.GetLdapAuthenticationProfilesResponse), args.Error(1)
}

func (m *MockCRUDClient) GetLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, profileName string, reqEditors ...mc.RequestEditorFn) (*mc.GetLdapAuthenticationProfileResponse, error) {
	args := m.Called(ctx, serviceId, profileName, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.GetLdapAuthenticationProfileResponse), args.Error(1)
}

func (m *MockCRUDClient) CreateLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, body mc.CreateLdapAuthenticationProfileJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateLdapAuthenticationProfileResponse, error) {
	args := m.Called(ctx, serviceId, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.CreateLdapAuthenticationProfileResponse), args.Error(1)
}

func (m *MockCRUDClient) UpdateLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, profileName string, body mc.UpdateLdapAuthenticationProfileJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateLdapAuthenticationProfileResponse, error) {
	args := m.Called(ctx, serviceId, profileName, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.UpdateLdapAuthenticationProfileResponse), args.Error(1)
}

func (m *MockCRUDClient) DeleteLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, profileName string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteLdapAuthenticationProfileResponse, error) {
	args := m.Called(ctx, serviceId, profileName, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.DeleteLdapAuthenticationProfileResponse), args.Error(1)
}

func (m *MockCRUDClient) GetServiceOperationWithResponse(ctx context.Context, serviceId string, operationId string, params *mc.GetServiceOperationParams, reqEditors ...mc.RequestEditorFn) (*mc.GetServiceOperationResponse, error) {
	args := m.Called(ctx, serviceId, operationId, params, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.GetServiceOperationResponse), args.Error(1)
}

func (m *MockCRUDClient) ResetBrokerPasswordsWithResponse(ctx context.Context, serviceId string, body mc.ResetBrokerPasswordsJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.ResetBrokerPasswordsResponse, error) {
	args := m.Called(ctx, serviceId, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.ResetBrokerPasswordsResponse), args.Error(1)
}

func (m *MockCRUDClient) GetClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...mc.RequestEditorFn) (*mc.GetClientCertificateAuthorityResponse, error) {
	args := m.Called(ctx, serviceId, certificateAuthorityName, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.GetClientCertificateAuthorityResponse), args.Error(1)
}

func (m *MockCRUDClient) CreateClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, body mc.CreateClientCertificateAuthorityJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateClientCertificateAuthorityResponse, error) {
	args := m.Called(ctx, serviceId, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.CreateClientCertificateAuthorityResponse), args.Error(1)
}

func (m *MockCRUDClient) UpdateClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, body mc.UpdateClientCertificateAuthorityJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateClientCertificateAuthorityResponse, error) {
	args := m.Called(ctx, serviceId, certificateAuthorityName, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.UpdateClientCertificateAuthorityResponse), args.Error(1)
}

func (m *MockCRUDClient) DeleteClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteClientCertificateAuthorityResponse, error) {
	args := m.Called(ctx, serviceId, certificateAuthorityName, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.DeleteClientCertificateAuthorityResponse), args.Error(1)
}

func (m *MockCRUDClient) GetDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...mc.RequestEditorFn) (*mc.GetDomainCertificateAuthorityResponse, error) {
	args := m.Called(ctx, serviceId, certificateAuthorityName, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.GetDomainCertificateAuthorityResponse), args.Error(1)
}

func (m *MockCRUDClient) CreateDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, body mc.CreateDomainCertificateAuthorityJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateDomainCertificateAuthorityResponse, error) {
	args := m.Called(ctx, serviceId, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.CreateDomainCertificateAuthorityResponse), args.Error(1)
}

func (m *MockCRUDClient) UpdateDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, body mc.UpdateDomainCertificateAuthorityJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateDomainCertificateAuthorityResponse, error) {
	args := m.Called(ctx, serviceId, certificateAuthorityName, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.UpdateDomainCertificateAuthorityResponse), args.Error(1)
}

func (m *MockCRUDClient) DeleteDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteDomainCertificateAuthorityResponse, error) {
	args := m.Called(ctx, serviceId, certificateAuthorityName, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.DeleteDomainCertificateAuthorityResponse), args.Error(1)
}

func (m *MockCRUDClient) CreateConnectionEndpointWithResponse(ctx context.Context, serviceId string, body mc.CreateConnectionEndpointJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateConnectionEndpointResponse, error) {
	args := m.Called(ctx, serviceId, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.CreateConnectionEndpointResponse), args.Error(1)
}

func (m *MockCRUDClient) GetConnectionEndpointsWithResponse(ctx context.Context, serviceId string, reqEditors ...mc.RequestEditorFn) (*mc.GetConnectionEndpointsResponse, error) {
	args := m.Called(ctx, serviceId, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.GetConnectionEndpointsResponse), args.Error(1)
}

func (m *MockCRUDClient) GetConnectionEndpointWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, reqEditors ...mc.RequestEditorFn) (*mc.GetConnectionEndpointResponse, error) {
	args := m.Called(ctx, serviceId, connectionEndpointId, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.GetConnectionEndpointResponse), args.Error(1)
}

func (m *MockCRUDClient) UpdateConnectionEndpointWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, body mc.UpdateConnectionEndpointJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateConnectionEndpointResponse, error) {
	args := m.Called(ctx, serviceId, connectionEndpointId, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.UpdateConnectionEndpointResponse), args.Error(1)
}

func (m *MockCRUDClient) DeleteConnectionEndpointWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteConnectionEndpointResponse, error) {
	args := m.Called(ctx, serviceId, connectionEndpointId, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.DeleteConnectionEndpointResponse), args.Error(1)
}

// DNS Name operations
func (m *MockCRUDClient) GetConnectionEndpointDnsNamesWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, reqEditors ...mc.RequestEditorFn) (*mc.GetConnectionEndpointDnsNamesResponse, error) {
	args := m.Called(ctx, serviceId, connectionEndpointId, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.GetConnectionEndpointDnsNamesResponse), args.Error(1)
}

func (m *MockCRUDClient) CreateConnectionEndpointDnsNameWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, body mc.CreateConnectionEndpointDnsNameJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateConnectionEndpointDnsNameResponse, error) {
	args := m.Called(ctx, serviceId, connectionEndpointId, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.CreateConnectionEndpointDnsNameResponse), args.Error(1)
}

func (m *MockCRUDClient) DeleteConnectionEndpointDnsNameWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, dnsName string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteConnectionEndpointDnsNameResponse, error) {
	args := m.Called(ctx, serviceId, connectionEndpointId, dnsName, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.DeleteConnectionEndpointDnsNameResponse), args.Error(1)
}

func (m *MockCRUDClient) MoveConnectionEndpointDnsNameWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, dnsName string, body mc.MoveConnectionEndpointDnsNameJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.MoveConnectionEndpointDnsNameResponse, error) {
	args := m.Called(ctx, serviceId, connectionEndpointId, dnsName, body, reqEditors)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*mc.MoveConnectionEndpointDnsNameResponse), args.Error(1)
}

func TestNewRetryableClient(t *testing.T) {
	mockApi := &MockCRUDClient{}
	maxRetries := 3
	waitSeconds := 1

	client := NewRetryableClient(mockApi, maxRetries, waitSeconds)

	assert.NotNil(t, client)
	assert.Equal(t, mockApi, client.api)
	assert.Equal(t, maxRetries, client.maxRetries)
	assert.Equal(t, waitSeconds, client.waitSeconds)
}

func TestIsRetryableError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "500 error should be retryable",
			err:      MockApiError{statusCode: 500},
			expected: true,
		},
		{
			name:     "502 error should be retryable",
			err:      MockApiError{statusCode: 502},
			expected: true,
		},
		{
			name:     "503 error should be retryable",
			err:      MockApiError{statusCode: 503},
			expected: true,
		},
		{
			name:     "599 error should be retryable",
			err:      MockApiError{statusCode: 599},
			expected: true,
		},
		{
			name:     "400 error should not be retryable",
			err:      MockApiError{statusCode: 400},
			expected: false,
		},
		{
			name:     "401 error should not be retryable",
			err:      MockApiError{statusCode: 401},
			expected: false,
		},
		{
			name:     "404 error should not be retryable",
			err:      MockApiError{statusCode: 404},
			expected: false,
		},
		{
			name:     "499 error should not be retryable",
			err:      MockApiError{statusCode: 499},
			expected: false,
		},
		{
			name:     "600 error should not be retryable",
			err:      MockApiError{statusCode: 600},
			expected: false,
		},
		{
			name:     "non-ApiError should not be retryable",
			err:      errors.New("generic error"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			result := isRetryableError(ctx, tt.err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRetry_Success(t *testing.T) {
	ctx := context.Background()
	callCount := 0

	result, err := retry(ctx, func() (*MockResponse, error) {
		callCount++
		return &MockResponse{statusCode: 200, data: "success"}, nil
	}, 3, 0)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 200, result.StatusCode())
	assert.Equal(t, "success", result.data)
	assert.Equal(t, 1, callCount) // Should succeed on first attempt
}

func TestRetry_SuccessAfterRetries(t *testing.T) {
	ctx := context.Background()
	callCount := 0

	result, err := retry(ctx, func() (*MockResponse, error) {
		callCount++
		if callCount < 3 {
			return &MockResponse{statusCode: 500}, nil
		}
		return &MockResponse{statusCode: 200, data: "success"}, nil
	}, 3, 0) // waitSec = 0 for faster test

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 200, result.StatusCode())
	assert.Equal(t, "success", result.data)
	assert.Equal(t, 3, callCount) // Should succeed on third attempt
}

func TestRetry_ExhaustRetries(t *testing.T) {
	ctx := context.Background()
	callCount := 0

	result, err := retry(ctx, func() (*MockResponse, error) {
		callCount++
		return &MockResponse{statusCode: 500}, nil
	}, 3, 0)

	assert.NoError(t, err) // No error from function itself
	assert.NotNil(t, result)
	assert.Equal(t, 500, result.StatusCode())
	assert.Equal(t, 3, callCount) // Should attempt all retries
}

func TestRetry_NonRetryableError(t *testing.T) {
	ctx := context.Background()
	callCount := 0

	result, err := retry(ctx, func() (*MockResponse, error) {
		callCount++
		return &MockResponse{statusCode: 400}, nil
	}, 3, 0)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 400, result.StatusCode())
	assert.Equal(t, 1, callCount) // Should not retry for 4xx errors
}

func TestRetry_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	callCount := 0

	// Cancel context after first call
	result, err := retry(ctx, func() (*MockResponse, error) {
		callCount++
		if callCount == 1 {
			cancel()
		}
		return &MockResponse{statusCode: 500}, nil
	}, 3, 1) // waitSec = 1 to allow context cancellation to take effect

	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
	assert.NotNil(t, result)
	assert.Equal(t, 500, result.StatusCode())
	assert.Equal(t, 1, callCount) // Should stop after context cancellation
}

func TestRetryableClient_CreateServiceWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	body := mc.CreateServiceJSONRequestBody{}
	expectedResponse := &mc.CreateServiceResponse{}

	mockApi.On("CreateServiceWithResponse", ctx, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil)

	result, err := client.CreateServiceWithResponse(ctx, body)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_CreateServiceWithResponse_RetryableError(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 2, 0)

	ctx := context.Background()
	body := mc.CreateServiceJSONRequestBody{}
	expectedResponse := &mc.CreateServiceResponse{}

	// Create a response with a retryable status code (500)
	retryableResponse := &mc.CreateServiceResponse{
		HTTPResponse: &http.Response{StatusCode: 500},
	}

	// First call returns 500, second succeeds
	mockApi.On("CreateServiceWithResponse", ctx, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(retryableResponse, nil).Once()
	mockApi.On("CreateServiceWithResponse", ctx, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil).Once()

	result, err := client.CreateServiceWithResponse(ctx, body)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_GetServiceWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	id := "test-id"
	params := &mc.GetServiceParams{}
	expectedResponse := &mc.GetServiceResponse{}

	mockApi.On("GetServiceWithResponse", ctx, id, params, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil)

	result, err := client.GetServiceWithResponse(ctx, id, params)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_DeleteServiceWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	id := "test-id"
	expectedResponse := &mc.DeleteServiceResponse{}

	mockApi.On("DeleteServiceWithResponse", ctx, id, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil)

	result, err := client.DeleteServiceWithResponse(ctx, id)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_UpdateServiceWithBodyWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	id := "test-id"
	contentType := "application/json"
	body := strings.NewReader("{}")
	expectedResponse := &mc.UpdateServiceResponse{}

	var sent []string
	mockApi.On("UpdateServiceWithBodyWithResponse", ctx, id, contentType, mock.Anything, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).
		Run(recordBody(t, &sent)).Return(expectedResponse, nil)

	result, err := client.UpdateServiceWithBodyWithResponse(ctx, id, contentType, body)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	assert.Equal(t, []string{"{}"}, sent)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_UpdateMessageSpoolWithBodyWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	serviceId := "test-service-id"
	contentType := "application/json"
	body := strings.NewReader("{}")
	expectedResponse := &mc.UpdateMessageSpoolResponse{}

	var sent []string
	mockApi.On("UpdateMessageSpoolWithBodyWithResponse", ctx, serviceId, contentType, mock.Anything, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).
		Run(recordBody(t, &sent)).Return(expectedResponse, nil)

	result, err := client.UpdateMessageSpoolWithBodyWithResponse(ctx, serviceId, contentType, body)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	assert.Equal(t, []string{"{}"}, sent)
	mockApi.AssertExpectations(t)
}

func recordBody(t *testing.T, sent *[]string) func(mock.Arguments) {
	return func(args mock.Arguments) {
		raw, err := io.ReadAll(args.Get(3).(io.Reader))
		if err != nil {
			t.Fatalf("could not read the request body: %v", err)
		}
		*sent = append(*sent, string(raw))
	}
}

func httpStatus(code int) *http.Response {
	return &http.Response{StatusCode: code}
}

func TestRetryableClient_UpdateServiceWithBodyWithResponse_RetrySendsSameBody(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)
	ctx := context.Background()
	const want = `{"name":"renamed"}`

	var sent []string
	mockApi.On("UpdateServiceWithBodyWithResponse", ctx, "test-id", "application/json", mock.Anything, mock.Anything).
		Run(recordBody(t, &sent)).Return(&mc.UpdateServiceResponse{HTTPResponse: httpStatus(503)}, nil).Once()
	mockApi.On("UpdateServiceWithBodyWithResponse", ctx, "test-id", "application/json", mock.Anything, mock.Anything).
		Run(recordBody(t, &sent)).Return(&mc.UpdateServiceResponse{HTTPResponse: httpStatus(200)}, nil).Once()

	result, err := client.UpdateServiceWithBodyWithResponse(ctx, "test-id", "application/json", strings.NewReader(want))

	assert.NoError(t, err)
	assert.Equal(t, 200, result.StatusCode())
	assert.Equal(t, []string{want, want}, sent)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_UpdateMessageSpoolWithBodyWithResponse_RetrySendsSameBody(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)
	ctx := context.Background()
	const want = `{"messageSpoolSizeInGB":50}`

	var sent []string
	mockApi.On("UpdateMessageSpoolWithBodyWithResponse", ctx, "test-service-id", "application/json", mock.Anything, mock.Anything).
		Run(recordBody(t, &sent)).Return(&mc.UpdateMessageSpoolResponse{HTTPResponse: httpStatus(503)}, nil).Once()
	mockApi.On("UpdateMessageSpoolWithBodyWithResponse", ctx, "test-service-id", "application/json", mock.Anything, mock.Anything).
		Run(recordBody(t, &sent)).Return(&mc.UpdateMessageSpoolResponse{HTTPResponse: httpStatus(202)}, nil).Once()

	result, err := client.UpdateMessageSpoolWithBodyWithResponse(ctx, "test-service-id", "application/json", strings.NewReader(want))

	assert.NoError(t, err)
	assert.Equal(t, 202, result.StatusCode())
	assert.Equal(t, []string{want, want}, sent)
	mockApi.AssertExpectations(t)
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("disk on fire") }

func TestRetryableClient_UpdateWithBody_UnreadableBodySendsNothing(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)
	ctx := context.Background()

	_, err := client.UpdateServiceWithBodyWithResponse(ctx, "test-id", "application/json", failingReader{})
	assert.ErrorContains(t, err, "disk on fire")

	_, err = client.UpdateMessageSpoolWithBodyWithResponse(ctx, "test-service-id", "application/json", failingReader{})
	assert.ErrorContains(t, err, "disk on fire")

	mockApi.AssertNotCalled(t, "UpdateServiceWithBodyWithResponse", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	mockApi.AssertNotCalled(t, "UpdateMessageSpoolWithBodyWithResponse", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestRetryableClient_GetServiceOperationWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	serviceId := "test-service-id"
	operationId := "test-operation-id"
	expectedResponse := &mc.GetServiceOperationResponse{}

	mockApi.On("GetServiceOperationWithResponse", ctx, serviceId, operationId, (*mc.GetServiceOperationParams)(nil), mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil)

	result, err := client.GetServiceOperationWithResponse(ctx, serviceId, operationId, nil)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_ResetBrokerPasswordsWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	serviceId := "test-service-id"
	body := mc.ResetBrokerPasswordsJSONRequestBody{
		Users: []mc.BrokerManagerUser{{Username: "mc-manager"}},
	}
	expectedResponse := &mc.ResetBrokerPasswordsResponse{
		HTTPResponse: &http.Response{StatusCode: 202},
	}

	mockApi.On("ResetBrokerPasswordsWithResponse", ctx, serviceId, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil).Once()

	result, err := client.ResetBrokerPasswordsWithResponse(ctx, serviceId, body)

	assert.NoError(t, err)
	assert.Same(t, expectedResponse, result)
	assert.Equal(t, 202, result.HTTPResponse.StatusCode)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_ResetBrokerPasswordsWithResponse_ServerErrorNotRetried(t *testing.T) {
	for _, status := range []int{500, 502, 503, 504} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			mockApi := &MockCRUDClient{}
			client := NewRetryableClient(mockApi, 3, 0)

			ctx := context.Background()
			serviceId := "test-service-id"
			body := mc.ResetBrokerPasswordsJSONRequestBody{
				Users: []mc.BrokerManagerUser{{Username: "mc-manager"}},
			}
			failed := &mc.ResetBrokerPasswordsResponse{
				HTTPResponse: &http.Response{StatusCode: status},
			}

			mockApi.On("ResetBrokerPasswordsWithResponse", ctx, serviceId, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(failed, nil).Once()

			result, err := client.ResetBrokerPasswordsWithResponse(ctx, serviceId, body)

			assert.NoError(t, err)
			assert.Same(t, failed, result)
			mockApi.AssertNumberOfCalls(t, "ResetBrokerPasswordsWithResponse", 1)
			mockApi.AssertExpectations(t)
		})
	}
}

func TestRetryableClient_ResetBrokerPasswordsWithResponse_ConflictNotRetried(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	serviceId := "test-service-id"
	body := mc.ResetBrokerPasswordsJSONRequestBody{
		Users: []mc.BrokerManagerUser{{Username: "mc-manager"}},
	}
	conflictResponse := &mc.ResetBrokerPasswordsResponse{
		HTTPResponse: &http.Response{StatusCode: 409},
	}

	mockApi.On("ResetBrokerPasswordsWithResponse", ctx, serviceId, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(conflictResponse, nil).Once()

	result, err := client.ResetBrokerPasswordsWithResponse(ctx, serviceId, body)

	assert.NoError(t, err)
	assert.Same(t, conflictResponse, result)
	mockApi.AssertNumberOfCalls(t, "ResetBrokerPasswordsWithResponse", 1)
	mockApi.AssertExpectations(t)
}

// Connection Endpoint Tests

// dmrTestServiceId is the service identifier used by the DMR wrapper tests.
const dmrTestServiceId = "service-id"

func TestRetryableClient_EnableDmrClusterWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	body := mc.EnableDmrClusterJSONRequestBody{}
	expectedResponse := &mc.EnableDmrClusterResponse{}

	mockApi.On("EnableDmrClusterWithResponse", ctx, dmrTestServiceId, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil)

	result, err := client.EnableDmrClusterWithResponse(ctx, dmrTestServiceId, body)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_EnableDmrClusterWithResponse_RetryableError(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 2, 0)

	ctx := context.Background()
	body := mc.EnableDmrClusterJSONRequestBody{}
	expectedResponse := &mc.EnableDmrClusterResponse{}
	retryableResponse := &mc.EnableDmrClusterResponse{
		HTTPResponse: &http.Response{StatusCode: 500},
	}

	mockApi.On("EnableDmrClusterWithResponse", ctx, dmrTestServiceId, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(retryableResponse, nil).Once()
	mockApi.On("EnableDmrClusterWithResponse", ctx, dmrTestServiceId, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil).Once()

	result, err := client.EnableDmrClusterWithResponse(ctx, dmrTestServiceId, body)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_DeleteDmrClusterWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	expectedResponse := &mc.DeleteDmrClusterResponse{}

	mockApi.On("DeleteDmrClusterWithResponse", ctx, dmrTestServiceId, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil)

	result, err := client.DeleteDmrClusterWithResponse(ctx, dmrTestServiceId)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_UpdateMateLinkEncryptionWithResponse_RetryableError(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 2, 0)

	ctx := context.Background()
	body := mc.UpdateMateLinkEncryptionJSONRequestBody{Enabled: true}
	expectedResponse := &mc.UpdateMateLinkEncryptionResponse{}
	retryableResponse := &mc.UpdateMateLinkEncryptionResponse{
		HTTPResponse: &http.Response{StatusCode: 502},
	}

	mockApi.On("UpdateMateLinkEncryptionWithResponse", ctx, dmrTestServiceId, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(retryableResponse, nil).Once()
	mockApi.On("UpdateMateLinkEncryptionWithResponse", ctx, dmrTestServiceId, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil).Once()

	result, err := client.UpdateMateLinkEncryptionWithResponse(ctx, dmrTestServiceId, body)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_CreateConnectionEndpointWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	serviceId := "test-service-id"
	body := mc.CreateConnectionEndpointJSONRequestBody{}
	expectedResponse := &mc.CreateConnectionEndpointResponse{}

	mockApi.On("CreateConnectionEndpointWithResponse", ctx, serviceId, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil)

	result, err := client.CreateConnectionEndpointWithResponse(ctx, serviceId, body)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_CreateConnectionEndpointWithResponse_RetryableError(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 2, 0)

	ctx := context.Background()
	serviceId := "test-service-id"
	body := mc.CreateConnectionEndpointJSONRequestBody{}
	expectedResponse := &mc.CreateConnectionEndpointResponse{}

	// Create a response with a retryable status code (503)
	retryableResponse := &mc.CreateConnectionEndpointResponse{
		HTTPResponse: &http.Response{StatusCode: 503},
	}

	// First call returns 503, second succeeds
	mockApi.On("CreateConnectionEndpointWithResponse", ctx, serviceId, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(retryableResponse, nil).Once()
	mockApi.On("CreateConnectionEndpointWithResponse", ctx, serviceId, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil).Once()

	result, err := client.CreateConnectionEndpointWithResponse(ctx, serviceId, body)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_GetConnectionEndpointsWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	serviceId := "test-service-id"
	expectedResponse := &mc.GetConnectionEndpointsResponse{}

	mockApi.On("GetConnectionEndpointsWithResponse", ctx, serviceId, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil)

	result, err := client.GetConnectionEndpointsWithResponse(ctx, serviceId)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_GetConnectionEndpointWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	serviceId := "test-service-id"
	connectionEndpointId := "test-endpoint-id"
	expectedResponse := &mc.GetConnectionEndpointResponse{}

	mockApi.On("GetConnectionEndpointWithResponse", ctx, serviceId, connectionEndpointId, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil)

	result, err := client.GetConnectionEndpointWithResponse(ctx, serviceId, connectionEndpointId)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_UpdateConnectionEndpointWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	serviceId := "test-service-id"
	connectionEndpointId := "test-endpoint-id"
	body := mc.UpdateConnectionEndpointJSONRequestBody{}
	expectedResponse := &mc.UpdateConnectionEndpointResponse{}

	mockApi.On("UpdateConnectionEndpointWithResponse", ctx, serviceId, connectionEndpointId, body, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil)

	result, err := client.UpdateConnectionEndpointWithResponse(ctx, serviceId, connectionEndpointId, body)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_DeleteConnectionEndpointWithResponse_Success(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	serviceId := "test-service-id"
	connectionEndpointId := "test-endpoint-id"
	expectedResponse := &mc.DeleteConnectionEndpointResponse{}

	mockApi.On("DeleteConnectionEndpointWithResponse", ctx, serviceId, connectionEndpointId, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedResponse, nil)

	result, err := client.DeleteConnectionEndpointWithResponse(ctx, serviceId, connectionEndpointId)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_NonRetryableError_DoesNotRetry(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 3, 0)

	ctx := context.Background()
	serviceId := "test-service-id"
	nonRetryableErr := MockApiError{statusCode: 404}

	mockApi.On("GetConnectionEndpointsWithResponse", ctx, serviceId, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(nil, nonRetryableErr).Once()

	result, err := client.GetConnectionEndpointsWithResponse(ctx, serviceId)

	assert.Error(t, err)
	assert.Equal(t, nonRetryableErr, err)
	assert.Nil(t, result)
	mockApi.AssertExpectations(t) // Should only be called once
}

// Test timing behavior (without waiting)
func TestRetry_TimingBehavior(t *testing.T) {
	ctx := context.Background()
	callCount := 0
	start := time.Now()

	result, err := retry(ctx, func() (*MockResponse, error) {
		callCount++
		return &MockResponse{statusCode: 500}, nil
	}, 2, 0) // waitSec = 0 for fast test

	duration := time.Since(start)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 500, result.StatusCode())
	assert.Equal(t, 2, callCount)
	// Should complete quickly since waitSec = 0
	assert.Less(t, duration, 100*time.Millisecond)
}

// Integration test combining multiple scenarios
func TestRetryableClient_IntegrationScenarios(t *testing.T) {
	t.Run("Service operation succeeds after connection endpoint fails", func(t *testing.T) {
		mockApi := &MockCRUDClient{}
		client := NewRetryableClient(mockApi, 2, 0)

		ctx := context.Background()
		serviceId := "test-service-id"

		// Connection endpoint fails with 404 (non-retryable)
		nonRetryableErr := MockApiError{statusCode: 404}
		mockApi.On("GetConnectionEndpointsWithResponse", ctx, serviceId, mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(nil, nonRetryableErr).Once()

		// Service operation succeeds
		expectedServiceResponse := &mc.GetServiceResponse{}
		mockApi.On("GetServiceWithResponse", ctx, serviceId, (*mc.GetServiceParams)(nil), mock.AnythingOfType("[]missioncontrol.RequestEditorFn")).Return(expectedServiceResponse, nil).Once()

		// Test connection endpoint failure
		endpointResult, endpointErr := client.GetConnectionEndpointsWithResponse(ctx, serviceId)
		assert.Error(t, endpointErr)
		assert.Equal(t, nonRetryableErr, endpointErr)
		assert.Nil(t, endpointResult)

		// Test service success
		serviceResult, serviceErr := client.GetServiceWithResponse(ctx, serviceId, nil)
		assert.NoError(t, serviceErr)
		assert.Equal(t, expectedServiceResponse, serviceResult)

		mockApi.AssertExpectations(t)
	})
}

// Test DNS name operations
func TestRetryableClient_GetConnectionEndpointDnsNamesWithResponse_Success(t *testing.T) {
	mockClient := &MockCRUDClient{}
	retryableClient := NewRetryableClient(mockClient, 3, 1)
	ctx := context.Background()

	expectedResponse := &mc.GetConnectionEndpointDnsNamesResponse{}
	mockClient.On("GetConnectionEndpointDnsNamesWithResponse", ctx, "service123", "endpoint456", mock.Anything).Return(expectedResponse, nil)

	response, err := retryableClient.GetConnectionEndpointDnsNamesWithResponse(ctx, "service123", "endpoint456")

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, response)
	mockClient.AssertExpectations(t)
}

func TestRetryableClient_CreateConnectionEndpointDnsNameWithResponse_Success(t *testing.T) {
	mockClient := &MockCRUDClient{}
	retryableClient := NewRetryableClient(mockClient, 3, 1)
	ctx := context.Background()

	body := mc.CreateConnectionEndpointDnsNameJSONRequestBody{
		DnsName: "api.example.com",
	}
	expectedResponse := &mc.CreateConnectionEndpointDnsNameResponse{}
	mockClient.On("CreateConnectionEndpointDnsNameWithResponse", ctx, "service123", "endpoint456", body, mock.Anything).Return(expectedResponse, nil)

	response, err := retryableClient.CreateConnectionEndpointDnsNameWithResponse(ctx, "service123", "endpoint456", body)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, response)
	mockClient.AssertExpectations(t)
}

func TestRetryableClient_DeleteConnectionEndpointDnsNameWithResponse_Success(t *testing.T) {
	mockClient := &MockCRUDClient{}
	retryableClient := NewRetryableClient(mockClient, 3, 1)
	ctx := context.Background()

	expectedResponse := &mc.DeleteConnectionEndpointDnsNameResponse{}
	mockClient.On("DeleteConnectionEndpointDnsNameWithResponse", ctx, "service123", "endpoint456", "api.example.com", mock.Anything).Return(expectedResponse, nil)

	response, err := retryableClient.DeleteConnectionEndpointDnsNameWithResponse(ctx, "service123", "endpoint456", "api.example.com")

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, response)
	mockClient.AssertExpectations(t)
}

func TestRetryableClient_MoveConnectionEndpointDnsNameWithResponse_Success(t *testing.T) {
	mockClient := &MockCRUDClient{}
	retryableClient := NewRetryableClient(mockClient, 3, 1)
	ctx := context.Background()

	body := mc.MoveConnectionEndpointDnsNameJSONRequestBody{
		TargetServiceId:            StringPtr("target-service"),
		TargetConnectionEndpointId: StringPtr("target-endpoint"),
	}
	expectedResponse := &mc.MoveConnectionEndpointDnsNameResponse{}
	mockClient.On("MoveConnectionEndpointDnsNameWithResponse", ctx, "service123", "endpoint456", "api.example.com", body, mock.Anything).Return(expectedResponse, nil)

	response, err := retryableClient.MoveConnectionEndpointDnsNameWithResponse(ctx, "service123", "endpoint456", "api.example.com", body)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, response)
	mockClient.AssertExpectations(t)
}

func TestRetryableClient_GetConnectionEndpointDnsNamesWithResponse_RetryableError(t *testing.T) {
	mockClient := &MockCRUDClient{}
	retryableClient := NewRetryableClient(mockClient, 2, 1)
	ctx := context.Background()

	// Create a response with a retryable status code (503)
	retryableResponse := &mc.GetConnectionEndpointDnsNamesResponse{
		HTTPResponse: &http.Response{StatusCode: 503},
	}

	// First call returns 503, second succeeds
	mockClient.On("GetConnectionEndpointDnsNamesWithResponse", ctx, "service123", "endpoint456", mock.Anything).Return(retryableResponse, nil).Once()

	// Second call succeeds
	expectedResponse := &mc.GetConnectionEndpointDnsNamesResponse{}
	mockClient.On("GetConnectionEndpointDnsNamesWithResponse", ctx, "service123", "endpoint456", mock.Anything).Return(expectedResponse, nil).Once()

	response, err := retryableClient.GetConnectionEndpointDnsNamesWithResponse(ctx, "service123", "endpoint456")

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, response)
	mockClient.AssertExpectations(t)
}

func TestRetryableClient_CreateConnectionEndpointDnsNameWithResponse_RetryableError(t *testing.T) {
	mockClient := &MockCRUDClient{}
	retryableClient := NewRetryableClient(mockClient, 2, 1)
	ctx := context.Background()

	body := mc.CreateConnectionEndpointDnsNameJSONRequestBody{
		DnsName: "api.example.com",
	}

	// Create a response with a retryable status code (502)
	retryableResponse := &mc.CreateConnectionEndpointDnsNameResponse{
		HTTPResponse: &http.Response{StatusCode: 502},
	}

	// First call returns 502, second succeeds
	mockClient.On("CreateConnectionEndpointDnsNameWithResponse", ctx, "service123", "endpoint456", body, mock.Anything).Return(retryableResponse, nil).Once()

	// Second call succeeds
	expectedResponse := &mc.CreateConnectionEndpointDnsNameResponse{}
	mockClient.On("CreateConnectionEndpointDnsNameWithResponse", ctx, "service123", "endpoint456", body, mock.Anything).Return(expectedResponse, nil).Once()

	response, err := retryableClient.CreateConnectionEndpointDnsNameWithResponse(ctx, "service123", "endpoint456", body)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, response)
	mockClient.AssertExpectations(t)
}

// Helper function for string pointers
func StringPtr(s string) *string {
	return &s
}

func TestRetryableClient_LdapManagementAccess_RetriesServerErrors(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 2, 0)
	ctx := context.Background()
	serverError := &http.Response{StatusCode: 502}
	editors := mock.AnythingOfType("[]missioncontrol.RequestEditorFn")

	getOk := &mc.GetLdapManagementAccessResponse{}
	mockApi.On("GetLdapManagementAccessWithResponse", ctx, dmrTestServiceId, editors).Return(&mc.GetLdapManagementAccessResponse{HTTPResponse: serverError}, nil).Once()
	mockApi.On("GetLdapManagementAccessWithResponse", ctx, dmrTestServiceId, editors).Return(getOk, nil).Once()

	createBody := mc.CreateLdapManagementAccessJSONRequestBody{Enabled: true}
	createOk := &mc.CreateLdapManagementAccessResponse{}
	mockApi.On("CreateLdapManagementAccessWithResponse", ctx, dmrTestServiceId, createBody, editors).Return(&mc.CreateLdapManagementAccessResponse{HTTPResponse: serverError}, nil).Once()
	mockApi.On("CreateLdapManagementAccessWithResponse", ctx, dmrTestServiceId, createBody, editors).Return(createOk, nil).Once()

	updateBody := mc.UpdateLdapManagementAccessJSONRequestBody{}
	updateOk := &mc.UpdateLdapManagementAccessResponse{}
	mockApi.On("UpdateLdapManagementAccessWithResponse", ctx, dmrTestServiceId, updateBody, editors).Return(&mc.UpdateLdapManagementAccessResponse{HTTPResponse: serverError}, nil).Once()
	mockApi.On("UpdateLdapManagementAccessWithResponse", ctx, dmrTestServiceId, updateBody, editors).Return(updateOk, nil).Once()

	deleteOk := &mc.DeleteLdapManagementAccessResponse{}
	mockApi.On("DeleteLdapManagementAccessWithResponse", ctx, dmrTestServiceId, editors).Return(&mc.DeleteLdapManagementAccessResponse{HTTPResponse: serverError}, nil).Once()
	mockApi.On("DeleteLdapManagementAccessWithResponse", ctx, dmrTestServiceId, editors).Return(deleteOk, nil).Once()

	got, err := client.GetLdapManagementAccessWithResponse(ctx, dmrTestServiceId)
	assert.NoError(t, err)
	assert.Same(t, getOk, got)
	created, err := client.CreateLdapManagementAccessWithResponse(ctx, dmrTestServiceId, createBody)
	assert.NoError(t, err)
	assert.Same(t, createOk, created)
	updated, err := client.UpdateLdapManagementAccessWithResponse(ctx, dmrTestServiceId, updateBody)
	assert.NoError(t, err)
	assert.Same(t, updateOk, updated)
	deleted, err := client.DeleteLdapManagementAccessWithResponse(ctx, dmrTestServiceId)
	assert.NoError(t, err)
	assert.Same(t, deleteOk, deleted)
	mockApi.AssertExpectations(t)
}

func TestRetryableClient_CertificateAuthorityOperationsRetryServerErrors(t *testing.T) {
	ctx := context.Background()
	status := func(code int) *http.Response { return &http.Response{StatusCode: code} }
	cases := []struct {
		method            string
		args              []interface{}
		failed, succeeded interface{}
		call              func(c *RetryableClientWithResponses) (int, error)
	}{
		{"GetClientCertificateAuthorityWithResponse", []interface{}{ctx, "svc", "ca", mock.Anything},
			&mc.GetClientCertificateAuthorityResponse{HTTPResponse: status(503)}, &mc.GetClientCertificateAuthorityResponse{HTTPResponse: status(200)},
			func(c *RetryableClientWithResponses) (int, error) {
				r, err := c.GetClientCertificateAuthorityWithResponse(ctx, "svc", "ca")
				return r.StatusCode(), err
			}},
		{"CreateClientCertificateAuthorityWithResponse", []interface{}{ctx, "svc", mock.Anything, mock.Anything},
			&mc.CreateClientCertificateAuthorityResponse{HTTPResponse: status(503)}, &mc.CreateClientCertificateAuthorityResponse{HTTPResponse: status(202)},
			func(c *RetryableClientWithResponses) (int, error) {
				r, err := c.CreateClientCertificateAuthorityWithResponse(ctx, "svc", mc.CreateClientCertificateAuthorityJSONRequestBody{})
				return r.StatusCode(), err
			}},
		{"UpdateClientCertificateAuthorityWithResponse", []interface{}{ctx, "svc", "ca", mock.Anything, mock.Anything},
			&mc.UpdateClientCertificateAuthorityResponse{HTTPResponse: status(503)}, &mc.UpdateClientCertificateAuthorityResponse{HTTPResponse: status(202)},
			func(c *RetryableClientWithResponses) (int, error) {
				r, err := c.UpdateClientCertificateAuthorityWithResponse(ctx, "svc", "ca", mc.UpdateClientCertificateAuthorityJSONRequestBody{})
				return r.StatusCode(), err
			}},
		{"DeleteClientCertificateAuthorityWithResponse", []interface{}{ctx, "svc", "ca", mock.Anything},
			&mc.DeleteClientCertificateAuthorityResponse{HTTPResponse: status(503)}, &mc.DeleteClientCertificateAuthorityResponse{HTTPResponse: status(202)},
			func(c *RetryableClientWithResponses) (int, error) {
				r, err := c.DeleteClientCertificateAuthorityWithResponse(ctx, "svc", "ca")
				return r.StatusCode(), err
			}},
		{"GetDomainCertificateAuthorityWithResponse", []interface{}{ctx, "svc", "ca", mock.Anything},
			&mc.GetDomainCertificateAuthorityResponse{HTTPResponse: status(503)}, &mc.GetDomainCertificateAuthorityResponse{HTTPResponse: status(200)},
			func(c *RetryableClientWithResponses) (int, error) {
				r, err := c.GetDomainCertificateAuthorityWithResponse(ctx, "svc", "ca")
				return r.StatusCode(), err
			}},
		{"CreateDomainCertificateAuthorityWithResponse", []interface{}{ctx, "svc", mock.Anything, mock.Anything},
			&mc.CreateDomainCertificateAuthorityResponse{HTTPResponse: status(503)}, &mc.CreateDomainCertificateAuthorityResponse{HTTPResponse: status(202)},
			func(c *RetryableClientWithResponses) (int, error) {
				r, err := c.CreateDomainCertificateAuthorityWithResponse(ctx, "svc", mc.CreateDomainCertificateAuthorityJSONRequestBody{})
				return r.StatusCode(), err
			}},
		{"UpdateDomainCertificateAuthorityWithResponse", []interface{}{ctx, "svc", "ca", mock.Anything, mock.Anything},
			&mc.UpdateDomainCertificateAuthorityResponse{HTTPResponse: status(503)}, &mc.UpdateDomainCertificateAuthorityResponse{HTTPResponse: status(202)},
			func(c *RetryableClientWithResponses) (int, error) {
				r, err := c.UpdateDomainCertificateAuthorityWithResponse(ctx, "svc", "ca", mc.UpdateDomainCertificateAuthorityJSONRequestBody{})
				return r.StatusCode(), err
			}},
		{"DeleteDomainCertificateAuthorityWithResponse", []interface{}{ctx, "svc", "ca", mock.Anything},
			&mc.DeleteDomainCertificateAuthorityResponse{HTTPResponse: status(503)}, &mc.DeleteDomainCertificateAuthorityResponse{HTTPResponse: status(202)},
			func(c *RetryableClientWithResponses) (int, error) {
				r, err := c.DeleteDomainCertificateAuthorityWithResponse(ctx, "svc", "ca")
				return r.StatusCode(), err
			}},
	}
	for _, tc := range cases {
		t.Run(tc.method, func(t *testing.T) {
			mockApi := &MockCRUDClient{}
			mockApi.On(tc.method, tc.args...).Return(tc.failed, nil).Once()
			mockApi.On(tc.method, tc.args...).Return(tc.succeeded, nil).Once()

			got, err := tc.call(NewRetryableClient(mockApi, 3, 0))

			assert.NoError(t, err)
			assert.Less(t, got, 500, "the 503 should have been retried")
			mockApi.AssertNumberOfCalls(t, tc.method, 2)
		})
	}
}

func TestRetryableClient_LdapAuthenticationProfile_RetriesServerErrors(t *testing.T) {
	mockApi := &MockCRUDClient{}
	client := NewRetryableClient(mockApi, 2, 0)
	ctx := context.Background()
	serverError := &http.Response{StatusCode: 502}
	editors := mock.AnythingOfType("[]missioncontrol.RequestEditorFn")
	profile := "corporate_ad"

	pageNumber, pageSize := int32(2), int32(5)
	listParams := &mc.GetLdapAuthenticationProfilesParams{PageNumber: &pageNumber, PageSize: &pageSize}
	listOk := &mc.GetLdapAuthenticationProfilesResponse{}
	mockApi.On("GetLdapAuthenticationProfilesWithResponse", ctx, dmrTestServiceId, listParams, editors).Return(&mc.GetLdapAuthenticationProfilesResponse{HTTPResponse: serverError}, nil).Once()
	mockApi.On("GetLdapAuthenticationProfilesWithResponse", ctx, dmrTestServiceId, listParams, editors).Return(listOk, nil).Once()

	getOk := &mc.GetLdapAuthenticationProfileResponse{}
	mockApi.On("GetLdapAuthenticationProfileWithResponse", ctx, dmrTestServiceId, profile, editors).Return(&mc.GetLdapAuthenticationProfileResponse{HTTPResponse: serverError}, nil).Once()
	mockApi.On("GetLdapAuthenticationProfileWithResponse", ctx, dmrTestServiceId, profile, editors).Return(getOk, nil).Once()

	createBody := mc.CreateLdapAuthenticationProfileJSONRequestBody{Name: profile, Enabled: true, LdapServerOne: "ldap://ldap.example.org:389", SearchBaseDn: "dc=example,dc=org"}
	createOk := &mc.CreateLdapAuthenticationProfileResponse{}
	mockApi.On("CreateLdapAuthenticationProfileWithResponse", ctx, dmrTestServiceId, createBody, editors).Return(&mc.CreateLdapAuthenticationProfileResponse{HTTPResponse: serverError}, nil).Once()
	mockApi.On("CreateLdapAuthenticationProfileWithResponse", ctx, dmrTestServiceId, createBody, editors).Return(createOk, nil).Once()

	disabled := false
	updateBody := mc.UpdateLdapAuthenticationProfileJSONRequestBody{Enabled: &disabled}
	updateOk := &mc.UpdateLdapAuthenticationProfileResponse{}
	mockApi.On("UpdateLdapAuthenticationProfileWithResponse", ctx, dmrTestServiceId, profile, updateBody, editors).Return(&mc.UpdateLdapAuthenticationProfileResponse{HTTPResponse: serverError}, nil).Once()
	mockApi.On("UpdateLdapAuthenticationProfileWithResponse", ctx, dmrTestServiceId, profile, updateBody, editors).Return(updateOk, nil).Once()

	deleteOk := &mc.DeleteLdapAuthenticationProfileResponse{}
	mockApi.On("DeleteLdapAuthenticationProfileWithResponse", ctx, dmrTestServiceId, profile, editors).Return(&mc.DeleteLdapAuthenticationProfileResponse{HTTPResponse: serverError}, nil).Once()
	mockApi.On("DeleteLdapAuthenticationProfileWithResponse", ctx, dmrTestServiceId, profile, editors).Return(deleteOk, nil).Once()

	listed, err := client.GetLdapAuthenticationProfilesWithResponse(ctx, dmrTestServiceId, listParams)
	assert.NoError(t, err)
	assert.Same(t, listOk, listed)
	got, err := client.GetLdapAuthenticationProfileWithResponse(ctx, dmrTestServiceId, profile)
	assert.NoError(t, err)
	assert.Same(t, getOk, got)
	created, err := client.CreateLdapAuthenticationProfileWithResponse(ctx, dmrTestServiceId, createBody)
	assert.NoError(t, err)
	assert.Same(t, createOk, created)
	updated, err := client.UpdateLdapAuthenticationProfileWithResponse(ctx, dmrTestServiceId, profile, updateBody)
	assert.NoError(t, err)
	assert.Same(t, updateOk, updated)
	deleted, err := client.DeleteLdapAuthenticationProfileWithResponse(ctx, dmrTestServiceId, profile)
	assert.NoError(t, err)
	assert.Same(t, deleteOk, deleted)
	mockApi.AssertExpectations(t)
}
