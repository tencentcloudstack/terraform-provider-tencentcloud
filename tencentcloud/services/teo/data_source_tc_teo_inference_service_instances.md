Use this data source to query the list of TEO inference service instances.

Example Usage

```hcl
data "tencentcloud_teo_inference_service_instances" "example" {
  zone_id    = "zone-3qcox8or8ccl"
  service_id = "svc-12345"
  filters = [
    {
      name   = "Status"
      values = ["Running"]
    },
  ]
  sort_by    = "CreateTime"
  sort_order = "Desc"
}
```
