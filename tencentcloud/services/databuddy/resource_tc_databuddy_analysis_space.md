Provides a resource to manage a DataBuddy analysis space.

Example Usage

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

Import

DataBuddy analysis space can be imported using the composite id `analysis_space_id#workspace_id`, e.g.

```
terraform import tencentcloud_databuddy_analysis_space.example analysis-space-12345#wsp-gz1un0f0
```
