---
subcategory: "Cloud Account Integrations"
layout: "lacework"
page_title: "Lacework: lacework_integration_oci_al_os"
description: |-
  Create and manage OCI Audit Log integrations
---

# lacework\_integration\_oci\_al\_os

Use this resource to configure an OCI Audit Log integration, which sends the audit log of an OCI tenancy to
Lacework FortiCNAPP for analysis. The audit log is delivered through an Object Storage bucket, a stream and a
Connector Hub connector in each region, all with the same name inside one compartment. The Lacework OCI audit log
Terraform module creates them and outputs `compartment_ocid` and `resource_name`.

One integration covers every region of a tenancy, and a tenancy can only have one OCI Audit Log integration.
Adding a region does not change the integration.

~> **Note:** The OCI Audit Log integration is not yet available to every Lacework account. If it is not enabled
for your account, creating the integration fails with a `403` error.

-> **Note:** Creating the integration checks that the API signing key can sign in, that `home_region` is the
tenancy's home region, and that an active stream named `resource_name` exists in `compartment_id` in the home
region. Apply the module's home-region resources before this resource.

## Example Usage

```hcl
resource "lacework_integration_oci_al_os" "account_abc" {
  name           = "account ABC"
  tenant_id      = "ocid1.tenancy.oc1..abcdefghijklmnopqrstuvxyz1234567890"
  tenant_name    = "tenant_xyz"
  home_region    = "us-ashburn-1"
  user_ocid      = "ocid1.user.oc1..abcdefghijklmnopqrstuvxyz1234567890"
  compartment_id = "ocid1.compartment.oc1..abcdefghijklmnopqrstuvxyz1234567890"
  resource_name  = "lacework-oci-audit-a1b2c3"
  credentials {
    fingerprint = "00:01:02:03:04:05:06:07:08:09:0a:0b:0c:0d:0e:0f"
    private_key = "-----BEGIN PRIVATE KEY-----\n ... -----END PRIVATE KEY-----\n"
  }
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required) The OCI Audit Log integration name.
* `tenant_id` - (Required) The OCID of the tenancy to be integrated with Lacework.
* `tenant_name` - (Required) The name of the tenancy to be integrated with Lacework.
* `home_region` - (Required) The home region of the tenancy.
* `user_ocid` - (Required) The OCID of the OCI user used in the integration.
* `compartment_id` - (Required) The OCID of the compartment that holds the audit log bucket, stream and connector
  of every region (the module's `compartment_ocid` output).
* `resource_name` - (Required) The name shared by the audit log bucket, stream and connector in every region (the
  module's `resource_name` output, `lacework-oci-audit-<suffix>`).
* `credentials` - (Required) The credentials needed by the integration. See [Credentials](#credentials) below for
  details.
* `enabled` - (Optional) The state of the integration. Defaults to `true`.
* `retries` - (Optional) The number of attempts to create the integration. Defaults to `5`.

### Credentials

`credentials` supports the following arguments:

* `fingerprint` - (Required) The fingerprint of the public key used for authentication.
* `private_key` - (Required) The private key used for authentication in PEM format.

## Import

A Lacework OCI Audit Log integration can be imported using a `INT_GUID`, e.g.

```
$ terraform import lacework_integration_oci_al_os.account_abc EXAMPLE_1234BAE1E42182964D23973F44CFEA3C4AB63B99E9A1EC5
```
-> **Note:** To retrieve the `INT_GUID` from existing integrations in your account, use the
	Lacework CLI command `lacework cloud-account list`. To install this tool follow
	[this documentation](https://docs.lacework.com/cli/).
