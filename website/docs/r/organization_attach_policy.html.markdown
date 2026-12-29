---
subcategory: "Tencent Cloud Organization (TCO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_organization_attach_policy"
sidebar_current: "docs-tencentcloud-resource-organization_attach_policy"
description: |-
  Provides a resource to attach a policy to an organization target.
---

# tencentcloud_organization_attach_policy

Provides a resource to attach a policy to an organization target.

## Example Usage

```hcl
resource "tencentcloud_organization_attach_policy" "example" {
  target_id   = 1234567890
  target_type = "MEMBER"
  policy_id   = 9876543210
  type        = "SERVICE_CONTROL_POLICY"
}
```

## Argument Reference

The following arguments are supported:

* `policy_id` - (Required, Int) Policy Id. you can call the ListPolicies api to obtain it.
* `target_id` - (Required, Int) Bind policy target ID. member Uin or department ID.
* `target_type` - (Required, String) Target type. valid values: NODE-department, MEMBER-MEMBER.
* `type` - (Optional, String) POLICY type. default value: SERVICE_CONTROL_POLICY. valid values: SERVICE_CONTROL_POLICY (SERVICE CONTROL POLICY) and TAG_POLICY (TAG POLICY).

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the attachment, formatted as `target_id#target_type#policy_id`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [AttachPolicy](https://www.tencentcloud.com/document/api/1031/78364)
  - [ListPoliciesForTarget](https://www.tencentcloud.com/document/api/1031/78354)
* Read: [ListPoliciesForTarget](https://www.tencentcloud.com/document/api/1031/78354)
* Delete: [DetachPolicy](https://www.tencentcloud.com/document/api/1031/78358)

## Import

Organization attach policy can be imported using the composite id target_id#target_type#policy_id, e.g.

```
terraform import tencentcloud_organization_attach_policy.example 1234567890#MEMBER#9876543210
```

