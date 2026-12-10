---
page_title: "solacecloud_service Resource - terraform-provider-solacecloud"
subcategory: ""
---

# Resource: solacecloud_service

This resource allows you to create and manage event broker services. A service represents an instance of a Solace event broker instance running in the cloud.

## Example Usage

The following examples show how to configure the resource.

### Basic Service Creation

```hcl
resource "solacecloud_service" "broker_service" {
  name             = "my-broker-service"
  datacenter_id    = "eks-eu-central-1a"
  service_class_id = "ENTERPRISE_1K_STANDALONE"
}
```

### Service with Environment

```hcl
# Fetch the Default environment
data "solacecloud_environment" "environment" {
  name = "Default"
}

resource "solacecloud_service" "broker_service" {
  name             = "my-broker-service"
  datacenter_id    = "eks-eu-central-1a"
  service_class_id = "ENTERPRISE_1K_STANDALONE"
  environment_id   = data.solacecloud_environment.environment.id
}
```

### Service with Custom Configuration

```hcl
resource "solacecloud_service" "broker_service" {
  name                 = "my-broker-service"
  datacenter_id        = "eks-eu-central-1a"
  service_class_id     = "ENTERPRISE_1K_STANDALONE"
  message_vpn_name     = "my-custom-vpn"
  max_spool_usage      = 20
  locked               = false
}
```

### Service with a Connection Endpoint

Set `connection_endpoint` to create the service together with a connection endpoint. Set it only when you create the service: adding the block to an existing service does not create a connection endpoint, and the apply fails with "Could not find default connection endpoint" unless a connection endpoint with that name already exists. To add or manage connection endpoints on an existing service, use the [`solacecloud_connection_endpoint`](connection_endpoint.md) resource instead. You cannot change `access_type` after creation.

```hcl
resource "solacecloud_service" "broker_service" {
  name             = "my-broker-service"
  datacenter_id    = "eks-eu-central-1a"
  service_class_id = "ENTERPRISE_1K_STANDALONE"

  connection_endpoint = {
    name        = "public-endpoint"
    description = "Public endpoint created with the service"
    access_type = "PUBLIC"
    ports = {
      smf_tls = {
        port = 55443
      }
      management_tls = {
        port = 943
      }
    }
  }
}
```

See the [Service Connection Endpoint guide](../guides/service_connection_endpoint.md) for more.

### Service with DMR Enabled

Solace Cloud creates new services without Dynamic Message Routing (DMR) unless you opt in. Set `dmr_enabled = true` to create the service with a cloud-managed DMR cluster, and optionally name the cluster.

```hcl
resource "solacecloud_service" "broker_service" {
  name             = "my-broker-service"
  datacenter_id    = "eks-eu-central-1a"
  service_class_id = "ENTERPRISE_1K_STANDALONE"
  dmr_enabled      = true
  cluster_name     = "my-dmr-cluster" # Optional. Solace Cloud generates a name when omitted.
}
```

