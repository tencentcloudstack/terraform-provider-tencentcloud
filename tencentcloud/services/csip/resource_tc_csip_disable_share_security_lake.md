Provides a resource to manage the CSIP security lake share configuration. Create and update both call the ModifyEnableShareSecurityLake API, read calls DescribeUserSecurityLakeInfoList. Destroying this resource only removes it from state; the cloud-side configuration stays as it is.

Example Usage

```hcl
resource "tencentcloud_csip_disable_share_security_lake" "example" {
  member_id          = ["mem-12345678"]
  shared_app_id_list = [1234567890]
}
```

Import

Csip disable share security lake can be imported using any non-empty id, e.g.

```
terraform import tencentcloud_csip_disable_share_security_lake.example default
```
