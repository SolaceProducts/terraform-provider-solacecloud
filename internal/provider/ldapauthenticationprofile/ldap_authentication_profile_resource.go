package ldapauthenticationprofile

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"terraform-provider-solacecloud/internal/provider/apiclient"
	"terraform-provider-solacecloud/internal/provider/operationutils"
	"terraform-provider-solacecloud/internal/shared"
	"terraform-provider-solacecloud/missioncontrol"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const (
	operationTimeout   = 5 * time.Minute
	errCallingAPI      = "Error calling Solace Cloud API"
	defaultProfileName = "default"

	// Read uses these too: the API returns null for a setting that was never written.
	defaultStartTls                           = false
	defaultAllowUnauthenticatedAuthentication = false
	defaultFollowContinuationReferences       = true
	defaultSecondarySearchEnabled             = false
	defaultTimeout                            = 5
)

var _ resource.Resource = &LdapAuthenticationProfileResource{}
var _ resource.ResourceWithImportState = &LdapAuthenticationProfileResource{}
var _ resource.ResourceWithModifyPlan = &LdapAuthenticationProfileResource{}
var _ resource.ResourceWithValidateConfig = &LdapAuthenticationProfileResource{}

func NewLdapAuthenticationProfileResource() resource.Resource {
	return &LdapAuthenticationProfileResource{}
}

type LdapAuthenticationProfileResource struct {
	APIClient          *apiclient.RetryableClientWithResponses
	APIPollingInterval int
}

type LdapAuthenticationProfileModel struct {
	Id                                 types.String `tfsdk:"id"`
	ServiceId                          types.String `tfsdk:"service_id"`
	Name                               types.String `tfsdk:"name"`
	Enabled                            types.Bool   `tfsdk:"enabled"`
	LdapServerOne                      types.String `tfsdk:"ldap_server_one"`
	LdapServerTwo                      types.String `tfsdk:"ldap_server_two"`
	LdapServerThree                    types.String `tfsdk:"ldap_server_three"`
	StartTls                           types.Bool   `tfsdk:"start_tls"`
	AllowUnauthenticatedAuthentication types.Bool   `tfsdk:"allow_unauthenticated_authentication"`
	AdminDn                            types.String `tfsdk:"admin_dn"`
	AdminPassword                      types.String `tfsdk:"admin_password"`
	SearchBaseDn                       types.String `tfsdk:"search_base_dn"`
	SearchFilter                       types.String `tfsdk:"search_filter"`
	SearchScope                        types.String `tfsdk:"search_scope"`
	SearchDeref                        types.String `tfsdk:"search_deref"`
	SearchTimeout                      types.Int64  `tfsdk:"search_timeout"`
	SearchFollowContinuationReferences types.Bool   `tfsdk:"search_follow_continuation_references"`
	SecondarySearchEnabled             types.Bool   `tfsdk:"group_membership_secondary_search_enabled"`
	SecondarySearchBaseDn              types.String `tfsdk:"group_membership_secondary_search_base_dn"`
	SecondarySearchFilter              types.String `tfsdk:"group_membership_secondary_search_filter"`
	SecondarySearchFilterAttribute     types.String `tfsdk:"group_membership_secondary_search_filter_attribute_from_primary_search"`
	SecondarySearchScope               types.String `tfsdk:"group_membership_secondary_search_scope"`
	SecondarySearchDeref               types.String `tfsdk:"group_membership_secondary_search_deref"`
	SecondarySearchTimeout             types.Int64  `tfsdk:"group_membership_secondary_search_timeout"`
	SecondarySearchFollowContinuation  types.Bool   `tfsdk:"group_membership_secondary_search_follow_continuation_references"`
}

// The API keeps the stored value of an omitted field (PATCH merges the request into the stored profile),
// so once one of these is set it can only be changed, never removed.
func (m LdapAuthenticationProfileModel) unclearable() []namedValue {
	return []namedValue{
		{"ldap_server_two", m.LdapServerTwo},
		{"ldap_server_three", m.LdapServerThree},
		{"admin_dn", m.AdminDn},
		{"admin_password", m.AdminPassword},
		{"search_filter", m.SearchFilter},
		{"search_scope", m.SearchScope},
		{"search_deref", m.SearchDeref},
		{"group_membership_secondary_search_base_dn", m.SecondarySearchBaseDn},
		{"group_membership_secondary_search_filter", m.SecondarySearchFilter},
		{"group_membership_secondary_search_filter_attribute_from_primary_search", m.SecondarySearchFilterAttribute},
		{"group_membership_secondary_search_scope", m.SecondarySearchScope},
		{"group_membership_secondary_search_deref", m.SecondarySearchDeref},
	}
}