You can also enable or disable DMR on a service that already exists by changing `dmr_enabled` and applying. The service is not replaced. See [Enabling and Disabling DMR](../guides/service_configuration.md#enabling-and-disabling-dmr) for what each direction does.

### Service with Event Broker Service Password Rotation

Add a `broker_password_rotation` block to rotate the passwords of the event broker service's management users. Change `trigger` and apply to rotate them again. The new passwords are read back into the service's credential attributes in the same apply.

```hcl
resource "solacecloud_service" "broker_service" {
  name             = "my-broker-service"
  datacenter_id    = "eks-eu-central-1a"
  service_class_id = "ENTERPRISE_1K_STANDALONE"

  broker_password_rotation = {
    users   = ["mc-manager", "mc-viewer"]
    trigger = "2026-11-02" # Change this value to rotate the passwords again.
  }
}
```

See [Rotating Event Broker Service Passwords](../guides/service_configuration.md#rotating-event-broker-service-passwords) for when a rotation happens and what to do if one fails.

### Using Service Credentials with Solace Event Broker Provider

```hcl
terraform {
  required_providers {
    solacecloud = {
      source = "registry.terraform.io/solaceproducts/solacecloud"
    }
    solacebroker = {
      source  = "SolaceProducts/solacebroker"
      version = "1.1.0"
    }
  }
}

resource "solacecloud_service" "broker_service" {
  name             = "my-broker-service"
  datacenter_id    = "gke-gcp-us-central1-a"
  service_class_id = "ENTERPRISE_1K_STANDALONE"
}

data "solacecloud_connection_endpoints" "endpoints" {
  service_id = solacecloud_service.broker_service.id
}

data "solacecloud_connection_endpoint_dns_names" "dns" {
  service_id             = solacecloud_service.broker_service.id
  connection_endpoint_id = data.solacecloud_connection_endpoints.endpoints.endpoints[0].id
}

provider "solacebroker" {
  url      = "https://${data.solacecloud_connection_endpoint_dns_names.dns.dns_names[0].dns_name}:${data.solacecloud_connection_endpoints.endpoints.endpoints[0].ports.management_tls.port}"
  username = solacecloud_service.broker_service.message_vpn.manager_management_credential.username
  password = solacecloud_service.broker_service.message_vpn.manager_management_credential.password
}

resource "solacebroker_msg_vpn_queue" "queue1" {
  queue_name      = "my-queue"
  msg_vpn_name    = "msgvpn-${solacecloud_service.broker_service.id}"
  ingress_enabled = true
  egress_enabled  = true
  max_msg_size    = 10000
  partition_count = 1
}
```

## Argument Reference

The following arguments are supported.

### Required Arguments

* `name` - (Required) The event broker service name. Must be between 1 and 50 characters.
* `datacenter_id` - (Required) The identifier of the datacenter where the service will be deployed. Must be between 1 and 50 characters.

### Optional Arguments

* `service_class_id` - (Optional) The identifier of the service class. Default is "DEVELOPER". Valid values include:
  * `DEVELOPER`
  * `ENTERPRISE_250_HIGHAVAILABILITY`
  * `ENTERPRISE_1K_HIGHAVAILABILITY`
  * `ENTERPRISE_50K_HIGHAVAILABILITY`
  * `ENTERPRISE_100K_HIGHAVAILABILITY`
  * `ENTERPRISE_200K_HIGHAVAILABILITY`
  * `ENTERPRISE_5K_HIGHAVAILABILITY`
  * `ENTERPRISE_10K_HIGHAVAILABILITY`
  * `ENTERPRISE_250_STANDALONE`
  * `ENTERPRISE_1K_STANDALONE`
  * `ENTERPRISE_5K_STANDALONE`
  * `ENTERPRISE_10K_STANDALONE`
  * `ENTERPRISE_50K_STANDALONE`
  * `ENTERPRISE_100K_STANDALONE`
  * `ENTERPRISE_200K_STANDALONE`

* `event_broker_version` - (Optional) The event broker version. A default version is provided when this is not specified. The format is release.year or release.year.release type.build number-revision. For more information, see [Release and Versioning Scheme for Event Broker Services](https://docs.solace.com/Cloud/broker-version-conventions.htm).

* `message_vpn_name` - (Optional) The message VPN name. A default message VPN name is provided when this is not specified. Must be between 1 and 26 characters, may only contain alphanumeric, - or _ characters, must begin with alphabetic or _ characters, and cannot be 'default'. For more information, see [Viewing and Managing the Message VPN](https://docs.solace.com/Cloud/Broker-Manager/message-vpn-settings.htm).

* `max_spool_usage` - (Optional) The message spool size, in gigabytes (GB). A default message spool size is provided if this is not specified. Must be between 10 and 6000. For more information, see [Configuring Message Spool Sizes](https://docs.solace.com/Cloud/Configure-Message-Spools.htm).

* `dmr_enabled` - (Optional, Computed) Whether the service has a Dynamic Message Routing (DMR) cluster. Set it to `true` to create the service with a cloud-managed DMR cluster, and omit it (or set it to `false`) for a service without DMR. Changing it on an existing service enables or disables DMR in place, without replacing the service. Disabling DMR deletes the cluster, and Solace Cloud refuses the request while the service belongs to an event mesh. Service packages that always enable DMR (legacy packages) ignore this argument when creating the service. If you set it to `false` on such a package, the provider disables DMR and deletes the cluster right after the service is created so the service matches your configuration, and reports a warning saying so. Remove `dmr_enabled = false` if you want to keep the DMR cluster. Existing configurations that do not set this argument continue to apply without a plan diff, including configurations that set only `cluster_name` for a service that has DMR.

* `cluster_name` - (Optional, Computed) The name of the DMR cluster for the service. Requires `dmr_enabled = true`; setting `cluster_name` without opting in to DMR is rejected during `terraform plan`. You can set it when DMR is enabled, either at creation or when enabling DMR on an existing service. Solace Cloud generates a name when this is omitted, and a service without DMR has no cluster name. An existing cluster cannot be renamed. Must be between 1 and 64 characters, may only contain alphanumeric, - or _ characters, must begin with alphabetic or _ characters, and cannot be 'default'.

* `owned_by` - (Optional, Computed) The unique identifier representing the user who owns the event broker service.

* `locked` - (Optional, Computed) Indicates if you can delete the event broker service after creating it. For more information, see [Using Deletion Protection](https://docs.solace.com/Cloud/ght_service_deletion_protection.htm). The default value is false. The valid values are:
  * `true` - You cannot delete this service
  * `false` - You can delete this service

* `mate_link_encryption` - (Optional, Computed) For high-availability (HA) services, you can enable encryption of the mate-link connection between the primary and backup event brokers, also known as redundancyGroupSSL in the V2 REST API documentation. For more information, see [HA-Link Security](https://docs.solace.com/Cloud/ha_concept.htm?Highlight=mate-link#ha-link-security). The default value is false. Changing it on an existing service enables or disables mate-link encryption in place, without replacing the service. Enabling it also enables Config-Sync encryption if it is not already enabled; disabling it leaves Config-Sync encryption unchanged. The change is refused on a service that is not high-availability, so omit this argument for standalone services. If a new service comes up with a different value than the one configured, the provider changes it right after the service is created. Existing configurations that do not set this argument continue to apply without a plan diff. The valid values are:
  * `true` - Enabled
  * `false` - Disabled

* `custom_router_name` - (Optional) The unique prefix for the name of the router for the event broker service. If left undefined, the service ID will be used. Defining this is useful when replacing a part of a DMR Cluster or DR setup. The value should be left undefined for most use cases.

* `environment_id` - (Optional, Computed) The unique identifier of the environment where you want to create the service. You can only specify an environment identifier when creating services in a Public Region. You cannot specify an environment identifier when creating a service in a Dedicated Region. Creating a service in a Public Region without specifying an environment identifier places it in the default environment.

* `broker_password_rotation` - (Optional) Rotates the passwords of the event broker service's management users. New passwords are generated for you, and the provider reads them back into the `message_vpn` credential attributes in the same apply. This is a complex object with the following attributes:
  * `users` - (Required) The management users whose passwords are rotated. A non-empty set of `mc-editor`, `mc-manager` and `mc-viewer`. They correspond to `message_vpn.editor_management_credential`, `message_vpn.manager_management_credential` and `message_vpn.viewer_management_credential`. `mc-manager` is only available on event brokers that have a manager credential. On any other event broker, `terraform plan` rejects it when you add the block to an existing event broker service or change `trigger`.
  * `trigger` - (Required) An arbitrary, non-empty value, for example a date or a ticket number. Changing it rotates the passwords of `users`.

  The passwords are rotated only when `trigger` changes on an existing event broker service that already has this block. Creating an event broker service with the block, adding the block to an existing event broker service, changing only `users`, and removing the block all rotate nothing. The first `trigger` is only recorded, and adding the block to an existing event broker service shows a plan warning saying so. A rotation that fails is not retried by the provider; see [Rotating Event Broker Service Passwords](../guides/service_configuration.md#rotating-event-broker-service-passwords).

## Attribute Reference

* `id` - The unique identifier for the event broker service.

* `message_vpn` - The Message VPN details. This is a complex object with the following attributes:
  * `name` - The name of the Message VPN.
  * `authentication_basic_enabled` - Indicates whether basic authentication is enabled.
  * `authentication_basic_type` - The authentication type. One of: "INTERNAL", "LDAP", "RADIUS", "NONE".
  * `authentication_client_cert_enabled` - Indicates whether client certificate authentication is enabled.
  * `authentication_client_cert_validate_date_enabled` - Indicates whether the validation of the 'Not Before' and 'Not After' dates in a client certificate is enabled.
  * `max_connection_count` - The maximum number of clients that are permitted to simultaneously connect to the Message VPN.
  * `max_egress_flow_count` - The total permitted number of egress flows for a Message VPN.
  * `max_endpoint_count` - The maximum number of flows that can bind to a non-exclusive durable topic endpoint.
  * `max_ingress_flow_count` - The total permitted number of ingress flows for a Message VPN.
  * `max_msg_spool_usage` - The maximum message spool usage.
  * `max_subscription_count` - The maximum number of unique subscriptions.
  * `max_transacted_session_count` - The maximum number of simultaneous transacted sessions and/or XA Sessions allowed for the given Message VPN.
  * `max_transaction_count` - The total number of simultaneous transactions in a Message VPN.
  * `truststore_uri` - The URI for the TLS truststore.
  * `manager_management_credential` - The credentials for the manager management user.
    * `username` - The username.
    * `password` - The password (sensitive).
  * `editor_management_credential` - The credentials for the editor management user.
    * `username` - The username.
    * `password` - The password (sensitive).
  * `viewer_management_credential` - The credentials for the viewer management user.
    * `username` - The username.
    * `password` - The password (sensitive).
  * `messaging_client_credential` - The credentials for the messaging client.
    * `username` - The username.
    * `password` - The password (sensitive).

* `connection_endpoint` - (Optional) Optional default connection endpoint configuration.
  * Created with the service: if specified, one connection endpoint is created with the provided settings.
  * Updates: later changes to its `name`, `description` or `ports` update that endpoint.
  * Read back on refresh: the provider stores the endpoint's `id` in state and reads the endpoint back on every refresh, including its `access_type`.
  * Import: importing a service does not fill in this attribute.
  * Adding or removing the block: on an existing service, adding it does not create a connection endpoint and removing it does not delete one. To add or manage connection endpoints on an existing service, use the `solacecloud_connection_endpoint` resource.

  This is a complex object with the following attributes:
  * `name` - (Required) The name of the connection endpoint. Must be between 1 and 50 characters.
  * `description` - (Optional) The description for the connection endpoint. Maximum 255 characters.
  * `access_type` - (Required) The connectivity for the connection endpoint. Valid values: `PRIVATE` (private IP) or `PUBLIC` (public Internet IP). This cannot be changed after creation.
  * `ports` - (Required) Port configuration for the connection endpoint protocols.

To read connection endpoint information, use the `solacecloud_connection_endpoints` data source. To manage connection endpoints independently, use the `solacecloud_connection_endpoint` resource.


* `dmr_cluster` - The DMR cluster details. This is null for a service created without DMR (`dmr_enabled` is `false`). This is a complex object with the following attributes:
  * `name` - The name of the DMR cluster.
  * `password` - The password for the cluster (sensitive).
  * `remote_address` - The address of the remote node in the cluster.
  * `primary_router_name` - The name of the primary router in the DMR cluster.
  * `supported_authentication_modes` - The authentication mode between the nodes in the DMR cluster.

## When a Create Fails

The event broker service exists as soon as the create request is accepted, so the provider saves its ID to the Terraform state at that point. If the creation then fails (the service reports `creationState` `FAILED`, or its status cannot be read), the apply fails, and Terraform keeps the service in the state as tainted:

* The next `terraform apply` deletes the failed service and creates a new one.
* `terraform destroy` deletes the failed service.

A refresh of a failed service that has no broker details shows a warning and keeps the service in the state. Deleting a service that no longer exists succeeds.

Earlier provider versions did not save a failed create to the state. An event broker service left behind that way is not managed by Terraform. Delete it in the Cloud Console, or import it with `terraform import` (below) and then delete it with `terraform destroy -target=solacecloud_service.<name>`. An imported failed service is not tainted, so do not run `terraform apply` on it before you delete it: the apply tries to update it and fails.

## Import

You can import event broker services using the service ID:

```bash
terraform import solacecloud_service.broker_service service-id
```
