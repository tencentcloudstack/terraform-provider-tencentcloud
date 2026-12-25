Provides a resource to manage the organization auto share configuration of CSIP. Create and update both call the ModifyOrganizationAutoShareConfig API, read calls DescribeOrganizationAutoShareConfig. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

Example Usage

```hcl
resource "tencentcloud_csip_organization_auto_share_config" "example" {
  enabled       = true
  owner_app_id  = 1302114615
  account_scope = "ALL"
  module_list   = ["AKSK", "DNS", "SDL"]
}
```

Import

CSIP organization auto share config can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_organization_auto_share_config.example default
```