type namedValue struct {
	name  string
	value attr.Value
}

var ldapServerValidators = []validator.String{
	stringvalidator.LengthAtMost(2048),
	stringvalidator.RegexMatches(regexp.MustCompile(`^ldaps?://`), "must start with ldap:// or ldaps://"),
}

func (r *LdapAuthenticationProfileResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ldap_authentication_profile"
}

func (r *LdapAuthenticationProfileResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	optionalString := func(description string) schema.StringAttribute {
		return schema.StringAttribute{
			MarkdownDescription: description + " Once set, it can be changed but not removed.",
			Optional:            true,
			Validators:          []validator.String{stringvalidator.LengthBetween(1, 2048)},
		}
	}
	enum := func(description string, values ...string) schema.StringAttribute {
		return schema.StringAttribute{
			MarkdownDescription: fmt.Sprintf("%s One of `%s`. Once set, it can be changed but not removed.", description, strings.Join(values, "`, `")),
			Optional:            true,
			Validators:          []validator.String{stringvalidator.OneOf(values...)},
		}
	}
	flag := func(description string, defaultValue bool) schema.BoolAttribute {
		return schema.BoolAttribute{
			MarkdownDescription: fmt.Sprintf("%s Defaults to `%t`.", description, defaultValue),
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(defaultValue),
		}
	}
	timeout := func(description string) schema.Int64Attribute {
		return schema.Int64Attribute{
			MarkdownDescription: description + fmt.Sprintf(" Between 1 and 40. Defaults to `%d`.", defaultTimeout),
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(defaultTimeout),
			Validators:          []validator.Int64{int64validator.Between(1, 40)},
		}
	}
	derefValues := []string{"NEVER", "SEARCH", "BASE", "ALWAYS"}
	scopeValues := []string{"BASE", "ONE_LEVEL", "SUBTREE"}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an LDAP authentication profile of an event broker service: the LDAP servers to contact, " +
			"the credentials to bind with, and the searches that resolve a user and their group membership. " +
			"The `default` profile authenticates clients and the `management` profile authenticates management users " +
			"(see `solacecloud_ldap_management_access`).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The identifier of the profile, in the form `<service_id>/<name>`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"service_id": schema.StringAttribute{
				MarkdownDescription: "The identifier of the event broker service. Changing it replaces the resource.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the profile: 1-32 letters, digits, and underscores. " +
					"`default` adopts the profile every event broker service has; it is disabled, not deleted, on destroy. " +
					"Changing it replaces the resource.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[A-Za-z0-9_]{1,32}$`), "must be 1-32 letters, digits, and underscores"),
				},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Indicates whether the profile is enabled.",
				Required:            true,
			},
			"ldap_server_one": schema.StringAttribute{
				MarkdownDescription: "The URI of the first LDAP server, using the `ldap://` or `ldaps://` scheme.",
				Required:            true,
				Validators:          ldapServerValidators,
			},
			"ldap_server_two": schema.StringAttribute{
				MarkdownDescription: "The URI of the LDAP server contacted when the first does not respond, using the `ldap://` or `ldaps://` scheme. Once set, it can be changed but not removed.",
				Optional:            true,
				Validators:          ldapServerValidators,
			},
			"ldap_server_three": schema.StringAttribute{
				MarkdownDescription: "The URI of the LDAP server contacted when neither of the first two responds, using the `ldap://` or `ldaps://` scheme. Once set, it can be changed but not removed.",
				Optional:            true,
				Validators:          ldapServerValidators,
			},
			"start_tls":                            flag("Indicates whether the connection is upgraded to TLS with StartTLS.", defaultStartTls),
			"allow_unauthenticated_authentication": flag("Indicates whether clients that provide an empty password are authenticated without an LDAP bind.", defaultAllowUnauthenticatedAuthentication),
			"admin_dn":                             optionalString("The distinguished name used to bind to the LDAP directory when searching for users."),
			"admin_password": schema.StringAttribute{
				MarkdownDescription: "The password used to bind to the LDAP directory. The API never returns it, so Terraform cannot detect " +
					"a change made outside Terraform, and it is empty after an import. It is stored in the Terraform state. " +
					"Once set, it can be changed but not removed.",
				Optional:   true,
				Sensitive:  true,
				Validators: []validator.String{stringvalidator.LengthBetween(1, 128)},
			},
			"search_base_dn": schema.StringAttribute{
				MarkdownDescription: "The base distinguished name where the search for users begins.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthBetween(1, 2048)},
			},
			"search_filter":                         optionalString("The LDAP filter used by the search for users."),
			"search_scope":                          enum("How far below `search_base_dn` the search for users descends.", scopeValues...),
			"search_deref":                          enum("When the search for users dereferences LDAP aliases.", derefValues...),
			"search_timeout":                        timeout("The number of seconds the search for users waits for the LDAP server."),
			"search_follow_continuation_references": flag("Indicates whether the search for users follows continuation references.", defaultFollowContinuationReferences),
			"group_membership_secondary_search_enabled": flag("Indicates whether a secondary search resolves group membership after the search for users. "+
				"When `true`, `group_membership_secondary_search_base_dn` and `group_membership_secondary_search_filter` are required.", defaultSecondarySearchEnabled),
			"group_membership_secondary_search_base_dn":                              optionalString("The base distinguished name where the secondary group membership search begins."),
			"group_membership_secondary_search_filter":                               optionalString("The LDAP filter used by the secondary group membership search."),
			"group_membership_secondary_search_filter_attribute_from_primary_search": optionalString("The attribute of the search for users result substituted into `group_membership_secondary_search_filter`."),
			"group_membership_secondary_search_scope":                                enum("How far below `group_membership_secondary_search_base_dn` the secondary group membership search descends.", scopeValues...),
			"group_membership_secondary_search_deref":                                enum("When the secondary group membership search dereferences LDAP aliases.", derefValues...),
			"group_membership_secondary_search_timeout":                              timeout("The number of seconds the secondary group membership search waits for the LDAP server."),
			"group_membership_secondary_search_follow_continuation_references":       flag("Indicates whether the secondary group membership search follows continuation references.", defaultFollowContinuationReferences),
		},
	}
}

func (r *LdapAuthenticationProfileResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	providerConfig := req.ProviderData.(shared.ProviderConfig)
	r.APIClient = apiclient.NewRetryableClient(providerConfig.APIClient, 3, 10)
	r.APIPollingInterval = providerConfig.APIPollingInterval
}

func (r *LdapAuthenticationProfileResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data LdapAuthenticationProfileModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	checkDistinctServers(data, &resp.Diagnostics)

	if data.SecondarySearchEnabled.ValueBool() {
		for _, required := range []namedValue{
			{"group_membership_secondary_search_base_dn", data.SecondarySearchBaseDn},
			{"group_membership_secondary_search_filter", data.SecondarySearchFilter},
		} {
			if required.value.IsNull() {
				resp.Diagnostics.AddAttributeError(path.Root(required.name), "Missing secondary search setting",
					required.name+" is required when group_membership_secondary_search_enabled is true.")
			}
		}
	}
}

func (r *LdapAuthenticationProfileResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var plan LdapAuthenticationProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !req.State.Raw.IsNull() {
		var state LdapAuthenticationProfileModel
		resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
		if resp.Diagnostics.HasError() || !plan.ServiceId.Equal(state.ServiceId) || !plan.Name.Equal(state.Name) {
			return
		}
		checkNotCleared(state, plan, &resp.Diagnostics)
		return
	}

	if r.APIClient == nil || plan.ServiceId.IsUnknown() || plan.Name.ValueString() != defaultProfileName {
		return
	}
	r.checkDefaultAdoption(ctx, plan, &resp.Diagnostics)
}

