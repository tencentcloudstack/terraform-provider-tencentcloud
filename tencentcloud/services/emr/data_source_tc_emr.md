Provides an available EMR for the user.

The EMR data source fetch proper EMR from user's EMR pool.

Example Usage

```hcl
data "tencentcloud_emr" "example" {
  display_strategy = "clusterList"
  instance_ids     = ["emr-rnzqrleq", "emr-3dn6ylu0"]
  project_id       = -1
  order_field      = "addTime"
  asc              = 0
}
```
