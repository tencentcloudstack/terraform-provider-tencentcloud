---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_catalog"
sidebar_current: "docs-tencentcloud-resource-databuddy_catalog"
description: |-
  Provides a resource to manage a DataBuddy catalog.
---

# tencentcloud_databuddy_catalog

Provides a resource to manage a DataBuddy catalog.

## Example Usage

```hcl
resource "tencentcloud_databuddy_catalog" "example" {
  workspace_id = "17973170604763378"
  name         = "tf-example-catalog"
  type         = "TABLE"
  comment      = "catalog created by terraform"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required, String) Catalog name.
* `type` - (Required, String) Catalog type. Valid values: TABLE, MODEL, VOLUME.
* `workspace_id` - (Required, String) Workspace unique ID.
* `auto_collect_config` - (Optional, Object) Automatic metadata collection configuration, optional; only applies to CONNECTION direct-connect catalogs created by the original API, and does not participate in catalog creation logic. Behavior is distinguished by outer message presence: when not passed, the old behavior is kept and only the catalog is created without creating a collection task; when passed with valid configuration, the collection task is created after the catalog is created successfully and is fixed to run once immediately; explicitly passing {} is an invalid configuration, which does not block catalog creation and does not roll back the catalog; the catalog is retained and no collection task is created. Automatic collection results do not extend CreateCatalogRsp; the response still only returns CatalogId.
* `catalog_source` - (Optional, String) Catalog source, optional (new field in the integrated edition). Valid values refer to CatalogSourceEnum: METALAKE (professional edition) / CONNECTION (analytics edition). Defaults to METALAKE when not specified.
* `comment` - (Optional, String) Description.
* `connection_catalog_name` - (Optional, String) Catalog name or database name on the connection side. Required for three-part data sources; do not fill in for two-part data sources (such as MySQL). For MySQL-kernel three-part data sources such as Doris/StarRocks/TChouse-D, fill in the external catalog name; for PG-kernel three-part data sources such as PostgreSQL/Tencent PG/GaussDB/Hologres, fill in the databaseName; do not fill in for two-part data sources such as MySQL.
* `connection_id` - (Optional, String) Connection ID, obtained through the ListConnections API.

The `auto_collect_config` object supports the following:

* `resource_group_id` - (Required, String) Compute resource ID, required; after the catalog is persisted, it is validated by the collection orchestration, and resource availability and network are validated by the collection process.
* `trigger_config` - (Required, Object) Collection schedule configuration, required; reuses the existing MetaCollectTriggerConfig, and after the catalog is persisted, it is validated by the existing collection validation.

The `trigger_config` object of `auto_collect_config` supports the following:

* `cycle_type` - (Required, String) Cycle type, required. Valid values: ONE_TIME_CYCLE: one-time (no periodic trigger, runs once immediately at creation, CrontabExpression not filled); HOUR_CYCLE: hourly, CrontabExpression like 0 30 * * * ?; DAY_CYCLE: daily, CrontabExpression like 0 0 2 * * ?; WEEK_CYCLE: weekly, CrontabExpression like 0 0 2 ? * MON,THU; MONTH_CYCLE: monthly, CrontabExpression like 0 0 2 1,15,L * ?. Minute-level and year-level cycles are not supported; the minimum trigger interval is 1 hour.
* `config_mode` - (Optional, String) Configuration mode, optional. Only COMMON (regular, cycle configured per CycleType) is supported; defaults to COMMON when not filled. NOTE: this field may return null, indicating that no valid value can be obtained.
* `crontab_expression` - (Optional, String) Cron expression (Quartz 6 fields: second minute hour day month week), required when CycleType is not ONE_TIME_CYCLE; must be consistent with CycleType and the Minute / Hour / WeekDays / MonthDays details. NOTE: this field may return null, indicating that no valid value can be obtained.
* `end_time` - (Optional, String) Schedule effective end time (millisecond timestamp), optional, 0 means unlimited; when non-0 it must be greater than StartTime. NOTE: this field may return null, indicating that no valid value can be obtained.
* `hour` - (Optional, Int) Cycle detail - hour (0~23), optional; used for frontend display echo in DAY_CYCLE / WEEK_CYCLE / MONTH_CYCLE, must be consistent with the hour field of CrontabExpression. NOTE: this field may return null, indicating that no valid value can be obtained.
* `minute` - (Optional, Int) Cycle detail - minute (0~59), optional; used for frontend display echo in HOUR_CYCLE, must be consistent with the minute field of CrontabExpression. NOTE: this field may return null, indicating that no valid value can be obtained.
* `month_days` - (Optional, List) Cycle detail - month days, optional; used for frontend display echo in MONTH_CYCLE. Valid values 1~31, -1 means the end of the month (L in Cron), must be consistent with the day-of-month field of CrontabExpression. NOTE: this field may return null, indicating that no valid value can be obtained.
* `scheduler_time_zone` - (Optional, String) Schedule time zone (IANA time zone name), optional, e.g. Asia/Shanghai, UTC; defaults to Asia/Shanghai when not filled. NOTE: this field may return null, indicating that no valid value can be obtained.
* `start_time` - (Optional, String) Schedule effective start time (millisecond timestamp), optional, 0 means unlimited. NOTE: this field may return null, indicating that no valid value can be obtained.
* `week_days` - (Optional, List) Cycle detail - week days, optional; used for frontend display echo in WEEK_CYCLE. Valid values 1~7 (1=Monday ... 7=Sunday), must be consistent with the week field of CrontabExpression. NOTE: this field may return null, indicating that no valid value can be obtained.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateCatalog](https://www.tencentcloud.com/document/api/1332/84791)
  - [GetCatalog](https://www.tencentcloud.com/document/api/1332/84787)
* Read: [GetCatalog](https://www.tencentcloud.com/document/api/1332/84787)
* Update:
  - [GetCatalog](https://www.tencentcloud.com/document/api/1332/84787)
  - [UpdateCatalog](https://www.tencentcloud.com/document/api/1332/87096)
* Delete: [DeleteCatalog](https://www.tencentcloud.com/document/api/1332/84789)

