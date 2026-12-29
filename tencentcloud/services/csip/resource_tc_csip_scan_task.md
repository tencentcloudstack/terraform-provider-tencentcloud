Provides a resource to create a CSIP scan task. The CSIP API set bound to this resource has no delete API for a scan task, so destroying the resource only removes it from the Terraform state.

Example Usage

```hcl
resource "tencentcloud_csip_scan_task" "example" {
  member_id    = ["mem-6wfo0fzks3"]
  task_mode    = 3
  rule_ids     = ["tc_003"]
  standard_ids = [3, 5]
}
```

Import

Csip scan task can be imported using the id, e.g.

```
terraform import tencentcloud_csip_scan_task.example csip-main-task-xxxx
```
