Use this data source to query the list of preset images of TencentCloud TI-ONE.

Example Usage

```hcl
data "tencentcloud_tione_images" "example" {
  ti_project_id = "0"
  filters = [
    {
      name     = "ImageName"
      values   = ["tf-test-image"]
      negative = false
      fuzzy    = false
    },
  ]
  order_field = ["ImageRepo"]
  order       = ["DESC"]
}
```
