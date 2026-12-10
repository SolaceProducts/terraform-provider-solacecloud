package ldapauthenticationprofile_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"terraform-provider-solacecloud/internal"
	"terraform-provider-solacecloud/internal/provider"
	"terraform-provider-solacecloud/internal/provider/apiclient"
	"terraform-provider-solacecloud/internal/provider/ldapauthenticationprofile"
	"terraform-provider-solacecloud/missioncontrol"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/jarcoal/httpmock"
	"github.com/labstack/gommon/random"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"solacecloud": providerserver.NewProtocol6WithError(provider.New("test")()),
}

const resourceName = "solacecloud_ldap_authentication_profile.test"

func profileHcl(instance *internal.TestInstance, serviceId, name, extra string) string {
	return profileHclFor(instance, fmt.Sprintf("%q", serviceId), name, extra)
}

func profileHclFor(instance *internal.TestInstance, serviceIdExpr, name, extra string) string {
	return instance.GetBaseHcl() + fmt.Sprintf(`
resource "solacecloud_ldap_authentication_profile" "test" {
  service_id      = %s
  name            = %q
  enabled         = true
  ldap_server_one = "ldap://ldap1.example.org:389"
  search_base_dn  = "dc=example,dc=org"
%s
}
`, serviceIdExpr, name, extra)
}

const accServiceResource = "solacecloud_service.test"

type accService struct {
	id  string
	hcl string
}

func newAccService(t *testing.T, instance *internal.TestInstance, mockedId string) *accService {
	if instance.IsMocked() {
		return &accService{id: mockedId}
	}
	if id := os.Getenv("SOLACE_TEST_LDAP_SERVICE_ID"); id != "" {
		return &accService{id: id}
	}
	if os.Getenv("SOLACE_TEST_LDAP_TRANSITIONS") != "true" {
		t.Skip("set SOLACE_TEST_LDAP_TRANSITIONS=true to create a service, or SOLACE_TEST_LDAP_SERVICE_ID to use one, to run against a real API")
	}
	serviceClass := "ENTERPRISE_1K_STANDALONE"
	if override := os.Getenv("SOLACE_TEST_SERVICE_CLASS_ID"); override != "" {
		serviceClass = override
	}
	version := ""
	if v := os.Getenv("SOLACE_TEST_EVENT_BROKER_VERSION"); v != "" {
		version = fmt.Sprintf("  event_broker_version = %q\n", v)
	}
	return &accService{hcl: fmt.Sprintf(`
resource "solacecloud_service" "test" {
  name             = %q
  datacenter_id    = %q
  service_class_id = %q
%s}
`, "E2E_LdapProfile_"+random.String(8), internal.TestDatacenterId(), serviceClass, version)}
}

func (s *accService) provisioned() bool { return s.hcl != "" }

func (s *accService) idExpr() string {
	if s.provisioned() {
		return accServiceResource + ".id"
	}
	return fmt.Sprintf("%q", s.id)
}

func (s *accService) config(instance *internal.TestInstance, name, extra string) string {
	return profileHclFor(instance, s.idExpr(), name, extra) + s.hcl
}

func (s *accService) withoutProfile(instance *internal.TestInstance) string {
	return instance.GetBaseHcl() + s.hcl
}

// setup creates the service on its own first, so its ID is known before any PreConfig or check reads it.
func (s *accService) setup(instance *internal.TestInstance, steps ...resource.TestStep) []resource.TestStep {
	if !s.provisioned() {
		return steps
	}
	capture := resource.TestStep{
		Config: s.withoutProfile(instance),
		Check: func(state *terraform.State) error {
			rs, ok := state.RootModule().Resources[accServiceResource]
			if !ok || rs.Primary.ID == "" {
				return fmt.Errorf("%s has no ID in state", accServiceResource)
			}
			s.id = rs.Primary.ID
			return nil
		},
	}
	return append([]resource.TestStep{capture}, steps...)
}

func (s *accService) profileIdIs(name string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		return resource.TestCheckResourceAttr(resourceName, "id", s.id+"/"+name)(state)
	}
}

func (s *accService) run(t *testing.T, instance *internal.TestInstance, tc resource.TestCase) {
	if s.provisioned() {
		tc.CheckDestroy = func(*terraform.State) error {
			apiResp, err := instance.GetClient().GetServiceWithResponse(context.Background(), s.id, nil)
			if err != nil {
				return err
			}
			if apiResp.StatusCode() != 404 {
				return fmt.Errorf("service %s still exists after destroy: GET returned %d", s.id, apiResp.StatusCode())
			}
			return nil
		}
	}
	resource.ParallelTest(t, tc)
}

func mockedInstance(t *testing.T) *internal.TestInstance {
	instance := internal.NewTestInstance()
	instance.Init(internal.ConfigurableParams{})
	if !instance.IsMocked() {
		t.Skip("runs against mocks only")
	}
	return instance
}

func lastRequest(mock *internal.LdapAuthenticationProfileMock, method, name string) (map[string]json.RawMessage, error) {
	requests := mock.Requests()
	for i := len(requests) - 1; i >= 0; i-- {
		if requests[i].Method == method && requests[i].Name == name {
			return requests[i].Body, nil
		}
	}
	return nil, fmt.Errorf("no %s request for profile %q was sent, requests: %v", method, name, requests)
}

func checkSent(mock *internal.LdapAuthenticationProfileMock, method, name string, want map[string]string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		body, err := lastRequest(mock, method, name)
		if err != nil {
			return err
		}
		for field, value := range want {
			got, present := body[field]
			if value == "" && present {
				return fmt.Errorf("%s %s sent %s = %s, expected it to be omitted", method, name, field, got)
			}
			if value != "" && string(got) != value {
				return fmt.Errorf("%s %s sent %s = %q, expected %s", method, name, field, got, value)
			}
		}
		return nil
	}
}

