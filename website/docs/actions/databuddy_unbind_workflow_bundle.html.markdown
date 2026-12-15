---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_unbind_workflow_bundle"
sidebar_current: "docs-tencentcloud-action-databuddy_unbind_workflow_bundle"
description: |-
  Provides an action to unbind a workflow bundle via the UnbindWorkflowBundle API. This is a one-time operation; no cloud-side state is persisted after the action completes.
---

# tencentcloud_databuddy_unbind_workflow_bundle

Provides an action to unbind a workflow bundle via the UnbindWorkflowBundle API. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

## Example Usage

```hcl
action "tencentcloud_databuddy_unbind_workflow_bundle" "example" {
  config {
    workspace_id = "wsp-gz1un0f0"
    workflow_id  = "wf-12345"
  }
}
```

## Argument Reference

The following arguments are supported:

* `workflow_id` - (Required, String) Workflow ID, which can be obtained via ListWorkflows. This field is required.
* `workspace_id` - (Required, String) Workspace ID, which can be obtained via ListWorkspaces. This field is required.

## API Reference

This action invokes the following TencentCloud APIs:

* Invoke: [UnbindWorkflowBundle](https://www.tencentcloud.com/document/api/1332/84748)

