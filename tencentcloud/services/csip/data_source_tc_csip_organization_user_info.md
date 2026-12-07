Use this data source to query the list of CSIP organization users.

Example Usage

Query all organization users

```hcl
data "tencentcloud_csip_organization_user_info" "example" {}
```

Query organization users by filter

```hcl
data "tencentcloud_csip_organization_user_info" "example" {
  member_id = ["mem-6wfo0fzks3"]
  filters = [
    {
      name          = "Appid"
      values        = ["1300448058"]
      operator_type = 7
    }
  ]
  order = "desc"
  by    = "insert_time"
}
```