func TestLdapAuthenticationProfileLifecycle(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-lifecycle-service"
	mock := instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)

	created := `  ldap_server_two = "ldaps://ldap2.example.org:636"
  admin_dn        = "cn=admin,dc=example,dc=org"
  admin_password  = "first-secret"`
	updated := `  ldap_server_two   = "ldaps://ldap2.example.org:636"
  ldap_server_three = "ldaps://ldap3.example.org:636"
  admin_dn          = "cn=admin,dc=example,dc=org"
  admin_password    = "second-secret"
  search_timeout    = 10`

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: profileHcl(instance, serviceId, "tf_lifecycle", created),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "id", serviceId+"/tf_lifecycle"),
					resource.TestCheckResourceAttr(resourceName, "admin_password", "first-secret"),
					resource.TestCheckResourceAttr(resourceName, "start_tls", "false"),
					resource.TestCheckResourceAttr(resourceName, "search_timeout", "5"),
					resource.TestCheckResourceAttr(resourceName, "search_follow_continuation_references", "true"),
					resource.TestCheckNoResourceAttr(resourceName, "search_filter"),
					checkSent(mock, "POST", "tf_lifecycle", map[string]string{
						"name":                                  `"tf_lifecycle"`,
						"adminPassword":                         `"first-secret"`,
						"startTls":                              "false",
						"allowUnauthenticatedAuthentication":    "false",
						"groupMembershipSecondarySearchEnabled": "false",
						"searchFollowContinuationReferences":    "true",
						"groupMembershipSecondarySearchFollowContinuationReferences": "true",
						"searchTimeout":                         "5",
						"groupMembershipSecondarySearchTimeout": "5",
						"searchFilter":                          "",
						"ldapServerThree":                       "",
					}),
				),
			},
			// The password is never returned, so a refresh must keep it rather than plan a change.
			{Config: profileHcl(instance, serviceId, "tf_lifecycle", created), PlanOnly: true},
			{
				Config: profileHcl(instance, serviceId, "tf_lifecycle", updated),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "ldap_server_three", "ldaps://ldap3.example.org:636"),
					resource.TestCheckResourceAttr(resourceName, "search_timeout", "10"),
					resource.TestCheckResourceAttr(resourceName, "admin_password", "second-secret"),
					checkSent(mock, "PATCH", "tf_lifecycle", map[string]string{
						"name":            "",
						"ldapServerOne":   `"ldap://ldap1.example.org:389"`,
						"adminPassword":   `"second-secret"`,
						"searchTimeout":   "10",
						"startTls":        "false",
						"searchBaseDn":    `"dc=example,dc=org"`,
						"enabled":         "true",
						"ldapServerTwo":   `"ldaps://ldap2.example.org:636"`,
						"searchFilter":    "",
						"adminDn":         `"cn=admin,dc=example,dc=org"`,
						"ldapServerThree": `"ldaps://ldap3.example.org:636"`,
					}),
				),
			},
			{Config: profileHcl(instance, serviceId, "tf_lifecycle", updated), PlanOnly: true},
			{
				PreConfig:          func() { mock.Remove("tf_lifecycle") },
				Config:             profileHcl(instance, serviceId, "tf_lifecycle", updated),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: profileHcl(instance, serviceId, "tf_lifecycle", updated),
				Check:  resource.TestCheckResourceAttr(resourceName, "ldap_server_three", "ldaps://ldap3.example.org:636"),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateId:           serviceId + "/tf_lifecycle",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"admin_password"},
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if mock.Exists("tf_lifecycle") {
				return fmt.Errorf("profile tf_lifecycle still exists after destroy")
			}
			return nil
		},
	})
}

func TestLdapAuthenticationProfileDefaultIsAdoptedAndDisabled(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-default-service"
	mock := instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: profileHcl(instance, serviceId, "default", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "id", serviceId+"/default"),
					checkSent(mock, "PATCH", "default", map[string]string{"enabled": "true", "name": ""}),
					func(*terraform.State) error {
						if _, err := lastRequest(mock, "POST", "default"); err == nil {
							return fmt.Errorf("the default profile was created with POST, expected a PATCH")
						}
						return nil
					},
				),
			},
			{Config: profileHcl(instance, serviceId, "default", ""), PlanOnly: true},
		},
		CheckDestroy: func(*terraform.State) error {
			if !mock.Exists("default") || mock.Field("default", "enabled") != "false" {
				return fmt.Errorf("expected the default profile to be kept and disabled, enabled = %s", mock.Field("default", "enabled"))
			}
			return nil
		},
	})
}

func seedConsoleDefault(mock *internal.LdapAuthenticationProfileMock) {
	mock.Seed("default", map[string]json.RawMessage{
		"enabled":       json.RawMessage(`false`),
		"ldapServerOne": json.RawMessage(`"ldap://console.example.org"`),
		"searchBaseDn":  json.RawMessage(`"dc=console,dc=org"`),
		"adminDn":       json.RawMessage(`"cn=console,dc=example,dc=org"`),
	})
}

func TestLdapAuthenticationProfileDefaultAdoptionConflict(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-adopt-service"
	mock := instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
	seedConsoleDefault(mock)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      profileHcl(instance, serviceId, "default", ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`already\s+has\s+admin_dn\s+set`),
			},
			{
				Config: profileHcl(instance, serviceId, "default", `  admin_dn = "cn=terraform,dc=example,dc=org"`),
				Check:  resource.TestCheckResourceAttr(resourceName, "admin_dn", "cn=terraform,dc=example,dc=org"),
			},
		},
	})
	requests := mock.Requests()
	if len(requests) != 2 || string(requests[0].Body["adminDn"]) != `"cn=terraform,dc=example,dc=org"` || string(requests[1].Body["enabled"]) != "false" {
		t.Errorf("expected only the adopting PATCH and the destroy's disabling PATCH, got %v", requests)
	}
}

func TestLdapAuthenticationProfileDefaultAdoptionConflictWithUnknownServiceId(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-adopt-unknown-service"
	mock := instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
	seedConsoleDefault(mock)

	// terraform_data.id is unknown at plan time, so service_id is too.
	config := instance.GetBaseHcl() + fmt.Sprintf(`
resource "terraform_data" "service" {
  input = %q
}

resource "solacecloud_ldap_authentication_profile" "test" {
  service_id      = "${terraform_data.service.output}${substr(terraform_data.service.id, 0, 0)}"
  name            = "default"
  enabled         = true
  ldap_server_one = "ldap://ldap1.example.org:389"
  search_base_dn  = "dc=example,dc=org"
}
`, serviceId)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config, ExpectError: regexp.MustCompile(`already\s+has\s+admin_dn\s+set`)},
		},
	})
	if requests := mock.Requests(); len(requests) != 0 {
		t.Errorf("expected the default profile not to be written, got %v", requests)
	}
}

