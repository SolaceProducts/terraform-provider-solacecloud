package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"sync"
	"terraform-provider-solacecloud/missioncontrol"

	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/jarcoal/httpmock"
	"github.com/labstack/gommon/random"
	"github.com/oapi-codegen/oapi-codegen/v2/pkg/securityprovider"
)

// This is a test framework for the Solace Cloud Terraform provider.
// All shared test code should be saved in this file.

const (
	eventBrokerServicesPath = "/api/v2/missionControl/eventBrokerServices/"
	operationsPath          = "/operations/"
)

const (
	connectionEndpointsPath = "/connectionEndpoints/"
	dnsNamesPath            = "/dnsNames"
)

type TestInstance struct {
	baseUrl   string
	mockedApi bool
	client    *missioncontrol.ClientWithResponses
}

// constructor that initializes base_url from enviornment variable
func NewTestInstance() *TestInstance {
	return &TestInstance{
		baseUrl:   "https://api.solace.com",
		mockedApi: false,
	}
}

func (provider *TestInstance) IsMocked() bool {
	return provider.mockedApi
}

func (provider *TestInstance) GetBaseURL() string {
	return provider.baseUrl
}
func (provider *TestInstance) GetClient() *missioncontrol.ClientWithResponses {
	return provider.client
}

// defaultTestDatacenterId is the datacenter the mocked fixtures report and the tests create
// services in when SOLACE_TEST_DATACENTER_ID is not set.
const defaultTestDatacenterId = "gke-gcp-us-central1-a"

// TestDatacenterId is the datacenter the tests create services in. SOLACE_TEST_DATACENTER_ID
// overrides it, so a run against a real API can use a datacenter that has capacity there.
func TestDatacenterId() string {
	if override := os.Getenv("SOLACE_TEST_DATACENTER_ID"); override != "" {
		return override
	}
	return defaultTestDatacenterId
}

func (provider *TestInstance) Init(params ConfigurableParams) {
	baseUrl := os.Getenv("SOLACE_BASE_URL")
	provider.baseUrl = baseUrl
	if baseUrl == "" {
		provider.baseUrl = "http://" + random.String(15) + ".com"
		tflog.Info(context.Background(), fmt.Sprintf("Base Url Assigned: %s", provider.baseUrl))
		provider.mockedApi = true
		httpmock.Activate()
		provider.SetupDefaultMocks(params)
		return
	} else {
		provider.setupHttpClient(context.Background())

	}

}

func (provider *TestInstance) setupHttpClient(ctx context.Context) {
	baseUrl := provider.baseUrl
	apiToken := os.Getenv("SOLACECLOUD_API_TOKEN")
	tokenAuth, _ := securityprovider.NewSecurityProviderBearerToken(apiToken)
	apiClient, err := missioncontrol.NewClientWithResponses(
		baseUrl,
		missioncontrol.WithRequestEditorFn(tokenAuth.Intercept),
		// Add a Request Editor to set the Content-Type to JSON for all requests
		func(c *missioncontrol.Client) error {
			c.RequestEditors = append(c.RequestEditors, func(ctx context.Context, req *http.Request) error {
				req.Header.Set("Accept", "application/json")
				return nil
			})
			return nil
		})
	if err != nil {
		// Handle the error appropriately - could log, panic, or return depending on requirements
		panic("Failed to create API client: " + err.Error())
	}
	provider.client = apiClient
}

func JsonResponder(status int, body string) httpmock.Responder {
	//json header
	return httpmock.NewStringResponder(status, body).HeaderAdd(http.Header{
		"Content-Type": []string{"application/json"},
	})
}

type ConfigurableParams struct {
	ServiceName          string
	ServiceClass         string
	ServiceId            string
	Locked               bool
	MaxSpoolUsage        int
	OwnerId              string
	CustomRouterName     string
	SshTlsPort           int
	DnsName              string
	ConnectionEndpointId string
	// DNS Name move specific params
	TargetServiceId            string
	TargetConnectionEndpointId string
	// DMR shape of the mocked service. When DmrOff is true the broker has no "cluster"
	// object, matching a service created without Dynamic Message Routing.
	DmrOff      bool
	ClusterName string
	// MateLinkOff makes the mocked broker report mate-link encryption disabled.
	MateLinkOff bool
	// Resets per user (mc-editor, mc-manager, mc-viewer); 0 or no entry means the original password.
	PasswordGenerations map[string]int
	// NoManagerCredential omits the mission control manager credential from the mocked
	// service, as older broker versions do.
	NoManagerCredential bool
}

func (provider *TestInstance) SetupDefaultMocks(params ConfigurableParams) {
	if params.ServiceId == "" {
		params.ServiceId = "6q1p55o6ovr"
	}
	if params.MaxSpoolUsage == 0 {
		params.MaxSpoolUsage = 200
	}

	if params.OwnerId == "" {
		params.OwnerId = "67tr8tkuel"
	}

	if params.SshTlsPort == 0 {
		params.SshTlsPort = 22
	}

	httpmock.RegisterResponder(
		"POST",
		provider.baseUrl+"/api/v2/missionControl/eventBrokerServices",
		JsonResponder(202, CreateServiceOperationResponse(params)))

	httpmock.RegisterResponder("GET", provider.baseUrl+eventBrokerServicesPath+params.ServiceId,
		JsonResponder(200, CreateGetServiceResponse(params)))

	httpmock.RegisterResponder("GET", provider.baseUrl+eventBrokerServicesPath+params.ServiceId+"?expand=broker,serviceConnectionEndpoints,allowedActions,messageSpoolDetails",
		JsonResponder(200, CreateGetServiceResponse(params)))

	httpmock.RegisterResponder("GET", provider.baseUrl+eventBrokerServicesPath+params.ServiceId+"/connectionEndpoints",
		JsonResponder(200, CreateGetConnectionEndpointsResponse(params)))

	httpmock.RegisterResponder("DELETE", provider.baseUrl+eventBrokerServicesPath+params.ServiceId,
		JsonResponder(202, `
{
    "data": {
        "id": "797mg2xoffj",
        "type": "operation",
        "operationType": "deleteService",
        "createdBy": "67tr8tkuel",
        "createdTime": "2025-02-19T02:19:16Z",
        "completedTime": "2025-02-19T02:19:16Z",
        "resourceId": "`+params.ServiceId+`",
        "resourceType": "service",
        "status": "PENDING",
        "error": null
    }
}`))

	httpmock.RegisterResponder("GET", provider.GetBaseURL()+eventBrokerServicesPath+params.ServiceId+"/connectionEndpoints/80dx8er674q",
		JsonResponder(200, provider.createGetConnectionEndpointResponse(params)))
}