func checkDistinctServers(data LdapAuthenticationProfileModel, diagnostics *diag.Diagnostics) {
	servers := []namedValue{{"ldap_server_one", data.LdapServerOne}, {"ldap_server_two", data.LdapServerTwo}, {"ldap_server_three", data.LdapServerThree}}
	for i, a := range servers {
		for _, b := range servers[i+1:] {
			av, bv := a.value.(types.String), b.value.(types.String)
			if av.IsNull() || av.IsUnknown() || bv.IsNull() || bv.IsUnknown() {
				continue
			}
			if av.ValueString() == bv.ValueString() {
				diagnostics.AddAttributeError(path.Root(b.name), "Duplicate LDAP server",
					fmt.Sprintf("%s is the same server as %s. Each LDAP server must be different.", b.name, a.name))
			}
		}
	}
}

func checkNotCleared(state, plan LdapAuthenticationProfileModel, diagnostics *diag.Diagnostics) {
	planned := plan.unclearable()
	for i, stored := range state.unclearable() {
		if stored.value.IsNull() || !planned[i].value.IsNull() {
			continue
		}
		if plan.Name.ValueString() == defaultProfileName {
			diagnostics.AddAttributeError(path.Root(stored.name), "LDAP authentication profile setting cannot be removed",
				fmt.Sprintf("%s is set on the default LDAP authentication profile of event broker service %s and cannot be removed: "+
					"the API keeps a stored value when it is omitted, and the default profile cannot be deleted and re-created. "+
					"Keep %s in the configuration, set to the value you want.",
					stored.name, plan.ServiceId.ValueString(), stored.name))
			continue
		}
		diagnostics.AddAttributeError(path.Root(stored.name), "LDAP authentication profile setting cannot be removed",
			fmt.Sprintf("%s is set on LDAP authentication profile %q and cannot be removed: the API keeps a stored value when it is omitted. "+
				"Keep %s in the configuration, or re-create the profile without it: terraform taint <resource address>, then terraform apply",
				stored.name, plan.Name.ValueString(), stored.name))
	}
}

// The default profile is adopted, not created, so settings it already stores that the configuration leaves out would silently survive.
func (r *LdapAuthenticationProfileResource) checkDefaultAdoption(ctx context.Context, plan LdapAuthenticationProfileModel, diagnostics *diag.Diagnostics) {
	stored := LdapAuthenticationProfileModel{ServiceId: plan.ServiceId, Name: plan.Name}
	if !r.readProfile(ctx, &stored, diagnostics) {
		return
	}
	planned := plan.unclearable()
	for i, s := range stored.unclearable() {
		if s.value.IsNull() || !planned[i].value.IsNull() {
			continue
		}
		diagnostics.AddAttributeError(path.Root(s.name), "Default LDAP authentication profile has a setting that cannot be removed",
			fmt.Sprintf("The default LDAP authentication profile of event broker service %s already has %s set, and it cannot be removed: "+
				"the API keeps a stored value when it is omitted. Set %s in the configuration to the value you want.",
				plan.ServiceId.ValueString(), s.name, s.name))
	}

	// The GET never returns admin_password, so a stored one can only be inferred from admin_dn.
	if !stored.AdminDn.IsNull() && plan.AdminPassword.IsNull() {
		diagnostics.AddAttributeWarning(path.Root("admin_password"), "Default LDAP authentication profile may keep a stored password",
			fmt.Sprintf("The default LDAP authentication profile of event broker service %s has admin_dn set, so it may also have a bind password. "+
				"The API never returns admin_password, and an omitted admin_password keeps any stored one. "+
				"Set admin_password in the configuration to replace it.", plan.ServiceId.ValueString()))
	}
}

