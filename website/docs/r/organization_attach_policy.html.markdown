---
subcategory: "Tencent Cloud Organization (TCO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_organization_attach_policy"
sidebar_current: "docs-tencentcloud-resource-organization_attach_policy"
description: |-
  Provides a resource to attach a policy to a target of the Tencent Cloud Organization.
---

# tencentcloud_organization_attach_policy

Provides a resource to attach a policy to a target of the Tencent Cloud Organization.

## Example Usage

```hcl
resource "tencentcloud_organization_attach_policy" "example" {
  policy_id   = 100001
  target_type = "MEMBER"
  target_id   = 100022242314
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

* `id` - ID of the attachment, formatted as `policy_id#policy_type#target_id#target_type`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [AttachPolicy](https://www.tencentcloud.com/document/api/1031/78364)
  - [ListTargetsForPolicy](https://www.tencentcloud.com/document/api/1031/78353)
* Read: [ListTargetsForPolicy](https://www.tencentcloud.com/document/api/1031/78353)
* Delete: [DetachPolicy](https://www.tencentcloud.com/document/api/1031/78358)

## Import

Organization attach policy can be imported using the composite id policy_id#policy_type#target_id#target_type, e.g.

```
terraform import tencentcloud_organization_attach_policy.example 100001#SERVICE_CONTROL_POLICY#100022242314#MEMBER
```