// SetupDmrClusterMocks registers the enable and disable DMR endpoints and the operation they
// return. Each request flips the mocked service's DMR shape and re-registers the service
// responders, so a later read observes the new state the way the real API behaves.
//
// A non-empty dmrOperationError makes both requests return that operation as FAILED instead,
// which is how Solace Cloud reports a refused enablement, such as disabling DMR on a service
// that belongs to an event mesh.
func (provider *TestInstance) SetupDmrClusterMocks(params ConfigurableParams, dmrOperationError string) {
	if params.ServiceId == "" {
		params.ServiceId = "6q1p55o6ovr"
	}
	const operationId = "dmr-operation-123"
	clusterUrl := provider.baseUrl + eventBrokerServicesPath + params.ServiceId + "/broker/cluster"

	// Register the operation first so it is in place before any request polls it.
	provider.registerServiceOperation(params.ServiceId, operationId, dmrOperationError)

	httpmock.RegisterResponder("POST", clusterUrl, func(r *http.Request) (*http.Response, error) {
		enabled := params
		enabled.DmrOff = false
		if name := readClusterName(r); name != "" {
			enabled.ClusterName = name
		}
		if dmrOperationError == "" {
			provider.SetupDefaultMocks(enabled)
			provider.registerServiceOperation(params.ServiceId, operationId, dmrOperationError)
		}
		return JsonResponder(202, serviceOperationResponse(operationId, params.ServiceId, "enableDmrCluster"))(r)
	})

	httpmock.RegisterResponder("DELETE", clusterUrl, func(r *http.Request) (*http.Response, error) {
		disabled := params
		disabled.DmrOff = true
		disabled.ClusterName = ""
		if dmrOperationError == "" {
			provider.SetupDefaultMocks(disabled)
			provider.registerServiceOperation(params.ServiceId, operationId, dmrOperationError)
		}
		return JsonResponder(202, serviceOperationResponse(operationId, params.ServiceId, "disableDmrCluster"))(r)
	})
}

// SetupMateLinkMocks makes each request change the mocked mate-link state, unless operationError fails it.
func (provider *TestInstance) SetupMateLinkMocks(params ConfigurableParams, operationError string) {
	if params.ServiceId == "" {
		params.ServiceId = "6q1p55o6ovr"
	}
	const operationId = "mate-link-operation-123"
	mateLinkUrl := provider.baseUrl + eventBrokerServicesPath + params.ServiceId + "/mateLinkEncryption"

	provider.registerServiceOperation(params.ServiceId, operationId, operationError)

	httpmock.RegisterResponder("PATCH", mateLinkUrl, func(r *http.Request) (*http.Response, error) {
		enabled, ok := readMateLinkEnabled(r)
		if !ok {
			return JsonResponder(400, `{"message": "enabled is required", "errorId": "mock"}`)(r)
		}
		if operationError == "" {
			updated := params
			updated.MateLinkOff = !enabled
			provider.SetupDefaultMocks(updated)
			provider.registerServiceOperation(params.ServiceId, operationId, operationError)
		}
		return JsonResponder(202, serviceOperationResponse(operationId, params.ServiceId, "updateMateLinkEncryption"))(r)
	})
}

func readMateLinkEnabled(r *http.Request) (enabled bool, ok bool) {
	if r.Body == nil {
		return false, false
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return false, false
	}
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	if err := json.Unmarshal(raw, &body); err != nil || body.Enabled == nil {
		return false, false
	}
	return *body.Enabled, true
}

// registerServiceOperation registers the operation-status endpoint the provider polls after an
// enable or disable request.
func (provider *TestInstance) registerServiceOperation(serviceId, operationId, operationError string) {
	status, errorBlock := "SUCCEEDED", "null"
	if operationError != "" {
		status = "FAILED"
		errorBlock = `{"message": "` + operationError + `"}`
	}
	httpmock.RegisterResponder("GET",
		provider.baseUrl+eventBrokerServicesPath+serviceId+operationsPath+operationId,
		JsonResponder(200, `{
    "data": {
        "id": "`+operationId+`",
        "type": "operation",
        "operationType": "enableDmrCluster",
        "resourceId": "`+serviceId+`",
        "resourceType": "service",
        "status": "`+status+`",
        "error": `+errorBlock+`
    }
}`))
}