func (r *LdapAuthenticationProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data LdapAuthenticationProfileModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	serviceId, name := data.ServiceId.ValueString(), data.Name.ValueString()
	unlock, ok := shared.LockService(ctx, serviceId, &resp.Diagnostics)
	if !ok {
		return
	}
	defer unlock()

	var operation *missioncontrol.OperationResponse
	if name == defaultProfileName {
		operation = r.patch(ctx, data, &resp.Diagnostics)
	} else {
		operation = r.post(ctx, data, &resp.Diagnostics)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	// The profile may exist. Record it so Terraform tracks it (as tainted) instead of the next apply getting a 409.
	keepAsTainted := func() {
		data.Id = types.StringValue(profileId(serviceId, name))
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	}

	r.waitForOperation(ctx, serviceId, operation, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		keepAsTainted()
		return
	}

	if !r.readProfile(ctx, &data, &resp.Diagnostics) {
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.AddError("LDAP authentication profile not found",
				fmt.Sprintf("LDAP authentication profile %q was created on event broker service %s but could not be read back.", name, serviceId))
		}
		keepAsTainted()
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *LdapAuthenticationProfileResource) post(ctx context.Context, data LdapAuthenticationProfileModel, diagnostics *diag.Diagnostics) *missioncontrol.OperationResponse {
	serviceId, name := data.ServiceId.ValueString(), data.Name.ValueString()
	update := updateBody(data)
	body := missioncontrol.CreateLdapAuthenticationProfileJSONRequestBody{
		Name:                                  name,
		Enabled:                               data.Enabled.ValueBool(),
		LdapServerOne:                         data.LdapServerOne.ValueString(),
		LdapServerTwo:                         update.LdapServerTwo,
		LdapServerThree:                       update.LdapServerThree,
		StartTls:                              update.StartTls,
		AllowUnauthenticatedAuthentication:    update.AllowUnauthenticatedAuthentication,
		AdminDn:                               update.AdminDn,
		AdminPassword:                         update.AdminPassword,
		SearchBaseDn:                          data.SearchBaseDn.ValueString(),
		SearchFilter:                          update.SearchFilter,
		SearchScope:                           update.SearchScope,
		SearchDeref:                           update.SearchDeref,
		SearchTimeout:                         update.SearchTimeout,
		SearchFollowContinuationReferences:    update.SearchFollowContinuationReferences,
		GroupMembershipSecondarySearchEnabled: update.GroupMembershipSecondarySearchEnabled,
		GroupMembershipSecondarySearchBaseDn:  update.GroupMembershipSecondarySearchBaseDn,
		GroupMembershipSecondarySearchFilter:  update.GroupMembershipSecondarySearchFilter,
		GroupMembershipSecondarySearchFilterAttributeFromPrimarySearch: update.GroupMembershipSecondarySearchFilterAttributeFromPrimarySearch,
		GroupMembershipSecondarySearchScope:                            update.GroupMembershipSecondarySearchScope,
		GroupMembershipSecondarySearchDeref:                            update.GroupMembershipSecondarySearchDeref,
		GroupMembershipSecondarySearchTimeout:                          update.GroupMembershipSecondarySearchTimeout,
		GroupMembershipSecondarySearchFollowContinuationReferences:     update.GroupMembershipSecondarySearchFollowContinuationReferences,
	}

	apiResp, err := r.APIClient.CreateLdapAuthenticationProfileWithResponse(ctx, serviceId, body)
	if err != nil {
		diagnostics.AddError(errCallingAPI, "Could not create LDAP authentication profile, unexpected error: "+err.Error())
		return nil
	}

	// A 409 also covers a busy service, so only an existing profile gets the import hint.
	if apiResp.StatusCode() == http.StatusConflict {
		existing := LdapAuthenticationProfileModel{ServiceId: data.ServiceId, Name: data.Name}
		var readDiags diag.Diagnostics
		if r.readProfile(ctx, &existing, &readDiags) {
			diagnostics.AddError("LDAP authentication profile already exists",
				fmt.Sprintf("Event broker service %s already has an LDAP authentication profile named %q. "+
					"Import it to manage it with Terraform: terraform import <resource address> %s",
					serviceId, name, profileId(serviceId, name)))
			return nil
		}
	}

	if shared.NewMissionControlErrorResponseAdaptor(http.StatusAccepted, apiResp.Body, apiResp.HTTPResponse,
		apiResp.JSON400, apiResp.JSON401, apiResp.JSON403, apiResp.JSON404, apiResp.JSON503,
	).HandleError(diagnostics) {
		return nil
	}
	return apiResp.JSON202
}

func (r *LdapAuthenticationProfileResource) patch(ctx context.Context, data LdapAuthenticationProfileModel, diagnostics *diag.Diagnostics) *missioncontrol.OperationResponse {
	return r.sendPatch(ctx, data.ServiceId.ValueString(), data.Name.ValueString(), updateBody(data), diagnostics)
}

func (r *LdapAuthenticationProfileResource) sendPatch(ctx context.Context, serviceId, name string, body missioncontrol.UpdateLdapAuthenticationProfileJSONRequestBody, diagnostics *diag.Diagnostics) *missioncontrol.OperationResponse {
	apiResp, err := r.APIClient.UpdateLdapAuthenticationProfileWithResponse(ctx, serviceId, name, body)
	if err != nil {
		diagnostics.AddError(errCallingAPI, "Could not update LDAP authentication profile, unexpected error: "+err.Error())
		return nil
	}
	if shared.NewMissionControlErrorResponseAdaptor(http.StatusAccepted, apiResp.Body, apiResp.HTTPResponse,
		apiResp.JSON400, apiResp.JSON401, apiResp.JSON403, apiResp.JSON404, apiResp.JSON503,
	).HandleError(diagnostics) {
		return nil
	}
	return apiResp.JSON202
}

func (r *LdapAuthenticationProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data LdapAuthenticationProfileModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found := r.readProfile(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if !found {
		tflog.Warn(ctx, "LDAP authentication profile not found, removing it from state", map[string]interface{}{
			"serviceId": data.ServiceId.ValueString(),
			"name":      data.Name.ValueString(),
		})
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update sends every configured field: the API merges the request into the stored profile.
func (r *LdapAuthenticationProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan LdapAuthenticationProfileModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	serviceId, name := plan.ServiceId.ValueString(), plan.Name.ValueString()
	unlock, ok := shared.LockService(ctx, serviceId, &resp.Diagnostics)
	if !ok {
		return
	}
	defer unlock()

	operation := r.patch(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	r.waitForOperation(ctx, serviceId, operation, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.readProfile(ctx, &plan, &resp.Diagnostics) {
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.AddError("LDAP authentication profile not found",
				fmt.Sprintf("LDAP authentication profile %q on event broker service %s was removed while it was being updated.", name, serviceId))
		}
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *LdapAuthenticationProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data LdapAuthenticationProfileModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	serviceId, name := data.ServiceId.ValueString(), data.Name.ValueString()
	unlock, ok := shared.LockService(ctx, serviceId, &resp.Diagnostics)
	if !ok {
		return
	}
	defer unlock()

	if name == defaultProfileName {
		r.disableDefault(ctx, serviceId, &resp.Diagnostics)
		return
	}

	apiResp, err := r.APIClient.DeleteLdapAuthenticationProfileWithResponse(ctx, serviceId, name)
	if err != nil {
		resp.Diagnostics.AddError(errCallingAPI, "Could not delete LDAP authentication profile, unexpected error: "+err.Error())
		return
	}

	if apiResp.StatusCode() == http.StatusNotFound {
		warnAlreadyDeleted(ctx, serviceId, name)
		return
	}

	if shared.NewMissionControlErrorResponseAdaptor(http.StatusAccepted, apiResp.Body, apiResp.HTTPResponse,
		apiResp.JSON400, apiResp.JSON401, apiResp.JSON403, nil, apiResp.JSON503,
	).HandleError(&resp.Diagnostics) {
		return
	}

	r.waitForOperation(ctx, serviceId, apiResp.JSON202, &resp.Diagnostics)
}

func (r *LdapAuthenticationProfileResource) disableDefault(ctx context.Context, serviceId string, diagnostics *diag.Diagnostics) {
	disabled := false
	apiResp, err := r.APIClient.UpdateLdapAuthenticationProfileWithResponse(ctx, serviceId, defaultProfileName,
		missioncontrol.UpdateLdapAuthenticationProfileJSONRequestBody{Enabled: &disabled})
	if err != nil {
		diagnostics.AddError(errCallingAPI, "Could not disable the default LDAP authentication profile, unexpected error: "+err.Error())
		return
	}

	if apiResp.StatusCode() == http.StatusNotFound {
		warnAlreadyDeleted(ctx, serviceId, defaultProfileName)
		return
	}

	if shared.NewMissionControlErrorResponseAdaptor(http.StatusAccepted, apiResp.Body, apiResp.HTTPResponse,
		apiResp.JSON400, apiResp.JSON401, apiResp.JSON403, nil, apiResp.JSON503,
	).HandleError(diagnostics) {
		return
	}

	r.waitForOperation(ctx, serviceId, apiResp.JSON202, diagnostics)
	if diagnostics.HasError() {
		return
	}
	diagnostics.AddWarning("Default LDAP authentication profile disabled, not deleted",
		fmt.Sprintf("The default LDAP authentication profile of event broker service %s cannot be deleted. "+
			"It was disabled and removed from the Terraform state; its other settings remain on the event broker service.", serviceId))
}

func warnAlreadyDeleted(ctx context.Context, serviceId, name string) {
	tflog.Warn(ctx, "LDAP authentication profile not found on delete, treating it as already deleted", map[string]interface{}{
		"serviceId": serviceId,
		"name":      name,
	})
}

func (r *LdapAuthenticationProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	serviceId, name, ok := strings.Cut(req.ID, "/")
	if !ok || serviceId == "" || name == "" || strings.Contains(name, "/") {
		resp.Diagnostics.AddError("Invalid import ID",
			fmt.Sprintf("Expected an import ID of the form <service_id>/<name>, got %q.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("service_id"), serviceId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
}

func profileId(serviceId, name string) string {
	return serviceId + "/" + name
}

// admin_password is left as it is: the API never returns it.
func (r *LdapAuthenticationProfileResource) readProfile(ctx context.Context, data *LdapAuthenticationProfileModel, diagnostics *diag.Diagnostics) bool {
	serviceId, name := data.ServiceId.ValueString(), data.Name.ValueString()

	apiResp, err := r.APIClient.GetLdapAuthenticationProfileWithResponse(ctx, serviceId, name)
	if err != nil {
		diagnostics.AddError(errCallingAPI, "Could not read LDAP authentication profile, unexpected error: "+err.Error())
		return false
	}

	if apiResp.StatusCode() == http.StatusNotFound {
		return false
	}

	if shared.NewMissionControlErrorResponseAdaptor(http.StatusOK, apiResp.Body, apiResp.HTTPResponse,
		nil, apiResp.JSON401, apiResp.JSON403, nil, apiResp.JSON503,
	).HandleError(diagnostics) {
		return false
	}
	if apiResp.JSON200 == nil {
		diagnostics.AddError("Unexpected Solace Cloud API response",
			"Could not read LDAP authentication profile: the response did not contain the profile. "+string(apiResp.Body))
		return false
	}

	p := apiResp.JSON200.Data
	data.Id = types.StringValue(profileId(serviceId, name))
	data.Enabled = types.BoolPointerValue(p.Enabled)
	data.LdapServerOne = types.StringPointerValue(p.LdapServerOne)
	data.LdapServerTwo = types.StringPointerValue(p.LdapServerTwo)
	data.LdapServerThree = types.StringPointerValue(p.LdapServerThree)
	data.StartTls = boolOr(p.StartTls, defaultStartTls)
	data.AllowUnauthenticatedAuthentication = boolOr(p.AllowUnauthenticatedAuthentication, defaultAllowUnauthenticatedAuthentication)
	data.AdminDn = types.StringPointerValue(p.AdminDn)
	data.SearchBaseDn = types.StringPointerValue(p.SearchBaseDn)
	data.SearchFilter = types.StringPointerValue(p.SearchFilter)
	data.SearchScope = fromScope(p.SearchScope)
	data.SearchDeref = fromDeref(p.SearchDeref)
	data.SearchTimeout = fromTimeout(p.SearchTimeout)
	data.SearchFollowContinuationReferences = boolOr(p.SearchFollowContinuationReferences, defaultFollowContinuationReferences)
	data.SecondarySearchEnabled = boolOr(p.GroupMembershipSecondarySearchEnabled, defaultSecondarySearchEnabled)
	data.SecondarySearchBaseDn = types.StringPointerValue(p.GroupMembershipSecondarySearchBaseDn)
	data.SecondarySearchFilter = types.StringPointerValue(p.GroupMembershipSecondarySearchFilter)
	data.SecondarySearchFilterAttribute = types.StringPointerValue(p.GroupMembershipSecondarySearchFilterAttributeFromPrimarySearch)
	data.SecondarySearchScope = fromScope(p.GroupMembershipSecondarySearchScope)
	data.SecondarySearchDeref = fromDeref(p.GroupMembershipSecondarySearchDeref)
	data.SecondarySearchTimeout = fromTimeout(p.GroupMembershipSecondarySearchTimeout)
	data.SecondarySearchFollowContinuation = boolOr(p.GroupMembershipSecondarySearchFollowContinuationReferences, defaultFollowContinuationReferences)
	return true
}

func (r *LdapAuthenticationProfileResource) waitForOperation(ctx context.Context, serviceId string, operation *missioncontrol.OperationResponse, diagnostics *diag.Diagnostics) {
	if operation == nil || operation.Data.Id == nil {
		diagnostics.AddError("Unexpected Solace Cloud API response",
			"The LDAP authentication profile request was accepted without an operation identifier, so its progress cannot be tracked.")
		return
	}

	operationutils.WaitForOperationToComplete(&operationutils.OperationParams{
		Ctx:             ctx,
		ServiceId:       serviceId,
		OperationId:     *operation.Data.Id,
		R:               r.APIClient,
		PollingInterval: r.APIPollingInterval,
		Timeout:         operationTimeout,
		Diagnostics:     diagnostics,
	})
}

// Null attributes are omitted; booleans and timeouts always have a value, so they are always sent.
func updateBody(data LdapAuthenticationProfileModel) missioncontrol.UpdateLdapAuthenticationProfileJSONRequestBody {
	return missioncontrol.UpdateLdapAuthenticationProfileJSONRequestBody{
		Enabled:                               data.Enabled.ValueBoolPointer(),
		LdapServerOne:                         data.LdapServerOne.ValueStringPointer(),
		LdapServerTwo:                         data.LdapServerTwo.ValueStringPointer(),
		LdapServerThree:                       data.LdapServerThree.ValueStringPointer(),
		StartTls:                              data.StartTls.ValueBoolPointer(),
		AllowUnauthenticatedAuthentication:    data.AllowUnauthenticatedAuthentication.ValueBoolPointer(),
		AdminDn:                               data.AdminDn.ValueStringPointer(),
		AdminPassword:                         data.AdminPassword.ValueStringPointer(),
		SearchBaseDn:                          data.SearchBaseDn.ValueStringPointer(),
		SearchFilter:                          data.SearchFilter.ValueStringPointer(),
		SearchScope:                           toScope(data.SearchScope),
		SearchDeref:                           toDeref(data.SearchDeref),
		SearchTimeout:                         toTimeout(data.SearchTimeout),
		SearchFollowContinuationReferences:    data.SearchFollowContinuationReferences.ValueBoolPointer(),
		GroupMembershipSecondarySearchEnabled: data.SecondarySearchEnabled.ValueBoolPointer(),
		GroupMembershipSecondarySearchBaseDn:  data.SecondarySearchBaseDn.ValueStringPointer(),
		GroupMembershipSecondarySearchFilter:  data.SecondarySearchFilter.ValueStringPointer(),
		GroupMembershipSecondarySearchFilterAttributeFromPrimarySearch: data.SecondarySearchFilterAttribute.ValueStringPointer(),
		GroupMembershipSecondarySearchScope:                            toScope(data.SecondarySearchScope),
		GroupMembershipSecondarySearchDeref:                            toDeref(data.SecondarySearchDeref),
		GroupMembershipSecondarySearchTimeout:                          toTimeout(data.SecondarySearchTimeout),
		GroupMembershipSecondarySearchFollowContinuationReferences:     data.SecondarySearchFollowContinuation.ValueBoolPointer(),
	}
}

func toScope(v types.String) *missioncontrol.LdapSearchScope {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	scope := missioncontrol.LdapSearchScope(v.ValueString())
	return &scope
}

func fromScope(v *missioncontrol.LdapSearchScope) types.String {
	if v == nil {
		return types.StringNull()
	}
	return types.StringValue(string(*v))
}

func toDeref(v types.String) *missioncontrol.LdapDeref {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	deref := missioncontrol.LdapDeref(v.ValueString())
	return &deref
}

func fromDeref(v *missioncontrol.LdapDeref) types.String {
	if v == nil {
		return types.StringNull()
	}
	return types.StringValue(string(*v))
}

func toTimeout(v types.Int64) *int32 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	timeout := int32(v.ValueInt64())
	return &timeout
}

func fromTimeout(v *int32) types.Int64 {
	if v == nil {
		return types.Int64Value(defaultTimeout)
	}
	return types.Int64Value(int64(*v))
}

func boolOr(v *bool, defaultValue bool) types.Bool {
	if v == nil {
		return types.BoolValue(defaultValue)
	}
	return types.BoolValue(*v)
}
