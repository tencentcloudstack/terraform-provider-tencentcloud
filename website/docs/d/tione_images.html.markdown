---
subcategory: "TencentCloud TI-ONE(tione)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_tione_images"
sidebar_current: "docs-tencentcloud-data_source-tione_images"
description: |-
  Use this data source to query the list of preset images of TencentCloud TI-ONE.
---

# tencentcloud_tione_images

Use this data source to query the list of preset images of TencentCloud TI-ONE.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `filters` - (Optional, List) Business filter expressions.
* `order_field` - (Optional, List) Sort fields.
* `order` - (Optional, List) Sort order for the corresponding fields.
* `ti_project_id` - (Optional, String) TI workspace ID. It must be specified when using a non-default workspace, and can be left empty when using the default workspace.

The `filters` object supports the following:

* `fuzzy` - (Optional, Bool) Whether to enable fuzzy matching.
* `name` - (Optional, String) Filter field name.
* `negative` - (Optional, Bool) Whether to enable reverse query.
* `values` - (Optional, List) Filter field values.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `key` - Attribute key. Note: this field may return null, indicating that no valid values can be obtained.
    * `name` - Runtime library name.
    * `type` - When it is 'List', the attribute value takes Values; otherwise, it takes Value. Note: this field may return null, indicating that no valid values can be obtained.
    * `value` - Attribute value. Note: this field may return null, indicating that no valid values can be obtained.
    * `values` - Attribute value list. Note: this field may return null, indicating that no valid values can be obtained.
    * `version` - Runtime library version number.
  * `applicable_module_list` - Applicable modules.
  * `chip_type_list` - Chip types.
  * `compute_lib_version` - Runtime library version.
  * `create_time` - Entry time. Format: YYYY-MM-DDThh:mm:ssZ.
  * `description` - Image description.
  * `extra_attribute_list` - Extended attributes.
  * `framework_version` - Framework version.
  * `framework` - Framework name.
  * `image_id` - Image ID.
  * `image_name` - Name of the image.
  * `image_repo` - Image repository name.
  * `image_size` - Size of the image.
  * `image_tag` - Image tag.
  * `image_type` - Image type. Valid values: TCR: TCR-type image.
  * `image_url` - Image URL address.
  * `is_latest_stable` - Whether it is the latest stable version.
  * `os` - Operating system.
  * `python_version` - Python version.
  * `runtime_lib_list` - Runtime library list.
  * `scenario` - Usage scenario.
  * `support_distributed_deploy` - Whether distributed deployment is supported.
  * `support_gpu_list` - List of supported GPUs.
  * `update_time` - Update time. Format: YYYY-MM-DDThh:mm:ssZ.
  * `version` - Image version number (internal).
* `id` - ID of the data source, a random token.
* `preset_image_list` - Image list.


