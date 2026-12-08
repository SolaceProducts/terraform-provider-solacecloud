package apiclient

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"io"
	"reflect"
	mc "terraform-provider-solacecloud/missioncontrol"
	"time"
)

type RetryableClientWithResponses struct {
	api         CRUDClientWithResponses
	maxRetries  int
	waitSeconds int
}

type ApiError interface {
	StatusCode() int
}

type CRUDClientWithResponses interface {
	CreateServiceWithResponse(ctx context.Context, body mc.CreateServiceJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateServiceResponse, error)
	GetServiceWithResponse(ctx context.Context, id string, params *mc.GetServiceParams, reqEditors ...mc.RequestEditorFn) (*mc.GetServiceResponse, error)
	DeleteServiceWithResponse(ctx context.Context, id string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteServiceResponse, error)
	UpdateServiceWithBodyWithResponse(ctx context.Context, id string, contentType string, body io.Reader, reqEditors ...mc.RequestEditorFn) (*mc.UpdateServiceResponse, error)
	UpdateMessageSpoolWithBodyWithResponse(ctx context.Context, serviceId string, contentType string, body io.Reader, reqEditors ...mc.RequestEditorFn) (*mc.UpdateMessageSpoolResponse, error)
	GetServiceOperationWithResponse(ctx context.Context, serviceId string, operationId string, params *mc.GetServiceOperationParams, reqEditors ...mc.RequestEditorFn) (*mc.GetServiceOperationResponse, error)
	ResetBrokerPasswordsWithResponse(ctx context.Context, serviceId string, body mc.ResetBrokerPasswordsJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.ResetBrokerPasswordsResponse, error)

	// DMR cluster operations
	EnableDmrClusterWithResponse(ctx context.Context, serviceId string, body mc.EnableDmrClusterJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.EnableDmrClusterResponse, error)
	DeleteDmrClusterWithResponse(ctx context.Context, serviceId string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteDmrClusterResponse, error)
	UpdateMateLinkEncryptionWithResponse(ctx context.Context, serviceId string, body mc.UpdateMateLinkEncryptionJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateMateLinkEncryptionResponse, error)

	// LDAP management access operations
	GetLdapManagementAccessWithResponse(ctx context.Context, serviceId string, reqEditors ...mc.RequestEditorFn) (*mc.GetLdapManagementAccessResponse, error)
	CreateLdapManagementAccessWithResponse(ctx context.Context, serviceId string, body mc.CreateLdapManagementAccessJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateLdapManagementAccessResponse, error)
	UpdateLdapManagementAccessWithResponse(ctx context.Context, serviceId string, body mc.UpdateLdapManagementAccessJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateLdapManagementAccessResponse, error)
	DeleteLdapManagementAccessWithResponse(ctx context.Context, serviceId string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteLdapManagementAccessResponse, error)

	// LDAP authentication profile operations
	GetLdapAuthenticationProfilesWithResponse(ctx context.Context, serviceId string, params *mc.GetLdapAuthenticationProfilesParams, reqEditors ...mc.RequestEditorFn) (*mc.GetLdapAuthenticationProfilesResponse, error)
	GetLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, profileName string, reqEditors ...mc.RequestEditorFn) (*mc.GetLdapAuthenticationProfileResponse, error)
	CreateLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, body mc.CreateLdapAuthenticationProfileJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateLdapAuthenticationProfileResponse, error)
	UpdateLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, profileName string, body mc.UpdateLdapAuthenticationProfileJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateLdapAuthenticationProfileResponse, error)
	DeleteLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, profileName string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteLdapAuthenticationProfileResponse, error)

	// Connection Endpoint operations
	CreateConnectionEndpointWithResponse(ctx context.Context, serviceId string, body mc.CreateConnectionEndpointJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateConnectionEndpointResponse, error)
	GetConnectionEndpointsWithResponse(ctx context.Context, serviceId string, reqEditors ...mc.RequestEditorFn) (*mc.GetConnectionEndpointsResponse, error)
	GetConnectionEndpointWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, reqEditors ...mc.RequestEditorFn) (*mc.GetConnectionEndpointResponse, error)
	UpdateConnectionEndpointWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, body mc.UpdateConnectionEndpointJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateConnectionEndpointResponse, error)
	DeleteConnectionEndpointWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteConnectionEndpointResponse, error)

	// DNS Name operations
	GetConnectionEndpointDnsNamesWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, reqEditors ...mc.RequestEditorFn) (*mc.GetConnectionEndpointDnsNamesResponse, error)
	CreateConnectionEndpointDnsNameWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, body mc.CreateConnectionEndpointDnsNameJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateConnectionEndpointDnsNameResponse, error)
	DeleteConnectionEndpointDnsNameWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, dnsName string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteConnectionEndpointDnsNameResponse, error)
	MoveConnectionEndpointDnsNameWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, dnsName string, body mc.MoveConnectionEndpointDnsNameJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.MoveConnectionEndpointDnsNameResponse, error)

	// Certificate authority operations
	GetClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...mc.RequestEditorFn) (*mc.GetClientCertificateAuthorityResponse, error)
	CreateClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, body mc.CreateClientCertificateAuthorityJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateClientCertificateAuthorityResponse, error)
	UpdateClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, body mc.UpdateClientCertificateAuthorityJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateClientCertificateAuthorityResponse, error)
	DeleteClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteClientCertificateAuthorityResponse, error)
	GetDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...mc.RequestEditorFn) (*mc.GetDomainCertificateAuthorityResponse, error)
	CreateDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, body mc.CreateDomainCertificateAuthorityJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateDomainCertificateAuthorityResponse, error)
	UpdateDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, body mc.UpdateDomainCertificateAuthorityJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateDomainCertificateAuthorityResponse, error)
	DeleteDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteDomainCertificateAuthorityResponse, error)
}