var unclearableAttributes = map[string]string{
	"ldap_server_two":   `"ldaps://ldap2.example.org:636"`,
	"ldap_server_three": `"ldaps://ldap3.example.org:636"`,
	"admin_dn":          `"cn=admin,dc=example,dc=org"`,
	"admin_password":    `"secret"`,
	"search_filter":     `"(cn=%u)"`,
	"search_scope":      `"SUBTREE"`,
	"search_deref":      `"NEVER"`,
	"group_membership_secondary_search_base_dn":                              `"ou=groups,dc=example,dc=org"`,
	"group_membership_secondary_search_filter":                               `"(member=$ATTR)"`,
	"group_membership_secondary_search_filter_attribute_from_primary_search": `"dn"`,
	"group_membership_secondary_search_scope":                                `"ONE_LEVEL"`,
	"group_membership_secondary_search_deref":                                `"ALWAYS"`,
}

func attributesExcept(omit string) string {
	var lines []string
	for name, value := range unclearableAttributes {
		if name != omit {
			lines = append(lines, fmt.Sprintf("  %s = %s", name, value))
		}
	}
	return strings.Join(lines, "\n")
}

func TestLdapAuthenticationProfileClearIsRejected(t *testing.T) {
	instance := mockedInstance(t)
	for _, name := range []string{"tf_clear", "default"} {
		t.Run(name, func(t *testing.T) {
			serviceId := "ldap-profile-clear-" + strings.ReplaceAll(name, "_", "-") + "-service"
			instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
			hint := `terraform\s+taint\s+<resource\s+address>,\s+then\s+terraform\s+apply`
			if name == "default" {
				hint = `default\s+profile\s+cannot\s+be\s+deleted\s+and\s+re-created`
			}

			steps := []resource.TestStep{{Config: profileHcl(instance, serviceId, name, attributesExcept(""))}}
			for attribute := range unclearableAttributes {
				steps = append(steps, resource.TestStep{
					Config:      profileHcl(instance, serviceId, name, attributesExcept(attribute)),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(regexp.QuoteMeta(attribute) + `\s+is\s+set(.|\n)*` + hint),
				})
			}
			resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: steps})
		})
	}
}

func TestLdapAuthenticationProfileTaintRemovesUnclearableSetting(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-taint-service"
	mock := instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
	withAdminDn := `  admin_dn = "cn=admin,dc=example,dc=org"`

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: profileHcl(instance, serviceId, "tf_taint", withAdminDn)},
			{
				Config:      profileHcl(instance, serviceId, "tf_taint", ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`admin_dn\s+is\s+set`),
			},
			{
				Taint:  []string{resourceName},
				Config: profileHcl(instance, serviceId, "tf_taint", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceName, "admin_dn"),
					checkSent(mock, "POST", "tf_taint", map[string]string{"adminDn": ""}),
					func(*terraform.State) error {
						if got := mock.Field("tf_taint", "adminDn"); got != "" {
							return fmt.Errorf("re-created profile still has adminDn = %s", got)
						}
						return nil
					},
				),
			},
			{Config: profileHcl(instance, serviceId, "tf_taint", ""), PlanOnly: true},
		},
	})
}

func TestLdapAuthenticationProfileValidation(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-validation-service"
	instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)

	invalid := []struct{ name, extra, expect string }{
		{"bad-name", "", `must\s+be\s+1-32\s+letters`},
		{strings.Repeat("a", 33), "", `must\s+be\s+1-32\s+letters`},
		{"tf_v", `  ldap_server_two = "ldap2.example.org"`, `must\s+start\s+with\s+ldap://\s+or\s+ldaps://`},
		{"tf_v", `  ldap_server_two = "ldap://` + strings.Repeat("a", 2048) + `"`, `string\s+length\s+must\s+be\s+at\s+most\s+2048`},
		{"tf_v", `  ldap_server_two = "ldap://ldap1.example.org:389"`, `ldap_server_two\s+is\s+the\s+same\s+server\s+as\s+ldap_server_one`},
		{"tf_v", "  ldap_server_two = \"ldaps://b.example.org\"\n  ldap_server_three = \"ldaps://b.example.org\"", `ldap_server_three\s+is\s+the\s+same\s+server\s+as\s+ldap_server_two`},
		{"tf_v", `  search_timeout = 0`, `must\s+be\s+between\s+1\s+and\s+40`},
		{"tf_v", `  group_membership_secondary_search_timeout = 41`, `must\s+be\s+between\s+1\s+and\s+40`},
		{"tf_v", `  search_scope = "subtree"`, `value\s+must\s+be\s+one\s+of`},
		{"tf_v", `  group_membership_secondary_search_deref = "SOMETIMES"`, `value\s+must\s+be\s+one\s+of`},
		{"tf_v", `  admin_dn = ""`, `string\s+length\s+must\s+be\s+between\s+1\s+and\s+2048`},
		{"tf_v", `  admin_password = ""`, `string\s+length\s+must\s+be\s+between\s+1\s+and\s+128`},
		{"tf_v", `  admin_password = "` + strings.Repeat("p", 129) + `"`, `string\s+length\s+must\s+be\s+between\s+1\s+and\s+128`},
		{"tf_v", `  search_filter = "` + strings.Repeat("f", 2049) + `"`, `string\s+length\s+must\s+be\s+between\s+1\s+and\s+2048`},
		{"tf_v", `  group_membership_secondary_search_enabled = true`, `group_membership_secondary_search_base_dn\s+is\s+required`},
		{"tf_v", "  group_membership_secondary_search_enabled = true\n  group_membership_secondary_search_base_dn = \"ou=g,dc=example,dc=org\"", `group_membership_secondary_search_filter\s+is\s+required`},
	}
	var steps []resource.TestStep
	for _, c := range invalid {
		steps = append(steps, resource.TestStep{
			Config:      profileHcl(instance, serviceId, c.name, c.extra),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(c.expect),
		})
	}
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: steps})
}

