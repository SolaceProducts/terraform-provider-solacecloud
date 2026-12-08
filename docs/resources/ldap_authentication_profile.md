---
page_title: "solacecloud_ldap_authentication_profile Resource - terraform-provider-solacecloud"
subcategory: ""
---

# Resource: solacecloud_ldap_authentication_profile

This resource manages an LDAP authentication profile of an event broker service. A profile tells the event broker service which LDAP servers to contact, which credentials to bind with, and how to search for a user and their group membership.

Two profile names have a fixed meaning:

* `default` authenticates clients. Every event broker service has it, and it cannot be deleted. For more information, see [The Default Profile](#the-default-profile).
* `management` authenticates management users when [`solacecloud_ldap_management_access`](ldap_management_access.md) is configured.

A profile with any other name is stored on the event broker service, but nothing uses it.

**Prerequisites:**
- An existing event broker service. Shared event broker services are not supported.

## Example Usage

```hcl
variable "ldap_admin_password" {
  type      = string
  sensitive = true
}

# Authenticates clients. Every event broker service has it; destroying this resource disables it.
resource "solacecloud_ldap_authentication_profile" "default" {
  service_id      = solacecloud_service.broker_service.id
  name            = "default"
  enabled         = true
  ldap_server_one = "ldaps://ldap1.example.com:636"
  admin_dn        = "cn=admin,dc=example,dc=com"
  admin_password  = var.ldap_admin_password
  search_base_dn  = "ou=people,dc=example,dc=com"
  search_filter   = "(cn=$CLIENT_USERNAME)"
}

resource "solacecloud_ldap_authentication_profile" "management" {
  service_id      = solacecloud_service.broker_service.id
  name            = "management"
  enabled         = true
  ldap_server_one = "ldaps://ldap1.example.com:636"
  ldap_server_two = "ldaps://ldap2.example.com:636"
  admin_dn        = "cn=admin,dc=example,dc=com"
  admin_password  = var.ldap_admin_password
  search_base_dn  = "ou=people,dc=example,dc=com"
  search_filter   = "(cn=$CLIENT_USERNAME)"
  search_scope    = "SUBTREE"
}

resource "solacecloud_ldap_management_access" "ldap" {
  service_id            = solacecloud_service.broker_service.id
  enabled               = true
  group_attribute_name  = "memberOf"
  read_only_group_names = ["cn=broker-viewers,ou=groups,dc=example,dc=com"]

  depends_on = [solacecloud_ldap_authentication_profile.management]
}
```

Pass the password through an environment variable rather than writing it in a file:

```bash
export TF_VAR_ldap_admin_password='...'
terraform apply
```

## Argument Reference

### Required Arguments

* `service_id` - (Required) The identifier of the event broker service. Changing it replaces the resource.
* `name` - (Required) The name of the profile: 1-32 letters, digits and underscores. Changing it replaces the resource.
* `enabled` - (Required) Indicates whether the profile is enabled.
* `ldap_server_one` - (Required) The URI of the first LDAP server, using the `ldap://` or `ldaps://` scheme. At most 2,048 characters. An `ldap://` server without `start_tls = true` receives the bind password and the credentials of each user in cleartext, so use `ldaps://` or StartTLS.
* `search_base_dn` - (Required) The base distinguished name where the search for users begins. At most 2,048 characters.

### Optional Arguments

* `ldap_server_two` - (Optional) The URI of the LDAP server contacted when the first does not respond. Same format as `ldap_server_one`.
* `ldap_server_three` - (Optional) The URI of the LDAP server contacted when neither of the first two responds. Same format as `ldap_server_one`.
* `start_tls` - (Optional) Indicates whether the connection is upgraded to TLS with StartTLS. Use it with `ldap://` servers. Defaults to `false`.
* `allow_unauthenticated_authentication` - (Optional) Indicates whether clients that provide an empty password are authenticated without an LDAP bind. Defaults to `false`.
* `admin_dn` - (Optional) The distinguished name used to bind to the LDAP directory when searching for users.
* `admin_password` - (Optional, Sensitive) The password used to bind to the LDAP directory. At most 128 characters. For more information, see [The Admin Password](#the-admin-password).
* `search_filter` - (Optional) The LDAP filter used by the search for users.
* `search_scope` - (Optional) How far below `search_base_dn` the search for users descends: `BASE`, `ONE_LEVEL` or `SUBTREE`.
* `search_deref` - (Optional) When the search for users dereferences LDAP aliases: `NEVER`, `SEARCH`, `BASE` or `ALWAYS`.
* `search_timeout` - (Optional) The number of seconds the search for users waits for the LDAP server, from 1 to 40. Defaults to `5`.
* `search_follow_continuation_references` - (Optional) Indicates whether the search for users follows continuation references. Defaults to `true`.
* `group_membership_secondary_search_enabled` - (Optional) Indicates whether a secondary search resolves group membership after the search for users. Defaults to `false`. When `true`, `group_membership_secondary_search_base_dn` and `group_membership_secondary_search_filter` are required.
* `group_membership_secondary_search_base_dn` - (Optional) The base distinguished name where the secondary search begins.
* `group_membership_secondary_search_filter` - (Optional) The LDAP filter used by the secondary search.
* `group_membership_secondary_search_filter_attribute_from_primary_search` - (Optional) The attribute of the search for users result that is substituted into `group_membership_secondary_search_filter`.
* `group_membership_secondary_search_scope` - (Optional) How far below `group_membership_secondary_search_base_dn` the secondary search descends: `BASE`, `ONE_LEVEL` or `SUBTREE`.
* `group_membership_secondary_search_deref` - (Optional) When the secondary search dereferences LDAP aliases: `NEVER`, `SEARCH`, `BASE` or `ALWAYS`.
* `group_membership_secondary_search_timeout` - (Optional) The number of seconds the secondary search waits for the LDAP server, from 1 to 40. Defaults to `5`.
* `group_membership_secondary_search_follow_continuation_references` - (Optional) Indicates whether the secondary search follows continuation references. Defaults to `true`.

The three LDAP servers must be different. Optional strings must not be empty and are at most 2,048 characters: to leave one unset, omit it.

## Attribute Reference

* `id` - The identifier of the profile, in the form `<service_id>/<name>`.

## Settings That Cannot Be Removed

The API keeps the stored value of any setting a request leaves out, so once one of the following is set, it can be changed but not removed:

`ldap_server_two`, `ldap_server_three`, `admin_dn`, `admin_password`, `search_filter`, `search_scope`, `search_deref`, `group_membership_secondary_search_base_dn`, `group_membership_secondary_search_filter`, `group_membership_secondary_search_filter_attribute_from_primary_search`, `group_membership_secondary_search_scope` and `group_membership_secondary_search_deref`.

If you remove one of them from your configuration, `terraform plan` fails with an error naming it rather than planning a change that would not happen. To remove the setting from a profile other than `default`, remove it from your configuration, then mark the profile for re-creation and apply:

```bash
terraform taint solacecloud_ldap_authentication_profile.management
terraform apply
```

`terraform apply -replace` does not work here: Terraform first plans the change against the existing profile, and that plan fails with the same error. For the `management` profile, the deletion fails while `solacecloud_ldap_management_access` is configured on the event broker service; remove the management access first.

The `default` profile cannot be re-created. Keep the setting in your configuration, set to the value you want.

## The Admin Password

The API never returns `admin_password`. As a result:

* Terraform keeps the password you configured in its state. The state is the only copy Terraform has, so store it in a backend that encrypts it at rest and restricts who can read it.
* Terraform cannot detect a password changed outside Terraform, for example in the Cloud Console. The next `terraform apply` that changes the profile sends the configured password again and overwrites the other one. Make password changes in your Terraform configuration.
* After an import, `admin_password` is empty in the state. Set it in your configuration and apply to bring it under Terraform management.
* The password cannot be removed, only changed. For more information, see [Settings That Cannot Be Removed](#settings-that-cannot-be-removed).

## The Default Profile

Every event broker service has a `default` profile, so `name = "default"` adopts it instead of creating it:

* If the profile already has a setting from [Settings That Cannot Be Removed](#settings-that-cannot-be-removed) that your configuration leaves out, for example an `admin_dn` set in the Cloud Console, `terraform plan` fails with an error naming it. Add it to your configuration, or import the profile first. The API never returns `admin_password`, so a password set outside Terraform is not detected and stays until you set one. If the profile has `admin_dn` set and your configuration has no `admin_password`, `terraform plan` shows a warning that the profile may keep a stored password.
* Destroying the resource does not delete the profile. For more information, see [Destroying the Default Profile](#destroying-the-default-profile).

## Destroying the Default Profile

The `default` profile cannot be deleted. Destroying the resource sets `enabled = false`, removes the profile from the state, and shows a warning. If the event broker service no longer exists, the destroy succeeds. Every other setting stays on the event broker service, including the LDAP servers, `admin_dn` and `admin_password`.

Because those settings stay, adding the `default` profile back to your configuration later fails `terraform plan` if it leaves out one of them, as described in [The Default Profile](#the-default-profile). Include those settings in your configuration, or import the profile first.

## Update Behavior

Changes to every argument except `service_id` and `name` are applied in place. The provider sends every configured argument, including `admin_password`, and waits for the update to finish. Changing `service_id` or `name` replaces the resource: the profile is deleted and created again. For the `management` profile, the deletion fails while `solacecloud_ldap_management_access` is configured on the event broker service; remove the management access first.

An event broker service runs one job at a time. Within one provider instance, writes to the LDAP authentication profiles, the LDAP management access, the certificate authorities, the connection endpoints and the connection endpoint DNS names of one service run one after another, so a configuration with several of them on one service applies without conflicts. Each write takes the time of one job, so many of them take correspondingly longer.

This ordering does not cover other jobs on the same event broker service: changes to `solacecloud_service`, `solacecloud_connection_endpoint_dns_name_move`, changes made in the Cloud Console, or a second provider instance (a provider alias). If the same `terraform apply` also changes one of those, the apply can fail with "Resource Conflict" and "Job <job id> is still in progress." Add `depends_on` so the changes run one after another, or apply again.

## Delete Behavior

Deleting the resource deletes the profile and waits for the deletion to finish. If the profile was already deleted outside Terraform, the deletion succeeds. For the `default` profile, see [Destroying the Default Profile](#destroying-the-default-profile).

The `management` profile cannot be deleted while `solacecloud_ldap_management_access` is configured on the event broker service. Add `depends_on` from the management access resource to the profile, as in the example, so Terraform deletes the management access first.

## Import

You can import a profile using `<service_id>/<name>`.

**Using Terraform 1.5+ import blocks:**

```hcl
import {
  to = solacecloud_ldap_authentication_profile.management
  id = "myserviceid/management"
}
```

**Using the command line (for one-off imports):**

```bash
terraform import solacecloud_ldap_authentication_profile.management myserviceid/management
```

`admin_password` is empty after an import. For more information, see [The Admin Password](#the-admin-password).

## Troubleshooting

### "LDAP authentication profile already exists"

The event broker service already has a profile with that name that Terraform does not manage, for example, one made in the Cloud Console. Import it instead of creating it.

This error also happens if the Terraform process was stopped during a create, after the create request was accepted. The profile exists on the event broker service but not in your Terraform state. Import it, then apply again.

### "LDAP authentication profile setting cannot be removed"

A setting that cannot be removed was taken out of the configuration. For more information, see [Settings That Cannot Be Removed](#settings-that-cannot-be-removed).

### "Default LDAP authentication profile has a setting that cannot be removed"

The `default` profile already has a setting that your configuration leaves out, for example an `admin_dn` set in the Cloud Console. Add the setting to your configuration with the value you want, or import the profile first. For more information, see [The Default Profile](#the-default-profile).

### "Default LDAP authentication profile may keep a stored password"

This warning appears when Terraform adopts the `default` profile, the profile has `admin_dn` set, and your configuration has no `admin_password`. The API never returns the password, so Terraform cannot tell whether one is stored. Set `admin_password` to replace any stored password. For more information, see [The Default Profile](#the-default-profile).

### "Please specify a search filter" on the `default` profile

The event broker service refuses an enabled `default` profile that has `admin_dn` set but no `search_filter`. The apply fails with "The operation failed." and this message. Set `search_filter`, for example `(cn=$CLIENT_USERNAME)`, and apply again.

### "Provider produced inconsistent result after apply"

The update operation succeeded, but the event broker service did not apply all of the changes, so the profile still has some of its old values. This is a known issue on the event broker service side, not in the provider. Terraform saves the values the profile actually has. Run `terraform apply` again to send the changes again.

### Changes Made Outside the Cloud Console or API

Terraform reads the profile from Mission Control. Changes made directly on the event broker, for example through SEMP or Broker Manager, are not visible to Mission Control and are not detected.
