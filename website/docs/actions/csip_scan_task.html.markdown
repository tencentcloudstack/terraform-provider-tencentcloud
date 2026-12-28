---
subcategory: "CSIP"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_csip_scan_task"
sidebar_current: "docs-tencentcloud-action-csip_scan_task"
description: |-
  Provides an action to create a CSIP (Cloud Security Intelligence Platform) immediate scan task via the CreateScanTask API. This is a one-time operation; no cloud-side state is persisted after the action completes.
---

# tencentcloud_csip_scan_task

Provides an action to create a CSIP (Cloud Security Intelligence Platform) immediate scan task via the CreateScanTask API. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

## Example Usage

```hcl
action "tencentcloud_csip_scan_task" "example" {
  config {
    member_id    = ["mem-6wfo0fzks3"]
    task_mode    = 3
    rule_ids     = ["tc_003"]
    standard_ids = [3, 5]
  }
}
```

## Argument Reference

The following arguments are supported:

* `member_id` - (Optional, List) Group account member id.
* `rule_ids` - (Optional, List) Rule collection.
* `standard_ids` - (Optional, List) Specification ID.
* `task_mode` - (Optional, Int) Detection mode.

## API Reference

This action invokes the following TencentCloud APIs:

* Invoke: [CreateScanTask](https://www.tencentcloud.com/search/?wd=CreateScanTask&type=document&lang=en)