func TestLdapAuthenticationProfileRejected(t *testing.T) {
	instance := mockedInstance(t)
	existing := instance.SetupLdapAuthenticationProfileMocks("ldap-profile-existing-service", nil)
	existing.Seed("tf_existing", map[string]json.RawMessage{"enabled": json.RawMessage(`true`)})

	url := func(serviceId string) string {
		return instance.GetBaseURL() + "/api/v2/missionControl/eventBrokerServices/" + serviceId + "/ldapAuthenticationProfiles"
	}
	httpmock.RegisterResponder("POST", url("ldap-profile-busy-service"), internal.JsonResponder(409,
		`{"message": "Job y8s0l3la7vq is still in progress.", "errorId": "mock"}`))
	httpmock.RegisterResponder("GET", url("ldap-profile-busy-service")+"/tf_busy", internal.JsonResponder(404,
		`{"message": "Could not find LDAP authentication profile tf_busy.", "errorId": "mock"}`))
	httpmock.RegisterResponder("POST", url("ldap-profile-shared-service"), internal.JsonResponder(400,
		`{"message": "Event broker service ldap-profile-shared-service is a shared event broker service, which does not support LDAP authentication profiles.", "errorId": "mock"}`))
	full := instance.SetupLdapAuthenticationProfileMocks("ldap-profile-full-service", nil)
	for i := 1; i <= 8; i++ {
		full.Seed(fmt.Sprintf("tf_full_%d", i), map[string]json.RawMessage{"enabled": json.RawMessage(`true`)})
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      profileHcl(instance, "ldap-profile-existing-service", "tf_existing", ""),
				ExpectError: regexp.MustCompile(`already\s+has\s+an\s+LDAP\s+authentication\s+profile\s+named\s+"tf_existing"(.|\n)*terraform\s+import\s+<resource\s+address>\s+ldap-profile-existing-service/tf_existing`),
			},
			{
				Config:      profileHcl(instance, "ldap-profile-busy-service", "tf_busy", ""),
				ExpectError: regexp.MustCompile(`Resource\s+Conflict(.|\n)*Job\s+y8s0l3la7vq\s+is\s+still\s+in\s+progress`),
			},
			{
				Config:      profileHcl(instance, "ldap-profile-shared-service", "tf_shared", ""),
				ExpectError: regexp.MustCompile(`is\s+a\s+shared\s+event\s+broker\s+service,\s+which\s+does\s+not\s+support\s+LDAP\s+authentication\s+profiles`),
			},
			{
				Config:      profileHcl(instance, "ldap-profile-full-service", "tf_one_too_many", ""),
				ExpectError: regexp.MustCompile(`already\s+has\s+9\s+LDAP\s+authentication\s+profiles`),
			},
			{
				Config:        profileHcl(instance, "ldap-profile-existing-service", "tf_existing", ""),
				ResourceName:  resourceName,
				ImportState:   true,
				ImportStateId: "ldap-profile-existing-service",
				ExpectError:   regexp.MustCompile(`Expected\s+an\s+import\s+ID\s+of\s+the\s+form\s+<service_id>/<name>`),
			},
			{
				Config:        profileHcl(instance, "ldap-profile-existing-service", "tf_existing", ""),
				ResourceName:  resourceName,
				ImportState:   true,
				ImportStateId: "ldap-profile-existing-service/tf_existing/extra",
				ExpectError:   regexp.MustCompile(`Expected\s+an\s+import\s+ID\s+of\s+the\s+form\s+<service_id>/<name>`),
			},
		},
	})
}

func TestLdapAuthenticationProfileFailedCreateIsReplaced(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-failed-create-service"
	mock := instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
	operationUrl := instance.GetBaseURL() + "/api/v2/missionControl/eventBrokerServices/" + serviceId + "/operations/ldap-authentication-profile-operation-123"
	operationEndsAs := func(status, errorBlock string) func() {
		return func() {
			httpmock.RegisterResponder("GET", operationUrl, internal.JsonResponder(200,
				`{"data": {"id": "ldap-authentication-profile-operation-123", "type": "operation", "status": "`+status+`", "error": `+errorBlock+`}}`))
		}
	}

	config := profileHcl(instance, serviceId, "tf_failed", "")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				PreConfig:   operationEndsAs("FAILED", `{"message": "The LDAP server could not be reached"}`),
				Config:      config,
				ExpectError: regexp.MustCompile(`The\s+LDAP\s+server\s+could\s+not\s+be\s+reached`),
			},
			{
				PreConfig: operationEndsAs("SUCCEEDED", "null"),
				Config:    config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate)},
				},
				Check: func(*terraform.State) error {
					if !mock.Exists("tf_failed") {
						return fmt.Errorf("expected the profile to be re-created")
					}
					return nil
				},
			},
		},
	})
}

func TestLdapAuthenticationProfileFailedUpdateIsReported(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-failed-update-service"
	mock := instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
	operationUrl := instance.GetBaseURL() + "/api/v2/missionControl/eventBrokerServices/" + serviceId + "/operations/ldap-authentication-profile-operation-123"
	operationEndsAs := func(status, errorBlock string) func() {
		return func() {
			httpmock.RegisterResponder("GET", operationUrl, internal.JsonResponder(200,
				`{"data": {"id": "ldap-authentication-profile-operation-123", "type": "operation", "status": "`+status+`", "error": `+errorBlock+`}}`))
		}
	}

	updated := profileHcl(instance, serviceId, "tf_failed_update", `  admin_dn = "cn=admin,dc=example,dc=org"`)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				PreConfig: operationEndsAs("SUCCEEDED", "null"),
				Config:    profileHcl(instance, serviceId, "tf_failed_update", ""),
			},
			{
				PreConfig:   operationEndsAs("FAILED", `{"message": "The LDAP server could not be reached"}`),
				Config:      updated,
				ExpectError: regexp.MustCompile(`The\s+LDAP\s+server\s+could\s+not\s+be\s+reached`),
			},
			{
				PreConfig: operationEndsAs("SUCCEEDED", "null"),
				Config:    updated,
				Check: func(*terraform.State) error {
					if got := mock.Field("tf_failed_update", "adminDn"); got != `"cn=admin,dc=example,dc=org"` {
						return fmt.Errorf("expected the retried update to set adminDn, got %s", got)
					}
					return nil
				},
			},
		},
	})
}

