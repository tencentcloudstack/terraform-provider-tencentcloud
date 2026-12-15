Provides a resource to manage a DataBuddy analysis space.

Example Usage

```hcl
resource "tencentcloud_databuddy_analysis_space" "example" {
  workspace_id = "17973170604763378"
  name         = "tf-example"
  description  = "analysis space created by terraform"
  example_questions = [
    "What data is available and what analyses can be performed?",
    "Look up key business indicator data",
    "Create a weekly data report including key indicator changes, year-over-year and month-over-month comparisons, and key conclusions",
    "Check if any indicators have shown abnormal fluctuations recently; if so, perform attribution analysis to identify the root cause",
    "Build a dashboard based on key business indicators",
    "Forecast the trend of key indicators for the next 14 days based on historical data",
    "Analyze the correlation between key indicators and determine if there is a causal relationship",
  ]
  space_type   = 1
  avatar       = "https://cloudcache.tencent-cloud.com/qcloud/ui/static/We_Data/228115a9-63f3-4022-80a4-fbf4dd797447.png"
  report_style = "PRESENTATION"
}
```

Import

DataBuddy analysis space can be imported using the composite id `workspace_id#analysis_space_id`, e.g.

```
terraform import tencentcloud_databuddy_analysis_space.example 17973170604763378#920697039512612864
```
