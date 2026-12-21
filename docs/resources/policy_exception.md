---
subcategory: "Policy Exceptions"
layout: "lacework"
page_title: "Lacework: lacework_policy_exception"
description: |-
  Create and manage Lacework Policy Exceptions
---

# lacework\_policy\_exception

Add exceptions to Lacework policies

For more information, see the [Adding Exceptions to a Policy](https://docs.lacework.com/add-exception-to-LQL-policy-lw-console).

## Example Usage

Create a Lacework Policy Exception to exempt specified aws account from policy.

```hcl
resource "lacework_policy_exception" "example" {
  policy_id   = "lacework-global-73"
  description = "Exception for account 123456789"
  constraint {
    field_key   = "accountIds"
    field_values = ["123456789"]
  }
}
```


Create a Lacework Policy Exception to exempt specified `resourceTags` from policy.

```hcl
resource "lacework_policy_exception" "example" {
  policy_id   = "lacework-global-73"
  description = "Exception for resource tag example1 and example2"

  constraint {
    field_key = "resourceTags"
    field_values_map {
      key   = "example_tag1"
      value = ["example_value", "example_value1"]
    }
    field_values_map {
      key   = "example_tag2"
      value = ["example_value", "example_value1"]
    }
  }
}
```

## Argument Reference

The following arguments are supported:

* `description` - (Required) The description of the policy exception.
* `policy_id` - (Required) The id of the policy the exception is associated with.
* `constraint` - (Required) Constraint. See [Constraint](#constraint) below for details.

### Constraint

`constraint` supports the following arguments:

* `field_key` - (Required) The key of the constraint being applied. The valid keys depend on the policy. See [Field Keys](#field-keys) below for details.
* `field_values` - (Optional) The values related to the constraint key.
* `field_value_map` - (Optional, **Deprecated**) FieldValueMap. See [FieldValuesMap](#fieldvaluesmap) below for details.
* `field_values_map` - (Optional) FieldValuesMap. See [FieldValuesMap](#fieldvaluesmap) below for details.

### Field Keys

Each policy accepts its own set of keys. These are the keys that most policies of each cloud provider accept:

| Policies   | Keys |
|------------|------|
| AWS        | `accountIds`, `arns`, `regionNames`, `resourceNames`, `resourceTags` |
| Azure      | `tenants`, `subscriptions`, `azureResourceGroup`, `regionNames`, `resourceName`, `resourceTags` |
| GCP        | `organizations`, `projects`, `resourceName`, `resourceLabel` |
| OCI        | `compartmentIds`, `nestedCompartmentIds`, `regionNames`, `resourceName` |
| Kubernetes | `k8sAccountIds`, `k8sClusterNames`, `k8sRegionNames`, `k8sNamespaces`, `k8sResourceTypes`, `k8sClusterResourceNames`, `k8sResourceLabels` |

The keys `resourceTags`, `resourceLabel` and `k8sResourceLabels` take key value pairs, set them with `field_values_map`.
All other keys take a list of strings, set them with `field_values`.

-> **Note:** The key for resource names is `resourceNames` for AWS policies, `k8sClusterResourceNames` for Kubernetes
policies and `resourceName` for Azure, GCP and OCI policies.

To see the keys that one policy accepts, use the Lacework CLI. To install this tool follow
[this documentation](https://docs.lacework.com/cli/).

```
$ lacework policy show lacework-global-73 --json | jq '.exceptionConfiguration.constraintFields[].fieldKey'
"accountIds"
"arns"
"regionNames"
"resourceNames"
"resourceTags"
```

If a key is not valid for the policy, `terraform apply` fails with an error that lists the valid keys.

### FieldValuesMap

`field_value_map` allows defining constraint values for the `resourceTags` field key. Where `field_value_map` key
property is the name of a given resource tag, and `value` includes any value that should match this exception.
**Deprecated** Use `field_values_map` instead.

`field_values_map` allows defining constraint values for the field keys that take key value pairs, such as `resourceTags`.
Where `field_values_map` key property is the name of a given resource tag or label, and `value` includes a list of values
that should match this exception.

## Import

A Lacework policy exception can be imported using the `POLICY_ID` and the `EXCEPTION_ID`, separated by a `/`, e.g.

```
$ terraform import lacework_policy_exception.example lacework-global-73/1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d
```

Or with an `import` block:

```hcl
import {
  id = "lacework-global-73/1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d"
  to = lacework_policy_exception.example
}
```

A key value pair that has a single value, and not a list of values, is imported as `field_values_map` with a
list of one value. If the configuration has that pair in the deprecated `field_value_map`, the first plan after
the import shows a difference. It converges after one apply.

-> **Note:** To retrieve the `EXCEPTION_ID` of the exceptions of a policy, use the Lacework CLI command
`lacework policy-exception list <policy_id>`. To install this tool follow
[this documentation](https://docs.lacework.com/cli/).
