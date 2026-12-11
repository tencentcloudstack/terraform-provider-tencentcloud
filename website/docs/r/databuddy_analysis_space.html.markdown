---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_analysis_space"
sidebar_current: "docs-tencentcloud-resource-databuddy_analysis_space"
description: |-
  Provides a resource to manage a DataBuddy analysis space.
---

# tencentcloud_databuddy_analysis_space

Provides a resource to manage a DataBuddy analysis space.

## Example Usage

```hcl
resource "tencentcloud_databuddy_analysis_space" "example" {
  workspace_id        = "wsp-gz1un0f0"
  name                = "tf-example-analysis-space"
  description         = "analysis space created by terraform"
  example_questions   = ["show the sales trend of this month"]
  compute_resource_id = "cr-12345"
  cluster_type        = "SPARK"
  report_style        = "TRACEABLE"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required, String) Name of the analysis space, unique within the same enterprise and workspace. UTF-8 encoded, no more than 255 bytes (about 85 Chinese characters); must not contain / or \; must not contain ASCII control characters (0-31 and 127); must not be a single dot or double dots after trimming leading and trailing spaces.
* `workspace_id` - (Required, String) Workspace ID, which can be obtained from the current DataBuddy workspace context.
* `async_prepare` - (Optional, Bool) Whether to prepare data assets in the background, default false. When true, the request only performs parameter validation and returns immediately with PREPARING status; resource validation, writing and knowledge base synchronization complete in the background. Not passed keeps the synchronous behavior. Changing this attribute recreates the resource.
* `avatar` - (Optional, String) User avatar. NOTE: this field may return null, indicating that no valid value can be obtained.
* `cluster_type` - (Optional, String) Compute resource type label, SPARK/DORIS, obtained through the listComputeResources API.
* `compute_resource_id` - (Optional, String) Compute resource id, obtained through the listComputeResources API.
* `description` - (Optional, String) Description of the analysis space, which may be an empty string.
* `example_questions` - (Optional, List) List of example questions, up to 20 items, each no more than 500 characters. Updates use full-coverage semantics: the whole list must be passed back, and an empty list clears all questions.
* `homepage_image` - (Optional, String) Homepage image URL of the embedded page. An empty string means not set. NOTE: this field may return null, indicating that no valid value can be obtained.
* `report_style` - (Optional, String) Analysis report preference: TRACEABLE=analysis tracing, PRESENTATION=report and share. When not passed, the current tenant default rule applies.
* `resources` - (Optional, List) List of resources bound at creation, no more than 30 items. Supports TABLE (data table), SEMANTIC_MODEL (semantic model), ENTITY (entity) and LOGICAL_VIEW (logical view). Changing this attribute recreates the resource.
* `show_sql` - (Optional, Int) Whether to display SQL: 1=display, 0=hide, default 1. NOTE: this field may return null, indicating that no valid value can be obtained. The create API does not accept this field: a value configured at creation is applied through UpdateAnalysisSpace right after the space is created.
* `space_type` - (Optional, Int) Type of the analysis space: 1=normal space (default), 2=temporary analysis space (one-off DataBuddy sessions and other temporary scenarios). Changing this attribute recreates the resource.
* `welcome_message` - (Optional, String) Homepage welcome message of the embedded page. An empty string means not set (not displayed). Suggested length is no more than 30 characters. NOTE: this field may return null, indicating that no valid value can be obtained.

The `resources` object supports the following:

* `resource_id` - (Required, String) Stable unique resource identifier. For TABLE it is the catalog.schema.table three-part full name; for SEMANTIC_MODEL it is the semantic model ID string; for ENTITY it is the entity name, e.g. order_entity; for LOGICAL_VIEW it is the int64 string form of the logical view ID.
* `resource_type` - (Required, String) Resource type: TABLE= data table; SEMANTIC_MODEL= semantic model; ENTITY= entity; LOGICAL_VIEW= logical view. Other values return InvalidParameter.InvalidParameter.
* `catalog_source` - (Optional, String) Catalog source: METALAKE (professional edition tclake) / CONNECTION (analytics edition Linked Catalog) / SETATS (Setats metadata).
* `connection_id` - (Optional, String) Data source id for direct-connect TABLE data; empty for non direct-connect TABLE.
* `is_external` - (Optional, Bool) Whether the data is external (federated/direct-connect), for tables only.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateAnalysisSpace](https://www.tencentcloud.com/document/api/1332/87128)
  - [GetAnalysisSpace](https://www.tencentcloud.com/document/api/1332/87124)
  - [UpdateAnalysisSpace](https://www.tencentcloud.com/document/api/1332/87134)
* Read: [GetAnalysisSpace](https://www.tencentcloud.com/document/api/1332/87124)
* Update:
  - [GetAnalysisSpace](https://www.tencentcloud.com/document/api/1332/87124)
  - [UpdateAnalysisSpace](https://www.tencentcloud.com/document/api/1332/87134)
* Delete: [DeleteAnalysisSpace](https://www.tencentcloud.com/document/api/1332/87126)

## Import

DataBuddy analysis space can be imported using the composite id `analysis_space_id#workspace_id`, e.g.

```
terraform import tencentcloud_databuddy_analysis_space.example analysis-space-12345#wsp-gz1un0f0
```