func NewRetryableClient(api CRUDClientWithResponses, maxRetries, waitSeconds int) *RetryableClientWithResponses {
	return &RetryableClientWithResponses{api, maxRetries, waitSeconds}
}

func isRetryableError(ctx context.Context, err error) bool {
	tflog.Info(ctx, "Checking if error is retryable", map[string]interface{}{
		"error":          err.Error(),
		"error_type":     fmt.Sprintf("%T", err),
		"error_detailed": fmt.Sprintf("%+v", err),
		"error_struct":   fmt.Sprintf("%#v", err),
	})

	var apiErr ApiError
	if errors.As(err, &apiErr) {
		statusCode := apiErr.StatusCode()
		// retry on 500 or conflict
		return (statusCode >= 500 && statusCode < 600) || statusCode == 409
	}
	tflog.Info(ctx, "Error is not ApiError, not retrying")
	return false
}

func isRetryableResponse(resp ApiError) bool {
	if resp == nil {
		return false
	}
	// Check if the underlying value is nil (not just the interface)
	// This handles the case where we have a typed nil pointer
	// this should never happen but it happens witH mocks sometimes
	v := reflect.ValueOf(resp)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return false
	}
	statusCode := resp.StatusCode()
	return statusCode >= 500 && statusCode < 600
}

func retry[T ApiError](ctx context.Context, fn func() (T, error), maxRetries, waitSec int) (T, error) {
	var lastErr error
	var lastRequest T
	for attempt := 0; attempt < maxRetries; attempt++ {
		result, err := fn()
		lastErr = err
		lastRequest = result
		if !isRetryableResponse(result) {
			return result, err
		}
		if attempt < maxRetries-1 {
			select {
			case <-ctx.Done():
				return lastRequest, ctx.Err()
			case <-time.After(time.Duration(waitSec) * time.Second):
				tflog.Info(ctx, "Failed once, Retrying...", map[string]interface{}{})
				// retry
			}
		}
	}
	// should never happen
	return lastRequest, lastErr
}

