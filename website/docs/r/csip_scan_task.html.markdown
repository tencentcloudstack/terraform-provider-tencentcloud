---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_scan_task"
sidebar_current: "docs-tencentcloud-resource-csip_scan_task"
description: |-
  Provides a resource to create a CSIP scan task. The CSIP API set bound to this resource has no delete API for a scan task, so destroying the resource only removes it from the Terraform state.
---

# tencentcloud_csip_scan_task

Provides a resource to create a CSIP scan task. The CSIP API set bound to this resource has no delete API for a scan task, so destroying the resource only removes it from the Terraform state.

## Example Usage

```hcl
resource "tencentcloud_csip_scan_task" "example" {
  member_id    = ["mem-6wfo0fzks3"]
  task_mode    = 3
  rule_ids     = ["tc_003"]
  standard_ids = [3, 5]
}
```

## Argument Reference

The following arguments are supported:

* `member_id` - (Optional, Set) Group account member id.
* `rule_ids` - (Optional, Set) Rule collection.
* `standard_ids` - (Optional, Set) Specification ID.
* `task_mode` - (Optional, Int) Detection mode.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create: [CreateScanTask](https://www.tencentcloud.com/search/?wd=CreateScanTask&type=document&lang=en)
* Read: [DescribeScanTaskStatus](https://www.tencentcloud.com/search/?wd=DescribeScanTaskStatus&type=document&lang=en)

## Import

Csip scan task can be imported using the id, e.g.

```
terraform import tencentcloud_csip_scan_task.example csip-main-task-xxxx
```

