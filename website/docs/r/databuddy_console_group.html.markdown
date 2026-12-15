---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_console_group"
sidebar_current: "docs-tencentcloud-resource-databuddy_console_group"
description: |-
  Provides a resource to manage a DataBuddy console group.
---

# tencentcloud_databuddy_console_group

Provides a resource to manage a DataBuddy console group.

## Example Usage

```hcl
resource "tencentcloud_databuddy_console_group" "example" {
  group_name     = "tf-example-console-group"
  group_nickname = "tf-example"
  description    = "console group created by terraform"
}
```

## Argument Reference

The following arguments are supported:

* `group_name` - (Required, String) Console group name.
* `description` - (Optional, String) Console group description.
* `group_nickname` - (Optional, String) Console group alias.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateConsoleGroup](https://www.tencentcloud.com/document/api/1332/84779)
  - [ListConsoleGroups](https://www.tencentcloud.com/document/api/1332/84776)
* Read: [ListConsoleGroups](https://www.tencentcloud.com/document/api/1332/84776)
* Update:
  - [ListConsoleGroups](https://www.tencentcloud.com/document/api/1332/84776)
  - [UpdateConsoleGroup](https://www.tencentcloud.com/document/api/1332/84772)
* Delete: [DeleteConsoleGroups](https://www.tencentcloud.com/document/api/1332/84778)

## Import

Databuddy console group can be imported using the id, e.g.

```
terraform import tencentcloud_databuddy_console_group.example 17676143448574812
```