func TestLdapAuthenticationProfileImportOfMinimalProfilePlansClean(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-minimal-import-service"
	mock := instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
	mock.Seed("tf_minimal", map[string]json.RawMessage{
		"enabled":       json.RawMessage(`true`),
		"ldapServerOne": json.RawMessage(`"ldap://ldap1.example.org:389"`),
		"searchBaseDn":  json.RawMessage(`"dc=example,dc=org"`),
	})

	config := profileHcl(instance, serviceId, "tf_minimal", "")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             config,
				ResourceName:       resourceName,
				ImportState:        true,
				ImportStateId:      serviceId + "/tf_minimal",
				ImportStatePersist: true,
			},
			{Config: config, PlanOnly: true},
		},
	})
}

func TestLdapAuthenticationProfileFailedReadBackAfterCreateIsReplaced(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-failed-read-back-service"
	mock := instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
	profileUrl := instance.GetBaseURL() + "/api/v2/missionControl/eventBrokerServices/" + serviceId + "/ldapAuthenticationProfiles/tf_read_back"

	config := profileHcl(instance, serviceId, "tf_read_back", "")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					httpmock.RegisterResponder("GET", profileUrl, internal.JsonResponder(503,
						`{"message": "The service is temporarily unavailable.", "errorId": "mock"}`))
				},
				Config:      config,
				ExpectError: regexp.MustCompile(`The\s+service\s+is\s+temporarily\s+unavailable`),
			},
			{
				PreConfig: func() { httpmock.RegisterResponder("GET", profileUrl, nil) },
				Config:    config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate)},
				},
				Check: func(*terraform.State) error {
					if !mock.Exists("tf_read_back") {
						return fmt.Errorf("expected the profile to be re-created")
					}
					return nil
				},
			},
		},
	})
}

func TestLdapAuthenticationProfileDeleteOfMissingProfileSucceeds(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-already-deleted-service"
	instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
	profileUrl := instance.GetBaseURL() + "/api/v2/missionControl/eventBrokerServices/" + serviceId + "/ldapAuthenticationProfiles/tf_gone"

	config := profileHcl(instance, serviceId, "tf_gone", "")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				// The profile is deleted outside Terraform after the refresh, so destroy's DELETE gets a 404.
				PreConfig: func() {
					httpmock.RegisterResponder("DELETE", profileUrl, internal.JsonResponder(404,
						`{"message": "Could not find LDAP authentication profile tf_gone for event broker service `+serviceId+`.", "errorId": "mock"}`))
				},
				Config:  config,
				Destroy: true,
			},
		},
	})
}

func TestLdapAuthenticationProfileManagementOrdering(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-management-service"
	access := instance.SetupLdapManagementAccessMocks(serviceId)
	profiles := instance.SetupLdapAuthenticationProfileMocks(serviceId, access)

	accessHcl := fmt.Sprintf(`
resource "solacecloud_ldap_management_access" "test" {
  service_id            = %q
  enabled               = true
  group_attribute_name  = "memberOf"
  read_only_group_names = ["cn=viewers,dc=example,dc=org"]
  depends_on            = [solacecloud_ldap_authentication_profile.test]
}
`, serviceId)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: profileHcl(instance, serviceId, "management", "") + accessHcl},
			{
				Config:      instance.GetBaseHcl() + strings.Replace(accessHcl, "  depends_on            = [solacecloud_ldap_authentication_profile.test]\n", "", 1),
				ExpectError: regexp.MustCompile(`cannot\s+be\s+deleted\s+while\s+LDAP\s+management\s+access\s+is\s+configured`),
			},
			{Config: profileHcl(instance, serviceId, "management", "") + accessHcl},
		},
		CheckDestroy: func(*terraform.State) error {
			if access.Configured() || profiles.Exists("management") {
				return fmt.Errorf("expected destroy to remove the management access and then the management profile")
			}
			return nil
		},
	})
}

func TestLdapAuthenticationProfilesOnOneServiceApplyWithoutConflict(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-parallel-service"
	mock := instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
	mock.TrackJobs(instance)
	names := []string{"default", "parallel_1", "parallel_2", "parallel_3"}

	config := func(searchTimeout int) string {
		hcl := instance.GetBaseHcl()
		for _, name := range names {
			hcl += fmt.Sprintf(`
resource "solacecloud_ldap_authentication_profile" %q {
  service_id      = %q
  name            = %q
  enabled         = true
  ldap_server_one = "ldap://ldap1.example.org:389"
  search_base_dn  = "dc=example,dc=org"
  search_timeout  = %d
}
`, name, serviceId, name, searchTimeout)
		}
		return hcl
	}
	allHaveTimeout := func(timeout string) resource.TestCheckFunc {
		return func(*terraform.State) error {
			for _, name := range names {
				if got := mock.Field(name, "searchTimeout"); got != timeout {
					return fmt.Errorf("profile %s: searchTimeout %s, want %s", name, got, timeout)
				}
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(5), Check: allHaveTimeout("5")},
			{Config: config(7), Check: allHaveTimeout("7")},
		},
		CheckDestroy: func(*terraform.State) error {
			for _, name := range names[1:] {
				if mock.Exists(name) {
					return fmt.Errorf("profile %s still exists after destroy", name)
				}
			}
			if got := mock.Field("default", "enabled"); got != "false" {
				return fmt.Errorf("default profile enabled = %s after destroy, want false", got)
			}
			return nil
		},
	})
}

func TestLdapAuthenticationProfileServiceOrNameChangeReplaces(t *testing.T) {
	instance := mockedInstance(t)
	first := instance.SetupLdapAuthenticationProfileMocks("ldap-profile-replace-service-a", nil)
	second := instance.SetupLdapAuthenticationProfileMocks("ldap-profile-replace-service-b", nil)
	replaced := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate)},
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: profileHcl(instance, "ldap-profile-replace-service-a", "tf_before", "")},
			{
				Config:           profileHcl(instance, "ldap-profile-replace-service-a", "tf_after", ""),
				ConfigPlanChecks: replaced,
				Check: func(*terraform.State) error {
					if first.Exists("tf_before") || !first.Exists("tf_after") {
						return fmt.Errorf("expected tf_before to be replaced by tf_after")
					}
					return nil
				},
			},
			{
				Config:           profileHcl(instance, "ldap-profile-replace-service-b", "tf_after", ""),
				ConfigPlanChecks: replaced,
				Check: func(*terraform.State) error {
					if first.Exists("tf_after") || !second.Exists("tf_after") {
						return fmt.Errorf("expected the profile to move from service a to service b")
					}
					return nil
				},
			},
		},
	})
}

