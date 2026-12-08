# Shared event broker services are not supported.
variable "service_id" {
  description = "The identifier of the event broker service"
  type        = string
}

# Set it with: export TF_VAR_ldap_admin_password='...'
variable "ldap_admin_password" {
  description = "The password used to bind to the LDAP directory"
  type        = string
  sensitive   = true
}

# Management users are authenticated against the profile named "management".
resource "solacecloud_ldap_authentication_profile" "management" {
  service_id      = var.service_id
  name            = "management"
  enabled         = true
  ldap_server_one = "ldaps://ldap1.example.com:636"
  admin_dn        = "cn=admin,dc=example,dc=com"
  admin_password  = var.ldap_admin_password
  search_base_dn  = "ou=admins,dc=example,dc=com"
  search_filter   = "(cn=$CLIENT_USERNAME)"
}

resource "solacecloud_ldap_management_access" "ldap" {
  service_id           = var.service_id
  enabled              = true
  group_attribute_name = "memberOf"

  read_only_group_names    = ["cn=broker-viewers,ou=groups,dc=example,dc=com"]
  read_write_group_names   = ["cn=broker-editors,ou=groups,dc=example,dc=com"]
  mesh_manager_group_names = ["cn=broker-managers,ou=groups,dc=example,dc=com"]

  # The management profile cannot be deleted while management access uses it.
  depends_on = [solacecloud_ldap_authentication_profile.management]
}