// readClusterName returns the clusterName of an enable DMR request body, or an empty string
// when the body is absent or does not name a cluster.
func readClusterName(r *http.Request) string {
	if r.Body == nil {
		return ""
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil || len(raw) == 0 {
		return ""
	}
	var body struct {
		ClusterName string `json:"clusterName"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return ""
	}
	return body.ClusterName
}

func serviceOperationResponse(operationId, serviceId, operationType string) string {
	return `{
    "data": {
        "id": "` + operationId + `",
        "type": "operation",
        "operationType": "` + operationType + `",
        "createdBy": "67tr8tkuel",
        "createdTime": "2025-02-19T01:33:04Z",
        "resourceId": "` + serviceId + `",
        "resourceType": "service",
        "status": "PENDING",
        "error": null
    }
}`
}

// Responses copy the shapes the real API returned on 2026-11-02.
type LdapManagementAccessMock struct {
	serviceId string
	mu        sync.Mutex
	access    map[string]json.RawMessage // nil when not configured
	patches   []map[string]json.RawMessage
}

func (m *LdapManagementAccessMock) Configured() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.access != nil
}

// Simulates a removal made outside Terraform, for example in the console.
func (m *LdapManagementAccessMock) Remove() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.access = nil
}

func (m *LdapManagementAccessMock) Patches() []map[string]json.RawMessage {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]map[string]json.RawMessage(nil), m.patches...)
}

// The service starts without a configuration.
func (provider *TestInstance) SetupLdapManagementAccessMocks(serviceId string) *LdapManagementAccessMock {
	url := provider.baseUrl + eventBrokerServicesPath + serviceId + "/ldapManagementAccess"
	mock := &LdapManagementAccessMock{serviceId: serviceId}

	provider.registerServiceOperation(serviceId, ldapOperationId, "")
	httpmock.RegisterResponder("GET", url, mock.get)
	httpmock.RegisterResponder("POST", url, mock.create)
	httpmock.RegisterResponder("PATCH", url, mock.update)
	httpmock.RegisterResponder("DELETE", url, mock.delete)
	return mock
}

const ldapOperationId = "ldap-management-access-operation-123"

func (m *LdapManagementAccessMock) notFound(r *http.Request) (*http.Response, error) {
	return JsonResponder(404, `{"message": "Could not find LDAP management access configuration for event broker service `+m.serviceId+`", "errorId": "mock"}`)(r)
}

func (m *LdapManagementAccessMock) accepted(r *http.Request, operationType string) (*http.Response, error) {
	return JsonResponder(202, serviceOperationResponse(ldapOperationId, m.serviceId, operationType))(r)
}

func (m *LdapManagementAccessMock) get(r *http.Request) (*http.Response, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.access == nil {
		return m.notFound(r)
	}
	data, _ := json.Marshal(m.access)
	return JsonResponder(200, `{"data": `+string(data)+`, "meta": {}}`)(r)
}

func (m *LdapManagementAccessMock) create(r *http.Request) (*http.Response, error) {
	body, ok := readJsonObject(r)
	if !ok {
		return JsonResponder(400, `{"message": "invalid body", "errorId": "mock"}`)(r)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.access != nil {
		return JsonResponder(409, `{"message": "LDAP management access is already configured for event broker service `+m.serviceId+`. Use the PATCH API to change it, or the DELETE API to remove it first.", "errorId": "mock", "validationDetails": {"ldapManagementAccess": ["is already configured for this event broker service"]}}`)(r)
	}
	m.access = map[string]json.RawMessage{
		"readOnlyGroupNames":    json.RawMessage(`[]`),
		"readWriteGroupNames":   json.RawMessage(`[]`),
		"meshManagerGroupNames": json.RawMessage(`[]`),
		"id":                    json.RawMessage(`"ldapManagementAccess"`),
		"type":                  json.RawMessage(`"ldapManagementAccess"`),
		"managementProfileName": json.RawMessage(`"management"`),
	}
	for k, v := range body {
		m.access[k] = v
	}
	return m.accepted(r, "createLdapManagementAccess")
}

func (m *LdapManagementAccessMock) update(r *http.Request) (*http.Response, error) {
	body, ok := readJsonObject(r)
	if !ok || len(body) == 0 {
		return JsonResponder(400, `{"message": "The request body must contain at least one field to change.", "errorId": "mock"}`)(r)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.access == nil {
		return m.notFound(r)
	}
	m.patches = append(m.patches, body)
	for k, v := range body {
		m.access[k] = v
	}
	return m.accepted(r, "updateLdapManagementAccess")
}

func (m *LdapManagementAccessMock) delete(r *http.Request) (*http.Response, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.access == nil {
		return m.notFound(r)
	}
	m.access = nil
	return m.accepted(r, "deleteLdapManagementAccess")
}

// Follows the maas-core behaviour: "default" is not found until it is first written, PATCH merges
// into the stored profile, fields never sent are absent, and adminPassword is never returned.
type LdapAuthenticationProfileMock struct {
	serviceId string
	access    *LdapManagementAccessMock
	mu        sync.Mutex
	profiles  map[string]map[string]json.RawMessage
	requests  []LdapAuthenticationProfileRequest

	trackJobs     bool
	jobs          int
	jobInProgress string
}

type LdapAuthenticationProfileRequest struct {
	Method, Name string
	Body         map[string]json.RawMessage
}

func (m *LdapAuthenticationProfileMock) Exists(name string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.profiles[name] != nil
}

func (m *LdapAuthenticationProfileMock) Field(name, field string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return string(m.profiles[name][field])
}

func (m *LdapAuthenticationProfileMock) Seed(name string, fields map[string]json.RawMessage) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profiles[name] = fields
}

func (m *LdapAuthenticationProfileMock) Remove(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.profiles, name)
}

func (m *LdapAuthenticationProfileMock) Requests() []LdapAuthenticationProfileRequest {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]LdapAuthenticationProfileRequest(nil), m.requests...)
}

// access may be nil; when set, deleting "management" fails while it is configured, as on the real API.
func (provider *TestInstance) SetupLdapAuthenticationProfileMocks(serviceId string, access *LdapManagementAccessMock) *LdapAuthenticationProfileMock {
	url := provider.baseUrl + eventBrokerServicesPath + serviceId + "/ldapAuthenticationProfiles"
	byName := `=~^` + regexp.QuoteMeta(url) + `/([^/]+)$`
	mock := &LdapAuthenticationProfileMock{serviceId: serviceId, access: access, profiles: map[string]map[string]json.RawMessage{}}

	provider.registerServiceOperation(serviceId, ldapProfileOperationId, "")
	httpmock.RegisterResponder("POST", url, mock.create)
	httpmock.RegisterResponder("GET", byName, mock.get)
	httpmock.RegisterResponder("PATCH", byName, mock.update)
	httpmock.RegisterResponder("DELETE", byName, mock.delete)
	return mock
}

const ldapProfileOperationId = "ldap-authentication-profile-operation-123"

func (m *LdapAuthenticationProfileMock) notFound(r *http.Request, name string) (*http.Response, error) {
	return JsonResponder(404, `{"message": "Could not find LDAP authentication profile `+name+` for event broker service `+m.serviceId+`.", "errorId": "mock"}`)(r)
}

// TrackJobs makes a write fail with 409 while an earlier operation has not been polled to completion,
// as the real API does. It is opt-in because the failed-operation tests replace the operation responder.
func (m *LdapAuthenticationProfileMock) TrackJobs(provider *TestInstance) {
	m.mu.Lock()
	m.trackJobs = true
	m.mu.Unlock()
	httpmock.RegisterResponder("GET",
		`=~^`+regexp.QuoteMeta(provider.baseUrl+eventBrokerServicesPath+m.serviceId+operationsPath)+`(ldap-profile-job-\d+)$`,
		func(r *http.Request) (*http.Response, error) {
			id := httpmock.MustGetSubmatch(r, 1)
			m.mu.Lock()
			if m.jobInProgress == id {
				m.jobInProgress = ""
			}
			m.mu.Unlock()
			return JsonResponder(200, `{"data": {"id": "`+id+`", "type": "operation", "resourceId": "`+m.serviceId+`", "resourceType": "service", "status": "SUCCEEDED", "error": null}}`)(r)
		})
}

func (m *LdapAuthenticationProfileMock) busy(r *http.Request) (*http.Response, error) {
	return JsonResponder(409, `{"message": "Job `+m.jobInProgress+` is still in progress", "errorId": "mock"}`)(r)
}

func (m *LdapAuthenticationProfileMock) accepted(r *http.Request, operationType string) (*http.Response, error) {
	if !m.trackJobs {
		return JsonResponder(202, serviceOperationResponse(ldapProfileOperationId, m.serviceId, operationType))(r)
	}
	m.jobs++
	m.jobInProgress = fmt.Sprintf("ldap-profile-job-%d", m.jobs)
	return JsonResponder(202, serviceOperationResponse(m.jobInProgress, m.serviceId, operationType))(r)
}

func (m *LdapAuthenticationProfileMock) get(r *http.Request) (*http.Response, error) {
	name := httpmock.MustGetSubmatch(r, 1)
	m.mu.Lock()
	defer m.mu.Unlock()
	profile := m.profiles[name]
	if profile == nil {
		return m.notFound(r, name)
	}
	data := map[string]json.RawMessage{
		"id":   json.RawMessage(strconv.Quote(name)),
		"name": json.RawMessage(strconv.Quote(name)),
		"type": json.RawMessage(`"ldapProfile"`),
	}
	for k, v := range profile {
		if k != "adminPassword" {
			data[k] = v
		}
	}
	body, _ := json.Marshal(data)
	return JsonResponder(200, `{"data": `+string(body)+`, "meta": {}}`)(r)
}

func (m *LdapAuthenticationProfileMock) create(r *http.Request) (*http.Response, error) {
	body, ok := readJsonObject(r)
	if !ok {
		return JsonResponder(400, `{"message": "invalid body", "errorId": "mock"}`)(r)
	}
	var name string
	_ = json.Unmarshal(body["name"], &name)
	if name == "default" {
		return JsonResponder(400, `{"message": "The default LDAP authentication profile already exists on every event broker service. Use the PATCH API to change it.", "errorId": "mock"}`)(r)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.jobInProgress != "" {
		return m.busy(r)
	}
	m.requests = append(m.requests, LdapAuthenticationProfileRequest{"POST", name, body})
	if m.profiles[name] != nil {
		return JsonResponder(409, `{"message": "LDAP authentication profile `+name+` already exists on event broker service `+m.serviceId+`. Use the PATCH API to update it.", "errorId": "mock"}`)(r)
	}
	count := len(m.profiles)
	if m.profiles["default"] == nil {
		count++
	}
	if count >= 9 {
		return JsonResponder(400, `{"message": "Event broker service `+m.serviceId+` already has 9 LDAP authentication profiles, which is the maximum the event broker supports. The count includes the 'default' profile, which every event broker service has. Delete a profile before creating another one.", "errorId": "mock"}`)(r)
	}
	profile := map[string]json.RawMessage{}
	for k, v := range body {
		if k != "name" {
			profile[k] = v
		}
	}
	m.profiles[name] = profile
	return m.accepted(r, "createLdapAuthenticationProfile")
}

func (m *LdapAuthenticationProfileMock) update(r *http.Request) (*http.Response, error) {
	name := httpmock.MustGetSubmatch(r, 1)
	body, ok := readJsonObject(r)
	if !ok || len(body) == 0 {
		return JsonResponder(400, `{"message": "The request body must contain at least one field to change.", "errorId": "mock"}`)(r)
	}
	if string(body["adminPassword"]) == `""` {
		return JsonResponder(400, `{"message": "adminPassword cannot be blank.", "errorId": "mock"}`)(r)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.jobInProgress != "" {
		return m.busy(r)
	}
	m.requests = append(m.requests, LdapAuthenticationProfileRequest{"PATCH", name, body})
	profile := m.profiles[name]
	if profile == nil {
		if name != "default" {
			return m.notFound(r, name)
		}
		profile = map[string]json.RawMessage{}
		m.profiles[name] = profile
	}
	for k, v := range body {
		profile[k] = v
	}
	return m.accepted(r, "updateLdapAuthenticationProfile")
}

func (m *LdapAuthenticationProfileMock) delete(r *http.Request) (*http.Response, error) {
	name := httpmock.MustGetSubmatch(r, 1)
	if name == "default" {
		return JsonResponder(400, `{"message": "The default LDAP authentication profile cannot be deleted.", "errorId": "mock"}`)(r)
	}
	if name == "management" && m.access != nil && m.access.Configured() {
		return JsonResponder(409, `{"message": "The management LDAP authentication profile cannot be deleted while LDAP management access is configured. Delete the LDAP management access configuration first.", "errorId": "mock"}`)(r)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.jobInProgress != "" {
		return m.busy(r)
	}
	m.requests = append(m.requests, LdapAuthenticationProfileRequest{"DELETE", name, nil})
	if m.profiles[name] == nil {
		return m.notFound(r, name)
	}
	delete(m.profiles, name)
	return m.accepted(r, "deleteLdapAuthenticationProfile")
}

func readJsonObject(r *http.Request) (map[string]json.RawMessage, bool) {
	if r.Body == nil {
		return nil, false
	}
	var body map[string]json.RawMessage
	raw, err := io.ReadAll(r.Body)
	if err != nil || json.Unmarshal(raw, &body) != nil {
		return nil, false
	}
	return body, true
}

// Usernames accepted by the mocked resetBrokerPasswords endpoint.
const (
	PasswordUserEditor  = "mc-editor"
	PasswordUserManager = "mc-manager"
	PasswordUserViewer  = "mc-viewer"
)

var originalPasswords = map[string]string{
	PasswordUserEditor:  "1uc3kqk37ll1vd0k089r7p8cb8",
	PasswordUserManager: "g0mcefpt10sn7pq4sfaqo4v6qs",
	PasswordUserViewer:  "5k02537vrlu59fq7sc4epur7ug",
}

// The original password until the user's first reset, then one that changes with each reset.
func MockedPassword(params ConfigurableParams, user string) string {
	generation := params.PasswordGenerations[user]
	if generation == 0 {
		return originalPasswords[user]
	}
	return fmt.Sprintf("%s-rotated-%d", originalPasswords[user], generation)
}

// Renders nothing when NoManagerCredential is set, as on older brokers.
func managerCredentialJson(params ConfigurableParams) string {
	if params.NoManagerCredential {
		return ""
	}
	return `"missionControlManagerLoginCredential": {
                        "username": "mission-control-manager",
                        "password": "` + MockedPassword(params, PasswordUserManager) + `",
                        "token": "YWJj.eyJhY2Nlc3NfdG9rZW4iOiAibWlzc2lvbi1jb250cm9sLW1hbmFnZXI6ZzBtY2VmcHQxMHNuN3BxNHNmYXFvNHY2cXMifQ%3D%3D.eHl6"
                    },`
}

type PasswordResetRecorder struct {
	mu       sync.Mutex
	requests [][]string
}

func (rec *PasswordResetRecorder) Requests() [][]string {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	out := make([][]string, len(rec.requests))
	copy(out, rec.requests)
	return out
}

func (rec *PasswordResetRecorder) record(users []string) {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.requests = append(rec.requests, users)
}

func copyGenerations(generations map[string]int) map[string]int {
	out := make(map[string]int, len(generations))
	maps.Copy(out, generations)
	return out
}

func readResetUsers(r *http.Request) ([]string, bool) {
	var body struct {
		Users []struct {
			Username string `json:"username"`
		} `json:"users"`
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil || json.Unmarshal(raw, &body) != nil {
		return nil, false
	}
	users := make([]string, 0, len(body.Users))
	for _, u := range body.Users {
		users = append(users, u.Username)
	}
	return users, true
}

// A reset re-registers the GET mocks so later reads, not the 202 body, return the new passwords,
// as with the real API. A non-zero failStatus fails every reset; an absent user gets a 400.
func (provider *TestInstance) SetupPasswordResetMocks(params ConfigurableParams, failStatus int, failBody string) *PasswordResetRecorder {
	if params.ServiceId == "" {
		params.ServiceId = "6q1p55o6ovr"
	}
	const operationId = "reset-operation-123"
	recorder := &PasswordResetRecorder{}
	var mu sync.Mutex
	current := params
	current.PasswordGenerations = copyGenerations(params.PasswordGenerations)

	httpmock.RegisterResponder("GET",
		provider.baseUrl+eventBrokerServicesPath+params.ServiceId+operationsPath+operationId,
		JsonResponder(200, `{
    "data": {
        "id": "`+operationId+`",
        "type": "operation",
        "operationType": "resetBrokerPasswords",
        "resourceId": "`+params.ServiceId+`",
        "resourceType": "service",
        "status": "SUCCEEDED",
        "error": null
    }
}`))

	httpmock.RegisterResponder("POST",
		provider.baseUrl+eventBrokerServicesPath+params.ServiceId+"/resetBrokerPasswords",
		func(r *http.Request) (*http.Response, error) {
			users, ok := readResetUsers(r)
			if !ok {
				return JsonResponder(400, `{"message":"request body is not valid JSON","errorId":"mock"}`)(r)
			}
			recorder.record(users)

			if failStatus != 0 {
				return JsonResponder(failStatus, failBody)(r)
			}
			if params.NoManagerCredential && slices.Contains(users, PasswordUserManager) {
				return JsonResponder(400, `{"message":"the 'mc-manager' user does not exist on this event broker service","errorId":"mock"}`)(r)
			}

			mu.Lock()
			for _, user := range users {
				current.PasswordGenerations[user]++
			}
			updated := current
			updated.PasswordGenerations = copyGenerations(current.PasswordGenerations)
			mu.Unlock()

			provider.SetupDefaultMocks(updated)
			return JsonResponder(202, serviceOperationResponse(operationId, params.ServiceId, "resetBrokerPasswords"))(r)
		})
	return recorder
}

// CreateServiceOperationResponse is the 202 body returned by the mocked create service
// call. Tests that register their own POST responder (for example to inspect the request
// body) reuse it so the rest of the mocked flow is unchanged.
func CreateServiceOperationResponse(params ConfigurableParams) string {
	if params.ServiceId == "" {
		params.ServiceId = "6q1p55o6ovr"
	}
	return `{
    "data": {
        "id": "44x9yacy20i",
        "type": "operation",
        "operationType": "createService",
        "createdBy": "67tr8tkuel",
        "createdTime": "2025-02-19T01:33:04Z",
        "completedTime": "2025-02-19T01:33:04Z",
        "resourceId": "` + params.ServiceId + `",
        "resourceType": "service",
        "status": "PENDING",
        "error": null
    }
}`
}

// clusterJson renders the broker "cluster" object of the mocked GET service response,
// or nothing for a service created without DMR.
func clusterJson(params ConfigurableParams) string {
	if params.DmrOff {
		return ""
	}
	clusterName := params.ClusterName
	if clusterName == "" {
		clusterName = "cluster-eks-eu-central-1a-3-62xaikge1vm"
	}
	return `"cluster": {
                "name": "` + clusterName + `",
                "password": "3hg48osubca8t5blpqjcge0ju",
                "remoteAddress": "mr-connection-80dx8er674q.messaging.solace.cloud",
                "primaryRouterName": "` + determineRouterName(params.CustomRouterName) + `",
                "supportedAuthenticationMode": [
                    "Basic"
                ]
            },
            `
}

func CreateGetServiceResponse(params ConfigurableParams) string {
	return `
{
    "data": {
        "id": "` + params.ServiceId + `",
        "type": "service",
        "name": "` + params.ServiceName + `",
        "eventBrokerServiceVersion": "10.25.0.276-48",
        "createdTime": "2025-02-19T01:18:36Z",
        "ownedBy": ` + strconv.Quote(params.OwnerId) + `,
        "infrastructureId": "62xaikge1vm",
        "datacenterId": "` + TestDatacenterId() + `",
        "serviceClassId": "` + params.ServiceClass + `",
        "adminState": "START",
        "creationState": "COMPLETED",
        "locked": ` + strconv.FormatBool(params.Locked) + `,
        "allowedActions": [
            "update",
            "delete",
            "assign",
            "get",
            "configure",
            "broker_update"
        ],
        "messageSpoolDetails": {
            "expandedGbBilled": 0,
            "defaultGbSize": ` + strconv.Itoa(params.MaxSpoolUsage) + `,
            "totalGbSize": ` + strconv.Itoa(params.MaxSpoolUsage) + `
        },
        "environmentId": "5vfimhe1w8v",
        "msgVpnName": "msgvpn-6q1p55o6ovr",
        "defaultManagementHostname": "mr-connection-80dx8er674q.messaging.solace.cloud",
        "serviceConnectionEndpoints": [
            {
                "id": "80dx8er674q",
                "type": "serviceConnectionEndpoint",
                "name": "Default Public",
                "description": "",
                "accessType": "PUBLIC",
                "k8sServiceType": "LOADBALANCER",
                "k8sServiceId": "kilo-sa-production-80dx8er674q-solace",
                "hostNames": [
                    "mr-connection-80dx8er674q.messaging.solace.cloud"
                ],
                "ports": [
                    {
                        "protocol": "serviceWebPlainTextListenPort",
                        "port": 0
                    },
                    {
                        "protocol": "serviceManagementTlsListenPort",
                        "port": 943
                    },
                    {
                        "protocol": "serviceRestIncomingTlsListenPort",
                        "port": 9443
                    },
                    {
                        "protocol": "serviceAmqpPlainTextListenPort",
                        "port": 0
                    },
                    {
                        "protocol": "serviceMqttWebSocketListenPort",
                        "port": 0
                    },
                    {
                        "protocol": "serviceRestIncomingPlainTextListenPort",
                        "port": 0
                    },
                    {
                        "protocol": "serviceWebTlsListenPort",
                        "port": 443
                    },
                    {
                        "protocol": "serviceSmfCompressedListenPort",
                        "port": 0
                    },
                    {
                        "protocol": "serviceMqttPlainTextListenPort",
                        "port": 0
                    },
                    {
                        "protocol": "serviceSmfPlainTextListenPort",
                        "port": 0
                    },
                    {
                        "protocol": "serviceAmqpTlsListenPort",
                        "port": 5671
                    },
                    {
                        "protocol": "serviceMqttTlsListenPort",
                        "port": 8883
                    },
                    {
                        "protocol": "serviceSmfTlsListenPort",
                        "port": 55443
                    },
                    {
                        "protocol": "serviceMqttTlsWebSocketListenPort",
                        "port": 8443
                    },
                    {
                        "protocol": "managementSshTlsListenPort",
                        "port": ` + strconv.Itoa(params.SshTlsPort) + `
                    }
                ]
            }
        ],
        "broker": {
            "version": "10.10.1.112",
            "versionFamily": "10.10",
            "maxSpoolUsage": ` + strconv.Itoa(params.MaxSpoolUsage) + `,
            "diskSize": 260,
            "redundancyGroupSslEnabled": ` + strconv.FormatBool(!params.MateLinkOff) + `,
            "configSyncSslEnabled": true,
            "monitoringMode": "BASIC",
            "tlsStandardDomainCertificateAuthoritiesEnabled": true,
            ` + clusterJson(params) + `"managementReadOnlyLoginCredential": {
                "username": "msgvpn-6q1p55o6ovr-view",
                "password": "` + MockedPassword(params, PasswordUserViewer) + `",
                "token": "YWJj.eyJhY2Nlc3NfdG9rZW4iOiAibXNndnBuLTZxMXA1NW82b3ZyLXZpZXc6NWswMjUzN3ZybHU1OWZxN3NjNGVwdXI3dWcifQ%3D%3D.eHl6"
            },
            "msgVpns": [
                {
                    "msgVpnName": "msgvpn-6q1p55o6ovr",
                    "authenticationBasicEnabled": true,
                    "authenticationBasicType": "INTERNAL",
                    "authenticationClientCertEnabled": false,
                    "authenticationClientCertValidateDateEnabled": false,
                    "clientProfiles": [
                        {
                            "name": "default"
                        }
                    ],
                    "enabled": true,
                    "dmrEnabled": ` + strconv.FormatBool(!params.DmrOff) + `,
                    "eventLargeMsgThreshold": 11,
                    "managementAdminLoginCredential": {
                        "username": "msgvpn-6q1p55o6ovr-admin",
                        "password": "` + MockedPassword(params, PasswordUserEditor) + `",
                        "token": "YWJj.eyJhY2Nlc3NfdG9rZW4iOiAibXNndnBuLTZxMXA1NW82b3ZyLWFkbWluOjF1YzNrcWszN2xsMXZkMGswODlyN3A4Y2I4In0%3D.eHl6"
                    },
                    ` + managerCredentialJson(params) + `
                    "serviceLoginCredential": {
                        "username": "solace-cloud-client",
                        "password": "sq23tgo3tsiq15ui7eu3u0epvc"
                    },
                    "maxConnectionCount": 1000,
                    "maxEgressFlowCount": 1000,
                    "maxEndpointCount": 1000,
                    "maxIngressFlowCount": 1000,
                    "maxMsgSpoolUsage": ` + strconv.Itoa(params.MaxSpoolUsage*1000) + `,
                    "maxSubscriptionCount": 100000,
                    "maxTransactedSessionCount": 1000,
                    "maxTransactionCount": 5000,
                    "sempOverMessageBus": {
                        "sempOverMsgBusEnabled": false,
                        "sempAccessToShowCmdsEnabled": false,
                        "sempAccessToAdminCmdsEnabled": false,
                        "sempAccessToClientAdminCmdsEnabled": false,
                        "sempAccessToCacheCmdsEnabled": false
                    },
                    "subDomainName": "mr-connection-80dx8er674q.messaging.solace.cloud",
                    "truststoreUri": "https://cacerts.digicert.com/DigiCertGlobalRootCA.crt.pem"
                }
            ]
        }
    }
}`

}

func determineRouterName(s string) string {
	if s == "" {
		return "6q1p55o6ovrprimary"
	} else {
		return s + "primarycn"

	}
}

func CreateGetConnectionEndpointsResponse(params ConfigurableParams) string {
	return `
{
    "data": [
        {
            "id": "80dx8er674q",
            "type": "serviceConnectionEndpoint",
            "name": "Default Public",
            "description": "",
            "accessType": "PUBLIC",
            "k8sServiceType": "LOADBALANCER",
            "k8sServiceId": "kilo-sa-production-80dx8er674q-solace",
            "hostNames": [
                "mr-connection-80dx8er674q.messaging.solace.cloud"
            ],
            "ports": [
                {
                    "protocol": "serviceWebPlainTextListenPort",
                    "port": 0
                },
                {
                    "protocol": "serviceManagementTlsListenPort",
                    "port": 943
                },
                {
                    "protocol": "serviceRestIncomingTlsListenPort",
                    "port": 9443
                },
                {
                    "protocol": "serviceAmqpPlainTextListenPort",
                    "port": 0
                },
                {
                    "protocol": "serviceMqttWebSocketListenPort",
                    "port": 0
                },
                {
                    "protocol": "serviceRestIncomingPlainTextListenPort",
                    "port": 0
                },
                {
                    "protocol": "serviceWebTlsListenPort",
                    "port": 443
                },
                {
                    "protocol": "serviceSmfCompressedListenPort",
                    "port": 0
                },
                {
                    "protocol": "serviceMqttPlainTextListenPort",
                    "port": 0
                },
                {
                    "protocol": "serviceSmfPlainTextListenPort",
                    "port": 0
                },
                {
                    "protocol": "serviceAmqpTlsListenPort",
                    "port": 5671
                },
                {
                    "protocol": "serviceMqttTlsListenPort",
                    "port": 8883
                },
                {
                    "protocol": "serviceSmfTlsListenPort",
                    "port": 55443
                },
                {
                    "protocol": "serviceMqttTlsWebSocketListenPort",
                    "port": 8443
                },
                {
                    "protocol": "managementSshTlsListenPort",
                    "port": ` + strconv.Itoa(params.SshTlsPort) + `
                }
            ]
        }
    ],
    "meta": {
        "pagination": {
            "count": 1
        }
    }
}`
}

func (provider *TestInstance) GetBaseHcl() string {
	if provider.mockedApi {
		return `
provider "solacecloud" {
  base_url             = "` + provider.baseUrl + `"
  api_polling_interval = 10
  api_token            = "mocked_api_token"
}
`
	}
	return `
provider "solacecloud" {
  base_url             = "` + provider.baseUrl + `"
  api_polling_interval = 10
}
`
}

func (provider *TestInstance) createGetConnectionEndpointResponse(params ConfigurableParams) string {

	return `{
	"data": {
		"id": "80dx8er674q",
			"type": "serviceConnectionEndpoint",
			"name": "Default Public",
			"description": "",
			"accessType": "PUBLIC",
			"k8sServiceType": "LOADBALANCER",
			"k8sServiceId": "kilo-sa-production-80dx8er674q-solace",
			"ports": [
	{"protocol": "serviceWebPlainTextListenPort", "port": 0},
	{"protocol": "serviceManagementTlsListenPort", "port": 943},
	{"protocol": "serviceRestIncomingTlsListenPort", "port": 9443},
	{"protocol": "serviceAmqpPlainTextListenPort", "port": 0},
	{"protocol": "serviceMqttWebSocketListenPort", "port": 0},
	{"protocol": "serviceRestIncomingPlainTextListenPort", "port": 0},
	{"protocol": "serviceWebTlsListenPort", "port": 443},
	{"protocol": "serviceSmfCompressedListenPort", "port": 0},
	{"protocol": "serviceMqttPlainTextListenPort", "port": 0},
	{"protocol": "serviceSmfPlainTextListenPort", "port": 0},
	{"protocol": "serviceAmqpTlsListenPort", "port": 5671},
	{"protocol": "serviceMqttTlsListenPort", "port": 8883},
	{"protocol": "serviceSmfTlsListenPort", "port": 55443},
	{"protocol": "serviceMqttTlsWebSocketListenPort", "port": 8443},
	{"protocol": "managementSshTlsListenPort", "port": ` + strconv.Itoa(params.SshTlsPort) + `}
]
	}
}`
}

// SetupDnsNameMocks sets up DNS name-specific HTTP mocks
func (provider *TestInstance) SetupDnsNameMocks(params ConfigurableParams) {
	if params.ServiceId == "" {
		params.ServiceId = "6q1p55o6ovr"
	}
	if params.ConnectionEndpointId == "" {
		params.ConnectionEndpointId = "80dx8er674q"
	}
	if params.DnsName == "" {
		params.DnsName = "test-example.com"
	}

	// Mock GET DNS names for the connection endpoint (returns the DNS name)
	httpmock.RegisterResponder("GET", provider.baseUrl+eventBrokerServicesPath+params.ServiceId+connectionEndpointsPath+params.ConnectionEndpointId+dnsNamesPath,
		JsonResponder(200, `{
    "data": [
        {
            "id": "dns-id-123",
            "dnsName": "`+params.DnsName+`",
            "domainType": "CUSTOM"
        }
    ]
}`))

	// Mock CREATE DNS name
	httpmock.RegisterResponder("POST", provider.baseUrl+eventBrokerServicesPath+params.ServiceId+connectionEndpointsPath+params.ConnectionEndpointId+dnsNamesPath,
		JsonResponder(202, `{
    "data": {
        "id": "create-operation-123",
        "type": "operation",
        "operationType": "createDnsName",
        "createdBy": "67tr8tkuel",
        "createdTime": "2025-02-19T01:33:04Z",
        "resourceId": "dns-id-123",
        "resourceType": "dnsName",
        "status": "INPROGRESS"
    }
}`))

	// Mock GET operation status for the create operation (polling endpoint)
	httpmock.RegisterResponder("GET", provider.baseUrl+eventBrokerServicesPath+params.ServiceId+"/operations/create-operation-123",
		JsonResponder(200, `{
    "data": {
        "id": "create-operation-123",
        "type": "operation",
        "operationType": "createDnsName",
        "createdBy": "67tr8tkuel",
        "createdTime": "2025-02-19T01:33:04Z",
        "completedTime": "2025-02-19T01:33:04Z",
        "resourceId": "dns-id-123",
        "resourceType": "dnsName",
        "status": "SUCCEEDED",
        "error": null
    }
}`))

	// Mock DELETE DNS name
	httpmock.RegisterResponder("DELETE", provider.baseUrl+eventBrokerServicesPath+params.ServiceId+connectionEndpointsPath+params.ConnectionEndpointId+"/dnsNames/"+params.DnsName,
		JsonResponder(202, `{
    "data": {
        "id": "delete-operation-123",
        "type": "operation",
        "operationType": "deleteDnsName",
        "createdBy": "67tr8tkuel",
        "createdTime": "2025-02-19T01:33:04Z",
        "resourceId": "dns-id-123",
        "resourceType": "dnsName",
        "status": "INPROGRESS"
    }
}`))

	// Mock GET operation status for the delete operation (polling endpoint)
	httpmock.RegisterResponder("GET", provider.baseUrl+eventBrokerServicesPath+params.ServiceId+"/operations/delete-operation-123",
		JsonResponder(200, `{
    "data": {
        "id": "delete-operation-123",
        "type": "operation",
        "operationType": "deleteDnsName",
        "createdBy": "67tr8tkuel",
        "createdTime": "2025-02-19T01:33:04Z",
        "completedTime": "2025-02-19T01:33:04Z",
        "resourceId": "dns-id-123",
        "resourceType": "dnsName",
        "status": "SUCCEEDED",
        "error": null
    }
}`))
}

// SetupDnsNameMoveMocks sets up DNS name move-specific HTTP mocks
func (provider *TestInstance) SetupDnsNameMoveMocks(params ConfigurableParams) {
	if params.ServiceId == "" {
		params.ServiceId = "6q1p55o6ovr"
	}
	if params.ConnectionEndpointId == "" {
		params.ConnectionEndpointId = "80dx8er674q"
	}
	if params.TargetServiceId == "" {
		params.TargetServiceId = "target-service-id"
	}
	if params.TargetConnectionEndpointId == "" {
		params.TargetConnectionEndpointId = "target-endpoint-id"
	}
	if params.DnsName == "" {
		params.DnsName = "move-test-example.com"
	}

	// Mock service details for source service (for organization validation)
	httpmock.RegisterResponder("GET", provider.baseUrl+eventBrokerServicesPath+params.ServiceId,
		JsonResponder(200, CreateGetServiceResponse(params)))

	// Mock service details for target service
	targetParams := params
	targetParams.ServiceId = params.TargetServiceId
	httpmock.RegisterResponder("GET", provider.baseUrl+eventBrokerServicesPath+params.TargetServiceId,
		JsonResponder(200, CreateGetServiceResponse(targetParams)))

	// Mock PATCH operations for service updates (needed when services are created with specific IDs)
	httpmock.RegisterResponder("PATCH", provider.baseUrl+eventBrokerServicesPath+params.ServiceId,
		JsonResponder(202, `{
    "data": {
        "id": "update-operation-123",
        "type": "operation",
        "operationType": "updateService",
        "status": "COMPLETED"
    }
}`))

	httpmock.RegisterResponder("PATCH", provider.baseUrl+eventBrokerServicesPath+params.TargetServiceId,
		JsonResponder(202, `{
    "data": {
        "id": "update-operation-124",
        "type": "operation",
        "operationType": "updateService",
        "status": "COMPLETED"
    }
}`))

	// Mock GET DNS names for target endpoint (returns empty initially for capacity check)
	httpmock.RegisterResponder("GET", provider.baseUrl+eventBrokerServicesPath+params.TargetServiceId+connectionEndpointsPath+params.TargetConnectionEndpointId+dnsNamesPath,
		JsonResponder(200, `{
    "data": []
}`))

	// Mock POST DNS name move operation (correct endpoint)
	httpmock.RegisterResponder("POST", provider.baseUrl+eventBrokerServicesPath+params.ServiceId+connectionEndpointsPath+params.ConnectionEndpointId+"/dnsNames/"+params.DnsName+"/move",
		JsonResponder(202, `{
    "data": {
        "id": "move-operation-123",
        "type": "operation",
        "operationType": "moveDnsName",
        "createdBy": "67tr8tkuel",
        "createdTime": "2025-02-19T01:33:04Z",
        "completedTime": "2025-02-19T01:33:04Z",
        "resourceId": "dns-id-123",
        "resourceType": "dnsName",
        "status": "COMPLETED",
        "error": null
    }
}`))

	// Mock GET operation status for the move operation (polling endpoint)
	httpmock.RegisterResponder("GET", provider.baseUrl+eventBrokerServicesPath+params.TargetServiceId+"/operations/move-operation-123",
		JsonResponder(200, `{
    "data": {
        "id": "move-operation-123",
        "type": "operation",
        "operationType": "moveDnsName",
        "createdBy": "67tr8tkuel",
        "createdTime": "2025-02-19T01:33:04Z",
        "completedTime": "2025-02-19T01:33:04Z",
        "resourceId": "dns-id-123",
        "resourceType": "dnsName",
        "status": "SUCCEEDED",
        "error": null
    }
}`))

	// Mock GET DNS names on source (returns the DNS name initially)
	httpmock.RegisterResponder("GET", provider.baseUrl+eventBrokerServicesPath+params.ServiceId+connectionEndpointsPath+params.ConnectionEndpointId+dnsNamesPath,
		JsonResponder(200, `{
    "data": [
        {
            "id": "dns-id-123",
            "dnsName": "`+params.DnsName+`",
            "domainType": "CUSTOM"
        }
    ]
}`))
}

// SetupDnsNameErrorMocks sets up DNS name error scenario mocks
func (provider *TestInstance) SetupDnsNameErrorMocks(params ConfigurableParams) {
	if params.ServiceId == "" {
		params.ServiceId = "6q1p55o6ovr"
	}
	if params.ConnectionEndpointId == "" {
		params.ConnectionEndpointId = "80dx8er674q"
	}

	// Mock GET DNS names returning max capacity (5 DNS names)
	httpmock.RegisterResponder("GET", provider.baseUrl+eventBrokerServicesPath+params.ServiceId+connectionEndpointsPath+params.ConnectionEndpointId+dnsNamesPath,
		JsonResponder(200, `{
    "data": [
        {"id": "1", "dnsName": "dns1.example.com", "domainType": "CUSTOM"},
        {"id": "2", "dnsName": "dns2.example.com", "domainType": "CUSTOM"},
        {"id": "3", "dnsName": "dns3.example.com", "domainType": "CUSTOM"},
        {"id": "4", "dnsName": "dns4.example.com", "domainType": "CUSTOM"},
        {"id": "5", "dnsName": "dns5.example.com", "domainType": "CUSTOM"}
    ]
}`))

	// Mock CREATE returning 400 for capacity exceeded
	httpmock.RegisterResponder("POST", provider.baseUrl+eventBrokerServicesPath+params.ServiceId+connectionEndpointsPath+params.ConnectionEndpointId+dnsNamesPath,
		JsonResponder(400, `{
    "error": {
        "code": "CAPACITY_EXCEEDED",
        "message": "Maximum number of DNS names (5) reached for this connection endpoint"
    }
}`))
}