func TestLdapAuthenticationProfileSearchBaseDnTooLong(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-base-dn-service"
	instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
	config := strings.Replace(profileHcl(instance, serviceId, "tf_v", ""), `"dc=example,dc=org"`, `"`+strings.Repeat("d", 2049)+`"`, 1)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config, PlanOnly: true, ExpectError: regexp.MustCompile(`string\s+length\s+must\s+be\s+between\s+1\s+and\s+2048`)},
		},
	})
}

func TestLdapAuthenticationProfileAdminPasswordIsSensitive(t *testing.T) {
	resp := &fwresource.SchemaResponse{}
	ldapauthenticationprofile.NewLdapAuthenticationProfileResource().Schema(context.Background(), fwresource.SchemaRequest{}, resp)
	for name, attribute := range resp.Schema.Attributes {
		if attribute.IsSensitive() != (name == "admin_password") {
			t.Errorf("%s: sensitive = %v, expected only admin_password to be sensitive", name, attribute.IsSensitive())
		}
	}
}

func TestLdapAuthenticationProfileDefaultDeleteWarns(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-default-delete-service"
	mock := instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
	mock.Seed("default", map[string]json.RawMessage{"enabled": json.RawMessage(`true`)})
	ctx := context.Background()

	client, err := missioncontrol.NewClientWithResponses(instance.GetBaseURL())
	if err != nil {
		t.Fatal(err)
	}
	r := &ldapauthenticationprofile.LdapAuthenticationProfileResource{APIClient: apiclient.NewRetryableClient(client, 3, 10)}
	schemaResp := &fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, schemaResp)
	state := tfsdk.State{Schema: schemaResp.Schema}
	if diags := state.Set(ctx, ldapauthenticationprofile.LdapAuthenticationProfileModel{
		Id:        types.StringValue(serviceId + "/default"),
		ServiceId: types.StringValue(serviceId),
		Name:      types.StringValue("default"),
	}); diags.HasError() {
		t.Fatal(diags)
	}

	resp := &fwresource.DeleteResponse{State: state}
	r.Delete(ctx, fwresource.DeleteRequest{State: state}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("expected no error, got %v", resp.Diagnostics)
	}
	warnings := resp.Diagnostics.Warnings()
	if len(warnings) != 1 || warnings[0].Summary() != "Default LDAP authentication profile disabled, not deleted" {
		t.Fatalf("expected one 'disabled, not deleted' warning, got %v", warnings)
	}
	if !mock.Exists("default") || mock.Field("default", "enabled") != "false" {
		t.Fatalf("expected the default profile to be kept and disabled, enabled = %s", mock.Field("default", "enabled"))
	}
}

func directResource(t *testing.T, instance *internal.TestInstance) (*ldapauthenticationprofile.LdapAuthenticationProfileResource, *fwresource.SchemaResponse) {
	client, err := missioncontrol.NewClientWithResponses(instance.GetBaseURL())
	if err != nil {
		t.Fatal(err)
	}
	r := &ldapauthenticationprofile.LdapAuthenticationProfileResource{APIClient: apiclient.NewRetryableClient(client, 3, 10)}
	schemaResp := &fwresource.SchemaResponse{}
	r.Schema(context.Background(), fwresource.SchemaRequest{}, schemaResp)
	return r, schemaResp
}

func TestLdapAuthenticationProfileDefaultDeleteOfMissingProfileSucceeds(t *testing.T) {
	instance := mockedInstance(t)
	serviceId := "ldap-profile-default-missing-service"
	instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
	httpmock.RegisterResponder("PATCH", instance.GetBaseURL()+"/api/v2/missionControl/eventBrokerServices/"+serviceId+"/ldapAuthenticationProfiles/default",
		internal.JsonResponder(404, `{"message": "Could not find event broker service `+serviceId+`.", "errorId": "mock"}`))
	ctx := context.Background()
	r, schemaResp := directResource(t, instance)

	state := tfsdk.State{Schema: schemaResp.Schema}
	if diags := state.Set(ctx, ldapauthenticationprofile.LdapAuthenticationProfileModel{
		Id:        types.StringValue(serviceId + "/default"),
		ServiceId: types.StringValue(serviceId),
		Name:      types.StringValue("default"),
	}); diags.HasError() {
		t.Fatal(diags)
	}

	resp := &fwresource.DeleteResponse{State: state}
	r.Delete(ctx, fwresource.DeleteRequest{State: state}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("expected a 404 on the disabling PATCH to count as already deleted, got %v", resp.Diagnostics)
	}
}

func TestLdapAuthenticationProfileDefaultAdoptionWarnsAboutStoredPassword(t *testing.T) {
	cases := []struct {
		name          string
		adminPassword types.String
		wantWarning   bool
	}{
		{"password omitted", types.StringNull(), true},
		{"password set", types.StringValue("secret"), false},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			instance := mockedInstance(t)
			serviceId := fmt.Sprintf("ldap-profile-adopt-password-service-%d", i)
			mock := instance.SetupLdapAuthenticationProfileMocks(serviceId, nil)
			seedConsoleDefault(mock)
			ctx := context.Background()
			r, schemaResp := directResource(t, instance)

			plan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diags := plan.Set(ctx, ldapauthenticationprofile.LdapAuthenticationProfileModel{
				ServiceId:     types.StringValue(serviceId),
				Name:          types.StringValue("default"),
				AdminDn:       types.StringValue("cn=console,dc=example,dc=org"),
				AdminPassword: c.adminPassword,
			}); diags.HasError() {
				t.Fatal(diags)
			}

			resp := &fwresource.ModifyPlanResponse{Plan: plan}
			r.ModifyPlan(ctx, fwresource.ModifyPlanRequest{Plan: plan, State: tfsdk.State{Schema: schemaResp.Schema}}, resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("expected no error, got %v", resp.Diagnostics)
			}
			warned := false
			for _, w := range resp.Diagnostics.Warnings() {
				warned = warned || w.Summary() == "Default LDAP authentication profile may keep a stored password"
			}
			if warned != c.wantWarning {
				t.Fatalf("stored-password warning = %v, expected %v; diagnostics: %v", warned, c.wantWarning, resp.Diagnostics)
			}
		})
	}
}

