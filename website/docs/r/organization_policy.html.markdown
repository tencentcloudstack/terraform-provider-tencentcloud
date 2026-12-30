---
subcategory: "Tencent Cloud Organization (TCO)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_organization_policy"
sidebar_current: "docs-tencentcloud-resource-organization_policy"
description: |-
  Provides a resource to manage an Organization policy.
---

# tencentcloud_organization_policy

Provides a resource to manage an Organization policy.

## Example Usage

```hcl
resource "tencentcloud_organization_policy" "example" {
  content = jsonencode({
    tags = {
      created_by = {
        tag_key = {
          "@@assign" = "created_by"
        }
        tag_value = {
          "@@assign" = ["terraform"]
        }
      }
    }
  })
  description = "remark."
  name        = "tftest"
  type        = "TAG_POLICY"
}
```

## Argument Reference

The following arguments are supported:

* `content` - (Required, String) Policy content. See the CAM policy syntax.
* `name` - (Required, String) Policy name. The length ranges from 1 to 128 characters, and can contain chinese characters, english letters, digits, and underscores (_).
* `type` - (Required, String) Policy type. Valid values: SERVICE_CONTROL_POLICY: service control policy; TAG_POLICY: tag policy. The default value is SERVICE_CONTROL_POLICY.
* `description` - (Optional, String) Policy description.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the policy, in the form `policy_id#type`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreatePolicy](https://www.tencentcloud.com/document/api/1031/78363)
  - [DescribePolicy](https://www.tencentcloud.com/document/api/1031/78360)
* Read: [DescribePolicy](https://www.tencentcloud.com/document/api/1031/78360)
* Update:
  - [DescribePolicy](https://www.tencentcloud.com/document/api/1031/78360)
  - [UpdatePolicy](https://www.tencentcloud.com/document/api/1031/78352)
* Delete: [DeletePolicy](https://www.tencentcloud.com/document/api/1031/78362)

## Import

Organization policy can be imported using the composite id policy_id#type, e.g.

```
terraform import tencentcloud_organization_policy.example 1001#SERVICE_CONTROL_POLICY
```

