Provides a resource to manage a TEO log store.

Example Usage

```hcl
resource "tencentcloud_teo_log_store" "example" {
  zone_id        = "zone-3qcox8or8ccl"
  log_type       = "l7-access-logs"
  area           = "mainland"
  retention_days = 31
}
```

Import

TEO log store can be imported using the id, e.g.

```
terraform import tencentcloud_teo_log_store.example 06b54125-f624-421c-b577-dcf12fa077f8
```