type accScenario struct {
	name  string
	steps []resource.TestStep
}

// labelScenarios names each step's scenario in the log and in its check errors, so a failing "Step N/M" points at one scenario.
func labelScenarios(t *testing.T, scenarios ...accScenario) []resource.TestStep {
	current := "creating the service"
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("LDAP acceptance test failed in or after %s", current)
		}
	})
	var steps []resource.TestStep
	for i, scenario := range scenarios {
		for j, step := range scenario.steps {
			label := fmt.Sprintf("scenario %d/%d %q, step %d/%d", i+1, len(scenarios), scenario.name, j+1, len(scenario.steps))
			preConfig := step.PreConfig
			step.PreConfig = func() {
				current = label
				t.Logf("=== LDAP %s", label)
				if preConfig != nil {
					preConfig()
				}
			}
			if check := step.Check; check != nil {
				step.Check = func(state *terraform.State) error {
					if err := check(state); err != nil {
						return fmt.Errorf("%s: %w", label, err)
					}
					return nil
				}
			}
			steps = append(steps, step)
		}
	}
	return steps
}

func profileGone(instance *internal.TestInstance, service *accService, mock *internal.LdapAuthenticationProfileMock, name string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if mock != nil {
			if mock.Exists(name) {
				return fmt.Errorf("profile %s still exists after it was removed", name)
			}
			return nil
		}
		apiResp, err := instance.GetClient().GetLdapAuthenticationProfileWithResponse(context.Background(), service.id, name)
		if err != nil {
			return err
		}
		if apiResp.StatusCode() != 404 {
			return fmt.Errorf("profile %s still exists after it was removed: GET returned %d", name, apiResp.StatusCode())
		}
		return nil
	}
}

func lifecycleScenario(instance *internal.TestInstance, service *accService, mock *internal.LdapAuthenticationProfileMock) accScenario {
	name := "tfacc_" + strings.ToLower(random.String(8, random.Alphanumeric))
	created := `  ldap_server_two = "ldaps://ldap2.example.org:636"
  admin_dn        = "cn=admin,dc=example,dc=org"
  admin_password  = "first-secret"
  search_filter   = "(uid=%u)"
  search_scope    = "SUBTREE"`
	updated := `  ldap_server_two   = "ldaps://ldap2.example.org:636"
  ldap_server_three = "ldaps://ldap3.example.org:636"
  admin_dn          = "cn=admin,dc=example,dc=org"
  admin_password    = "second-secret"
  search_filter     = "(cn=%u)"
  search_scope      = "ONE_LEVEL"
  search_timeout    = 10
  start_tls         = true`
	secondary := func(timeout int) string {
		return strings.Replace(updated, "search_timeout    = 10", fmt.Sprintf("search_timeout    = %d", timeout), 1) + `
  group_membership_secondary_search_enabled                              = true
  group_membership_secondary_search_base_dn                              = "ou=groups,dc=example,dc=org"
  group_membership_secondary_search_filter                               = "(member=%s)"
  group_membership_secondary_search_filter_attribute_from_primary_search = "dn"
  group_membership_secondary_search_scope                                = "SUBTREE"
  group_membership_secondary_search_deref                                = "NEVER"
  group_membership_secondary_search_timeout                              = 15
  group_membership_secondary_search_follow_continuation_references       = false`
	}
	secondaryKept := resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr(resourceName, "group_membership_secondary_search_enabled", "true"),
		resource.TestCheckResourceAttr(resourceName, "group_membership_secondary_search_base_dn", "ou=groups,dc=example,dc=org"),
		resource.TestCheckResourceAttr(resourceName, "group_membership_secondary_search_filter", "(member=%s)"),
		resource.TestCheckResourceAttr(resourceName, "group_membership_secondary_search_filter_attribute_from_primary_search", "dn"),
		resource.TestCheckResourceAttr(resourceName, "group_membership_secondary_search_scope", "SUBTREE"),
		resource.TestCheckResourceAttr(resourceName, "group_membership_secondary_search_deref", "NEVER"),
		resource.TestCheckResourceAttr(resourceName, "group_membership_secondary_search_timeout", "15"),
		resource.TestCheckResourceAttr(resourceName, "group_membership_secondary_search_follow_continuation_references", "false"),
	)

	return accScenario{name: "lifecycle", steps: []resource.TestStep{
		{
			Config: service.config(instance, name, created),
			Check: resource.ComposeTestCheckFunc(
				service.profileIdIs(name),
				resource.TestCheckResourceAttr(resourceName, "search_scope", "SUBTREE"),
				resource.TestCheckResourceAttr(resourceName, "start_tls", "false"),
				resource.TestCheckResourceAttr(resourceName, "search_timeout", "5"),
			),
		},
		{Config: service.config(instance, name, created), PlanOnly: true},
		{
			Config: service.config(instance, name, updated),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceName, "ldap_server_three", "ldaps://ldap3.example.org:636"),
				resource.TestCheckResourceAttr(resourceName, "search_filter", "(cn=%u)"),
				resource.TestCheckResourceAttr(resourceName, "search_scope", "ONE_LEVEL"),
				resource.TestCheckResourceAttr(resourceName, "search_timeout", "10"),
				resource.TestCheckResourceAttr(resourceName, "start_tls", "true"),
			),
		},
		{Config: service.config(instance, name, updated), PlanOnly: true},
		{Config: service.config(instance, name, secondary(10)), Check: secondaryKept},
		{Config: service.config(instance, name, secondary(10)), PlanOnly: true},
		// DATAGO-152326: an update that does not touch the secondary search must not reset it.
		{
			Config: service.config(instance, name, secondary(20)),
			Check:  resource.ComposeTestCheckFunc(secondaryKept, resource.TestCheckResourceAttr(resourceName, "search_timeout", "20")),
		},
		{Config: service.config(instance, name, secondary(20)), PlanOnly: true},
		{
			ResourceName:            resourceName,
			ImportState:             true,
			ImportStateIdFunc:       func(*terraform.State) (string, error) { return service.id + "/" + name, nil },
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"admin_password"},
		},
		{Config: service.withoutProfile(instance), Check: profileGone(instance, service, mock, name)},
	}}
}