func (w *RetryableClientWithResponses) CreateServiceWithResponse(ctx context.Context, body mc.CreateServiceJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateServiceResponse, error) {
	return retry(ctx, func() (*mc.CreateServiceResponse, error) {
		return w.api.CreateServiceWithResponse(ctx, body)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) GetServiceWithResponse(ctx context.Context, id string, params *mc.GetServiceParams, reqEditors ...mc.RequestEditorFn) (*mc.GetServiceResponse, error) {
	return retry(ctx, func() (*mc.GetServiceResponse, error) {
		return w.api.GetServiceWithResponse(ctx, id, params, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) DeleteServiceWithResponse(ctx context.Context, id string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteServiceResponse, error) {
	return retry(ctx, func() (*mc.DeleteServiceResponse, error) {
		return w.api.DeleteServiceWithResponse(ctx, id, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

// A reader is used up by the first attempt, so each retry gets a new reader over the same bytes.
func (w *RetryableClientWithResponses) UpdateServiceWithBodyWithResponse(ctx context.Context, id string, contentType string, body io.Reader, reqEditors ...mc.RequestEditorFn) (*mc.UpdateServiceResponse, error) {
	raw, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}
	return retry(ctx, func() (*mc.UpdateServiceResponse, error) {
		return w.api.UpdateServiceWithBodyWithResponse(ctx, id, contentType, bytes.NewReader(raw), reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) UpdateMessageSpoolWithBodyWithResponse(ctx context.Context, serviceId string, contentType string, body io.Reader, reqEditors ...mc.RequestEditorFn) (*mc.UpdateMessageSpoolResponse, error) {
	raw, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}
	return retry(ctx, func() (*mc.UpdateMessageSpoolResponse, error) {
		return w.api.UpdateMessageSpoolWithBodyWithResponse(ctx, serviceId, contentType, bytes.NewReader(raw), reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) GetServiceOperationWithResponse(ctx context.Context, serviceId string, operationId string, params *mc.GetServiceOperationParams, reqEditors ...mc.RequestEditorFn) (*mc.GetServiceOperationResponse, error) {
	return retry(ctx, func() (*mc.GetServiceOperationResponse, error) {
		return w.api.GetServiceOperationWithResponse(ctx, serviceId, operationId, params, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

// Not retried: every call generates new passwords, and a 5xx such as a 503 can arrive after the
// reset started, so a replay could get a 409 or rotate twice.
func (w *RetryableClientWithResponses) ResetBrokerPasswordsWithResponse(ctx context.Context, serviceId string, body mc.ResetBrokerPasswordsJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.ResetBrokerPasswordsResponse, error) {
	return w.api.ResetBrokerPasswordsWithResponse(ctx, serviceId, body, reqEditors...)
}

func (w *RetryableClientWithResponses) EnableDmrClusterWithResponse(ctx context.Context, serviceId string, body mc.EnableDmrClusterJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.EnableDmrClusterResponse, error) {
	return retry(ctx, func() (*mc.EnableDmrClusterResponse, error) {
		return w.api.EnableDmrClusterWithResponse(ctx, serviceId, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) DeleteDmrClusterWithResponse(ctx context.Context, serviceId string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteDmrClusterResponse, error) {
	return retry(ctx, func() (*mc.DeleteDmrClusterResponse, error) {
		return w.api.DeleteDmrClusterWithResponse(ctx, serviceId, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) UpdateMateLinkEncryptionWithResponse(ctx context.Context, serviceId string, body mc.UpdateMateLinkEncryptionJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateMateLinkEncryptionResponse, error) {
	return retry(ctx, func() (*mc.UpdateMateLinkEncryptionResponse, error) {
		return w.api.UpdateMateLinkEncryptionWithResponse(ctx, serviceId, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

// LDAP management access operations
func (w *RetryableClientWithResponses) GetLdapManagementAccessWithResponse(ctx context.Context, serviceId string, reqEditors ...mc.RequestEditorFn) (*mc.GetLdapManagementAccessResponse, error) {
	return retry(ctx, func() (*mc.GetLdapManagementAccessResponse, error) {
		return w.api.GetLdapManagementAccessWithResponse(ctx, serviceId, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) CreateLdapManagementAccessWithResponse(ctx context.Context, serviceId string, body mc.CreateLdapManagementAccessJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateLdapManagementAccessResponse, error) {
	return retry(ctx, func() (*mc.CreateLdapManagementAccessResponse, error) {
		return w.api.CreateLdapManagementAccessWithResponse(ctx, serviceId, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) UpdateLdapManagementAccessWithResponse(ctx context.Context, serviceId string, body mc.UpdateLdapManagementAccessJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateLdapManagementAccessResponse, error) {
	return retry(ctx, func() (*mc.UpdateLdapManagementAccessResponse, error) {
		return w.api.UpdateLdapManagementAccessWithResponse(ctx, serviceId, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) DeleteLdapManagementAccessWithResponse(ctx context.Context, serviceId string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteLdapManagementAccessResponse, error) {
	return retry(ctx, func() (*mc.DeleteLdapManagementAccessResponse, error) {
		return w.api.DeleteLdapManagementAccessWithResponse(ctx, serviceId, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

// LDAP authentication profile operations
func (w *RetryableClientWithResponses) GetLdapAuthenticationProfilesWithResponse(ctx context.Context, serviceId string, params *mc.GetLdapAuthenticationProfilesParams, reqEditors ...mc.RequestEditorFn) (*mc.GetLdapAuthenticationProfilesResponse, error) {
	return retry(ctx, func() (*mc.GetLdapAuthenticationProfilesResponse, error) {
		return w.api.GetLdapAuthenticationProfilesWithResponse(ctx, serviceId, params, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) GetLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, profileName string, reqEditors ...mc.RequestEditorFn) (*mc.GetLdapAuthenticationProfileResponse, error) {
	return retry(ctx, func() (*mc.GetLdapAuthenticationProfileResponse, error) {
		return w.api.GetLdapAuthenticationProfileWithResponse(ctx, serviceId, profileName, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) CreateLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, body mc.CreateLdapAuthenticationProfileJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateLdapAuthenticationProfileResponse, error) {
	return retry(ctx, func() (*mc.CreateLdapAuthenticationProfileResponse, error) {
		return w.api.CreateLdapAuthenticationProfileWithResponse(ctx, serviceId, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) UpdateLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, profileName string, body mc.UpdateLdapAuthenticationProfileJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateLdapAuthenticationProfileResponse, error) {
	return retry(ctx, func() (*mc.UpdateLdapAuthenticationProfileResponse, error) {
		return w.api.UpdateLdapAuthenticationProfileWithResponse(ctx, serviceId, profileName, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) DeleteLdapAuthenticationProfileWithResponse(ctx context.Context, serviceId string, profileName string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteLdapAuthenticationProfileResponse, error) {
	return retry(ctx, func() (*mc.DeleteLdapAuthenticationProfileResponse, error) {
		return w.api.DeleteLdapAuthenticationProfileWithResponse(ctx, serviceId, profileName, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

// GetServiceOperationWithResponseAndParams is the new version that accepts params for DNS operations
func (w *RetryableClientWithResponses) GetServiceOperationWithResponseAndParams(ctx context.Context, serviceId string, operationId string, params *mc.GetServiceOperationParams, reqEditors ...mc.RequestEditorFn) (*mc.GetServiceOperationResponse, error) {
	return retry(ctx, func() (*mc.GetServiceOperationResponse, error) {
		return w.api.GetServiceOperationWithResponse(ctx, serviceId, operationId, params, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

// Connection Endpoint operations
func (w *RetryableClientWithResponses) CreateConnectionEndpointWithResponse(ctx context.Context, serviceId string, body mc.CreateConnectionEndpointJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateConnectionEndpointResponse, error) {
	return retry(ctx, func() (*mc.CreateConnectionEndpointResponse, error) {
		return w.api.CreateConnectionEndpointWithResponse(ctx, serviceId, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) GetConnectionEndpointsWithResponse(ctx context.Context, serviceId string, reqEditors ...mc.RequestEditorFn) (*mc.GetConnectionEndpointsResponse, error) {
	return retry(ctx, func() (*mc.GetConnectionEndpointsResponse, error) {
		return w.api.GetConnectionEndpointsWithResponse(ctx, serviceId, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) GetConnectionEndpointWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, reqEditors ...mc.RequestEditorFn) (*mc.GetConnectionEndpointResponse, error) {
	return retry(ctx, func() (*mc.GetConnectionEndpointResponse, error) {
		return w.api.GetConnectionEndpointWithResponse(ctx, serviceId, connectionEndpointId, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) DeleteConnectionEndpointWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteConnectionEndpointResponse, error) {
	return retry(ctx, func() (*mc.DeleteConnectionEndpointResponse, error) {
		return w.api.DeleteConnectionEndpointWithResponse(ctx, serviceId, connectionEndpointId, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) UpdateConnectionEndpointWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, body mc.UpdateConnectionEndpointJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateConnectionEndpointResponse, error) {
	return retry(ctx, func() (*mc.UpdateConnectionEndpointResponse, error) {
		return w.api.UpdateConnectionEndpointWithResponse(ctx, serviceId, connectionEndpointId, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

// DNS Name wrapper methods
func (w *RetryableClientWithResponses) GetConnectionEndpointDnsNamesWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, reqEditors ...mc.RequestEditorFn) (*mc.GetConnectionEndpointDnsNamesResponse, error) {
	return retry(ctx, func() (*mc.GetConnectionEndpointDnsNamesResponse, error) {
		return w.api.GetConnectionEndpointDnsNamesWithResponse(ctx, serviceId, connectionEndpointId, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) CreateConnectionEndpointDnsNameWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, body mc.CreateConnectionEndpointDnsNameJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateConnectionEndpointDnsNameResponse, error) {
	return retry(ctx, func() (*mc.CreateConnectionEndpointDnsNameResponse, error) {
		return w.api.CreateConnectionEndpointDnsNameWithResponse(ctx, serviceId, connectionEndpointId, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) DeleteConnectionEndpointDnsNameWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, dnsName string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteConnectionEndpointDnsNameResponse, error) {
	return retry(ctx, func() (*mc.DeleteConnectionEndpointDnsNameResponse, error) {
		return w.api.DeleteConnectionEndpointDnsNameWithResponse(ctx, serviceId, connectionEndpointId, dnsName, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) MoveConnectionEndpointDnsNameWithResponse(ctx context.Context, serviceId string, connectionEndpointId string, dnsName string, body mc.MoveConnectionEndpointDnsNameJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.MoveConnectionEndpointDnsNameResponse, error) {
	return retry(ctx, func() (*mc.MoveConnectionEndpointDnsNameResponse, error) {
		return w.api.MoveConnectionEndpointDnsNameWithResponse(ctx, serviceId, connectionEndpointId, dnsName, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

// Certificate authority operations
func (w *RetryableClientWithResponses) GetClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...mc.RequestEditorFn) (*mc.GetClientCertificateAuthorityResponse, error) {
	return retry(ctx, func() (*mc.GetClientCertificateAuthorityResponse, error) {
		return w.api.GetClientCertificateAuthorityWithResponse(ctx, serviceId, certificateAuthorityName, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) CreateClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, body mc.CreateClientCertificateAuthorityJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateClientCertificateAuthorityResponse, error) {
	return retry(ctx, func() (*mc.CreateClientCertificateAuthorityResponse, error) {
		return w.api.CreateClientCertificateAuthorityWithResponse(ctx, serviceId, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) UpdateClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, body mc.UpdateClientCertificateAuthorityJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateClientCertificateAuthorityResponse, error) {
	return retry(ctx, func() (*mc.UpdateClientCertificateAuthorityResponse, error) {
		return w.api.UpdateClientCertificateAuthorityWithResponse(ctx, serviceId, certificateAuthorityName, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) DeleteClientCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteClientCertificateAuthorityResponse, error) {
	return retry(ctx, func() (*mc.DeleteClientCertificateAuthorityResponse, error) {
		return w.api.DeleteClientCertificateAuthorityWithResponse(ctx, serviceId, certificateAuthorityName, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) GetDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...mc.RequestEditorFn) (*mc.GetDomainCertificateAuthorityResponse, error) {
	return retry(ctx, func() (*mc.GetDomainCertificateAuthorityResponse, error) {
		return w.api.GetDomainCertificateAuthorityWithResponse(ctx, serviceId, certificateAuthorityName, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) CreateDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, body mc.CreateDomainCertificateAuthorityJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.CreateDomainCertificateAuthorityResponse, error) {
	return retry(ctx, func() (*mc.CreateDomainCertificateAuthorityResponse, error) {
		return w.api.CreateDomainCertificateAuthorityWithResponse(ctx, serviceId, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) UpdateDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, body mc.UpdateDomainCertificateAuthorityJSONRequestBody, reqEditors ...mc.RequestEditorFn) (*mc.UpdateDomainCertificateAuthorityResponse, error) {
	return retry(ctx, func() (*mc.UpdateDomainCertificateAuthorityResponse, error) {
		return w.api.UpdateDomainCertificateAuthorityWithResponse(ctx, serviceId, certificateAuthorityName, body, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}

func (w *RetryableClientWithResponses) DeleteDomainCertificateAuthorityWithResponse(ctx context.Context, serviceId string, certificateAuthorityName string, reqEditors ...mc.RequestEditorFn) (*mc.DeleteDomainCertificateAuthorityResponse, error) {
	return retry(ctx, func() (*mc.DeleteDomainCertificateAuthorityResponse, error) {
		return w.api.DeleteDomainCertificateAuthorityWithResponse(ctx, serviceId, certificateAuthorityName, reqEditors...)
	}, w.maxRetries, w.waitSeconds)
}
