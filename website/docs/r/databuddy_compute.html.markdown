---
subcategory: "DataBuddy(databuddy)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_databuddy_compute"
sidebar_current: "docs-tencentcloud-resource-databuddy_compute"
description: |-
  Provides a resource to manage a DataBuddy compute resource.
---

# tencentcloud_databuddy_compute

Provides a resource to manage a DataBuddy compute resource.

## Example Usage

```hcl
resource "tencentcloud_databuddy_compute" "example" {
  workspace_id  = "17973170604763378"
  resource_name = "tf-example-compute"
  resource_type = 3
  bill_type     = "postpaid"
  config = {
    cluster_type = "SPARK"
    max_cu       = 16
    min_cu       = 1
    subnet_id    = "subnet-12345678"
    vpc_id       = "vpc-12345678"
    zone         = "ap-guangzhou-3"
  }
  description    = "compute resource created by terraform"
  engine_version = "Standard-S 1.1"
}
```

## Argument Reference

The following arguments are supported:

* `resource_name` - (Required, String) Name of the compute resource. It can contain letters, digits and underscores, with a maximum length of 128 characters.
* `resource_type` - (Required, Int) Type of the compute resource. It is required and has no default value, so one of the following values must be specified explicitly. Valid values: 1 (platform cluster, CPU only, used for data ingestion and does not support cluster types), 2 (job cluster, batch job execution), 3 (interactive cluster, ad hoc analysis, supports engine kernels such as Spark/Doris, and the kernel is specified by Config.ClusterType), 4 (real-time cluster, Flink real-time tasks). To create a cluster with an engine kernel such as Spark, pass 3 together with the Config.ClusterType field.
* `workspace_id` - (Required, String) Workspace ID.
* `bill_type` - (Optional, String) Billing mode. Valid values: postpaid (pay-as-you-go, the default) and prepaid (monthly subscription). Rules: when set to prepaid, PayInfo must be passed together (TimeSpan takes a value from 1 to 120); when set to postpaid, PayInfo should not be passed; when omitted, postpaid is used by default.
* `config` - (Optional, Object) Configuration information of the compute resource.
* `create_type` - (Optional, Int) Creation mode of the resource. It is optional and defaults to 0 when omitted. Valid values: 0 (unspecified), 1 (create only, the cluster does not start automatically after creation), 2 (create and start, the cluster starts automatically after creation). Values 0 and 1 behave the same, both creating the cluster only; when ResourceType=2 (job cluster), the backend forces 2 and this parameter does not take effect.
* `description` - (Optional, String) Description of the compute resource. It is optional, with a maximum length of 300 characters.
* `engine_id` - (Optional, String) Engine ID. It only needs to be passed in the prepaid (BillType=prepaid) scenario: for a Ray cluster, pass the engine ID pre-created on the DLC purchase page; for a TCHouse-D (ClusterType=DORIS) cluster, pass the cluster ID pre-generated on the TCHouse-D purchase page. It is not required in the postpaid scenario, where the platform creates the engine automatically.
* `engine_version` - (Optional, String) Engine image version. It is optional and corresponds to an engine image ID, such as "Standard-S 1.1" or "Ai-Universal". When omitted, the latest version is used by default; when passed, it must exist in the configured image list, otherwise an error is reported.
* `pay_info` - (Optional, Object) Payment information. It is required only when BillType=prepaid (monthly subscription) and should not be passed when postpaid. TimeSpan: purchase duration, required, 1 to 120; TimeUnit: duration unit, m for months (default) and y for years; AutoRenew: renewal mode, 0 for manual renewal (default), 1 for automatic renewal, 2 for explicit non-renewal.

The `config` object supports the following:

* `auto_start_stop` - (Optional, Bool) Whether to enable auto start/stop (default true).
* `auto_stop_seconds` - (Optional, Int) Automatic stop time in seconds. It takes effect after AutoStartStop is enabled; when the cluster is idle longer than this duration it is suspended automatically. It is converted by minutes when passed to the engine.
* `bound_compute_resource_id` - (Optional, String) ID of the bound compute resource (the canonical name replacing the deprecated BoundResourceId). An empty value means no resource is bound, and it is written with the same value as BoundResourceId.
* `bound_resource_id` - (Optional, String) ID of the bound compute resource.
* `cluster_type` - (Optional, String) Cluster type (engine kernel type). It takes effect only in scenarios that support cluster types, such as ResourceType=3 (interactive cluster). Valid values: SPARK (Spark cluster, the default), RAY (Ray cluster, DLC Serverless Ray), Flink (Flink real-time cluster), DORIS (Doris cluster, TCHouse-D). When omitted, SPARK is used by default; platform clusters (ResourceType=1) do not support this parameter, and the cluster type is displayed as empty in the list.
* `compute_type` - (Optional, Int) Compute type. Valid values: 1 for CPU (default) and 2 for GPU; when set to 2, InstanceType and InstanceCount must be passed together.
* `ext` - (Optional, String) Extended information (JSON string).
* `instance_count` - (Optional, Int) Number of GPU machines. Value range: [1, 50].
* `instance_type` - (Optional, String) GPU machine specification, such as GN10X.2XLARGE40.
* `max_concurrency` - (Optional, Int) Maximum concurrency per instance for the data analysis type. It is optional, with a minimum of 1, a maximum of 512, a step of 1 and a default of 32.
* `max_cu` - (Optional, Int) Maximum number of CUs. It is optional only for data ingestion and data computing types; the minimum is 1, the maximum is 256 and the step is 1, and max_cu >= min_cu is required.
* `max_instances` - (Optional, Int) Number of instances for the data analysis type. It is optional, with a minimum of 1, a maximum of 200 and a step of 1.
* `min_cu` - (Optional, Int) Minimum number of CUs. It is optional only for data ingestion and data computing types, with a minimum of 1, a maximum of 256 and a step of 1.
* `min_instances` - (Optional, Int) Minimum number of instances for an interactive cluster.
* `ml_enabled` - (Optional, Bool) Whether machine learning is supported: true for supported and false for not supported (default false).
* `single_instance_quota` - (Optional, Int) Single instance quota in CU for the data analysis type. It is optional, with a minimum of 1, a maximum of 256 and a step of 1.
* `spec_snapshot` - (Optional, String) Specification snapshot (JSON string).
* `spec` - (Optional, String) Specification identifier.
* `subnet_id` - (Optional, String) Subnet ID.
* `vpc_id` - (Optional, String) VPC ID.
* `zone` - (Optional, String) Availability zone.

The `pay_info` object supports the following:

* `auto_renew` - (Optional, Int) Auto-renewal. Valid values: 0 for manual renewal (default), 1 for automatic renewal and 2 for explicit non-renewal; postpaid resources need no renewal and this value is fixed to 0.
* `time_span` - (Optional, Int) Purchase or renewal duration. It is required for monthly subscription, with a minimum of 1 and a maximum of 120.
* `time_unit` - (Optional, String) Duration unit. Valid values: m for months (default) and y for years; monthly subscription of a real-time cluster accepts only m or y.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `compute_resource_id` - Compute resource ID. It can be obtained through the ListComputes API (the returned field is Items[].BasicInfo.ResourceId). It replaces the deprecated ResourceId. During the transition period, at least one of ComputeResourceId and ResourceId must be passed. If both are passed, they must be consistent.
* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateCompute](https://www.tencentcloud.com/search/?wd=CreateCompute&type=document&lang=en)
  - [GetCompute](https://www.tencentcloud.com/search/?wd=GetCompute&type=document&lang=en)
* Read: [GetCompute](https://www.tencentcloud.com/search/?wd=GetCompute&type=document&lang=en)
* Update:
  - [GetCompute](https://www.tencentcloud.com/search/?wd=GetCompute&type=document&lang=en)
  - [UpdateCompute](https://www.tencentcloud.com/search/?wd=UpdateCompute&type=document&lang=en)
* Delete: [DeleteCompute](https://www.tencentcloud.com/document/api/1332/87091)

## Import

DataBuddy compute resource can be imported using the composite id workspace_id#compute_resource_id, e.g.

```
terraform import tencentcloud_databuddy_compute.example 17973170604763378#compute-12345
```