func managementWithAccessScenario(instance *internal.TestInstance, service *accService, access *internal.LdapManagementAccessMock, profiles *internal.LdapAuthenticationProfileMock) accScenario {
	config := service.config(instance, "management", "") + fmt.Sprintf(`
resource "solacecloud_ldap_management_access" "test" {
  service_id            = %s
  enabled               = true
  group_attribute_name  = "memberOf"
  read_only_group_names = ["cn=viewers,dc=example,dc=org"]
  depends_on            = [solacecloud_ldap_authentication_profile.test]
}
`, service.idExpr())
	accessGone := func(*terraform.State) error {
		if access != nil {
			if access.Configured() {
				return fmt.Errorf("management access is still configured after it was removed")
			}
			return nil
		}
		apiResp, err := instance.GetClient().GetLdapManagementAccessWithResponse(context.Background(), service.id)
		if err != nil {
			return err
		}
		if apiResp.StatusCode() != 404 {
			return fmt.Errorf("management access still exists after it was removed: GET returned %d", apiResp.StatusCode())
		}
		return nil
	}

	return accScenario{name: "management profile with management access", steps: []resource.TestStep{
		{
			Config: config,
			Check: resource.ComposeTestCheckFunc(
				service.profileIdIs("management"),
				resource.TestCheckResourceAttr("solacecloud_ldap_management_access.test", "enabled", "true"),
			),
		},
		{Config: config, PlanOnly: true},
		{
			Config: service.withoutProfile(instance),
			Check:  resource.ComposeTestCheckFunc(accessGone, profileGone(instance, service, profiles, "management")),
		},
	}}
}

// The event broker refuses an enabled default profile that has an admin DN but no search filter.
const defaultWithAdminDn = `  admin_dn      = "cn=terraform,dc=example,dc=org"
  search_filter = "(cn=$CLIENT_USERNAME)"`

func defaultKeptAndDisabled(instance *internal.TestInstance, service *accService, mock *internal.LdapAuthenticationProfileMock) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if mock != nil {
			if !mock.Exists("default") || mock.Field("default", "enabled") != "false" {
				return fmt.Errorf("expected the default profile to be kept and disabled, enabled = %s", mock.Field("default", "enabled"))
			}
			return nil
		}
		apiResp, err := instance.GetClient().GetLdapAuthenticationProfileWithResponse(context.Background(), service.id, "default")
		if err != nil {
			return err
		}
		if apiResp.JSON200 == nil || apiResp.JSON200.Data.Enabled == nil || *apiResp.JSON200.Data.Enabled {
			return fmt.Errorf("expected the default profile to be kept and disabled, GET returned %d: %s", apiResp.StatusCode(), apiResp.Body)
		}
		return nil
	}
}

func defaultScenario(instance *internal.TestInstance, service *accService, mock *internal.LdapAuthenticationProfileMock) accScenario {
	// admin_dn keeps the scenario repeatable on a reused service, where the adoption-conflict scenario left it set.
	config := service.config(instance, "default", defaultWithAdminDn)
	return accScenario{name: "default profile", steps: []resource.TestStep{
		{
			Config: config,
			Check: resource.ComposeTestCheckFunc(
				service.profileIdIs("default"),
				resource.TestCheckResourceAttr(resourceName, "enabled", "true"),
			),
		},
		{Config: config, PlanOnly: true},
		{Config: service.withoutProfile(instance), Check: defaultKeptAndDisabled(instance, service, mock)},
	}}
}

func defaultAdoptionConflictScenario(t *testing.T, instance *internal.TestInstance, service *accService, mock *internal.LdapAuthenticationProfileMock) accScenario {
	setOutsideTerraform := func() { seedConsoleDefault(mock) }
	if mock == nil {
		setOutsideTerraform = func() {
			ctx := context.Background()
			adminDn := "cn=console,dc=example,dc=org"
			apiResp, err := instance.GetClient().UpdateLdapAuthenticationProfileWithResponse(ctx, service.id, "default",
				missioncontrol.UpdateLdapAuthenticationProfileJSONRequestBody{AdminDn: &adminDn})
			if err != nil || apiResp.StatusCode() != 202 {
				t.Fatalf("setting admin_dn outside Terraform failed: %v %s", err, apiResp.Body)
			}
			for i := 0; ; i++ {
				get, err := instance.GetClient().GetLdapAuthenticationProfileWithResponse(ctx, service.id, "default")
				if err == nil && get.JSON200 != nil && get.JSON200.Data.AdminDn != nil && *get.JSON200.Data.AdminDn == adminDn {
					return
				}
				if i == 60 {
					t.Fatal("admin_dn set outside Terraform did not show up within 5 minutes")
				}
				time.Sleep(5 * time.Second)
			}
		}
	}

	return accScenario{name: "default profile adoption conflict", steps: []resource.TestStep{
		{
			PreConfig:   setOutsideTerraform,
			Config:      service.config(instance, "default", ""),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(`already\s+has\s+admin_dn\s+set`),
		},
		{
			Config: service.config(instance, "default", defaultWithAdminDn),
			Check:  resource.TestCheckResourceAttr(resourceName, "admin_dn", "cn=terraform,dc=example,dc=org"),
		},
		{Config: service.config(instance, "default", defaultWithAdminDn), PlanOnly: true},
	}}
}

func TestAccLdapAuthenticationProfile(t *testing.T) {
	instance := internal.NewTestInstance()
	instance.Init(internal.ConfigurableParams{})
	service := newAccService(t, instance, "ldap-profile-acc-service")
	var access *internal.LdapManagementAccessMock
	var profiles *internal.LdapAuthenticationProfileMock
	if instance.IsMocked() {
		access = instance.SetupLdapManagementAccessMocks(service.id)
		profiles = instance.SetupLdapAuthenticationProfileMocks(service.id, access)
	}

	service.run(t, instance, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: service.setup(instance, labelScenarios(t,
			lifecycleScenario(instance, service, profiles),
			managementWithAccessScenario(instance, service, access, profiles),
			defaultScenario(instance, service, profiles),
			defaultAdoptionConflictScenario(t, instance, service, profiles),
		)...),
		CheckDestroy: defaultKeptAndDisabled(instance, service, profiles),
	})
}
