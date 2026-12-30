---
subcategory: "Tencent Cloud Organization (TCO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_organization_enable_policy_type"
sidebar_current: "docs-tencentcloud-resource-organization_enable_policy_type"
description: |-
  Provides a resource to manage the enabled policy type of a Tencent Cloud Organization. Create and update both call the EnablePolicyType API, read calls DescribePolicyConfig. Destroying this resource only removes it from state; the cloud-side policy type enablement remains and must be disabled manually (for example with the DisablePolicyType API) if it should no longer stay enabled.
---

# tencentcloud_organization_enable_policy_type

Provides a resource to manage the enabled policy type of a Tencent Cloud Organization. Create and update both call the EnablePolicyType API, read calls DescribePolicyConfig. Destroying this resource only removes it from state; the cloud-side policy type enablement remains and must be disabled manually (for example with the DisablePolicyType API) if it should no longer stay enabled.

## Example Usage

```hcl
resource "tencentcloud_organization_enable_policy_type" "example" {
  organization_id = 210955
  policy_type     = "TAG_POLICY"
}
```

## Argument Reference

The following arguments are supported:

* `organization_id` - (Required, Int) Organization Id. call the api DescribeOrganization to obtain it.
* `policy_type` - (Required, String) Policy type. Valid values: SERVICE_CONTROL_POLICY: service control policy; TAG_POLICY: tag policy. The default value is SERVICE_CONTROL_POLICY.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the organization policy type enablement, in the format `organization_id#policy_type`.
* `status` - Status. Valid values: 0 (not enabled) and 1 (enabled).
* `type` - Policy type. Valid values: SERVICE_CONTROL_POLICY (service control policy) and TAG_POLICY (Tag policy).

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

