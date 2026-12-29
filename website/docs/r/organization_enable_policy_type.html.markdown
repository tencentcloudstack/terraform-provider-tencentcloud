---
subcategory: "Tencent Cloud Organization (TCO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_organization_enable_policy_type"
sidebar_current: "docs-tencentcloud-resource-organization_enable_policy_type"
description: |-
  Provides a resource to manage the enabled policy type of a Tencent Cloud Organization. Create and update both call the EnablePolicyType API, read calls DescribePolicyConfig. Destroying this resource only removes it from state; the cloud-side policy type enablement remains.
---

# tencentcloud_organization_enable_policy_type

Provides a resource to manage the enabled policy type of a Tencent Cloud Organization. Create and update both call the EnablePolicyType API, read calls DescribePolicyConfig. Destroying this resource only removes it from state; the cloud-side policy type enablement remains.

## Example Usage

```hcl
resource "tencentcloud_organization_enable_policy_type" "example" {
  organization_id = 100000000001
  policy_type     = "SERVICE_CONTROL_POLICY"
}
```

## Argument Reference

The following arguments are supported:

* `organization_id` - (Required, Int) Organization Id. call the api DescribeOrganization to obtain it.
* `policy_type` - (Required, String) Policy type. Valid values: SERVICE_CONTROL_POLICY: service control policy; TAG_POLICY: tag policy. The default value is SERVICE_CONTROL_POLICY.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the organization policy type enablement, in the format `organization_id#policy_type`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribePolicyConfig](https://www.tencentcloud.com/document/api/1031/78359)
  - [EnablePolicyType](https://www.tencentcloud.com/document/api/1031/78356)
* Read: [DescribePolicyConfig](https://www.tencentcloud.com/document/api/1031/78359)
* Update:
  - [DescribePolicyConfig](https://www.tencentcloud.com/document/api/1031/78359)
  - [EnablePolicyType](https://www.tencentcloud.com/document/api/1031/78356)

## Import

Organization enable policy type can be imported using the composite id organization_id#policy_type, e.g.

```
terraform import tencentcloud_organization_enable_policy_type.example 100000000001#SERVICE_CONTROL_POLICY
```

