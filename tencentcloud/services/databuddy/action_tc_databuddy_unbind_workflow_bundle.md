Provides an action to unbind a workflow bundle via the UnbindWorkflowBundle API. This is a one-time operation; no cloud-side state is persisted after the action completes.

~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.

Example Usage

```hcl
action "tencentcloud_databuddy_unbind_workflow_bundle" "example" {
  config {
    workspace_id = "wsp-gz1un0f0"
    workflow_id  = "wf-12345"
  }
}
```
