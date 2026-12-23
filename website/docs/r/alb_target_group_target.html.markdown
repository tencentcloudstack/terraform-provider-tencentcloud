---
subcategory: "Application Load Balancer(ALB)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_target_group_target"
sidebar_current: "docs-tencentcloud-resource-alb_target_group_target"
description: |-
  Provides a resource to manage a backend service bound to an ALB target group.
---

# tencentcloud_alb_target_group_target

Provides a resource to manage a backend service bound to an ALB target group.

## Example Usage

```hcl
resource "tencentcloud_alb_target_group_target" "example" {
  target_group_id = "lbtg-0zrnc9qa"
  target_ip       = "10.0.1.10"
  port            = 80
  weight          = 10

  timeouts {
    create = "15m"
    update = "15m"
    delete = "15m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `port` - (Required, Int) Port used by the real server. Value range: **1-65535**. >When the **targetType** value of the target group is **Instance**, this parameter is required.
* `target_group_id` - (Required, String) Target group ID. The format is `lbtg-` followed by 8 alphanumeric characters.
* `target_ip` - (Required, String) Backend service IP. At least one of **TargetIp** and **TargetId** is required. - When the server group is of the **Instance** type, this parameter is the primary or secondary private IP of **Eni**.
* `timeouts` - (Optional, Object) The `timeouts` block.
* `weight` - (Optional, Int) Weight of the backend service. Value range: **0-100**. Default value: **10**. If the weight is set to **0**, no request will be forwarded to this backend service.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource. The value is formatted as `<target_group_id>#<target_ip>#<port>`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [AddTargetsToTargetGroup](https://www.tencentcloud.com/document/api/1311/84234)
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)
  - [DescribeTargetGroupTargets](https://www.tencentcloud.com/document/api/1311/84231)
* Update:
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)
  - [DescribeTargetGroupTargets](https://www.tencentcloud.com/document/api/1311/84231)
  - [ModifyTargetsInTargetGroup](https://www.tencentcloud.com/document/api/1311/84227)
* Delete:
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)
  - [DescribeTargetGroupTargets](https://www.tencentcloud.com/document/api/1311/84231)
  - [RemoveTargetsFromTargetGroup](https://www.tencentcloud.com/document/api/1311/84226)

## Import

ALB target group target can be imported using the composite id target_group_id#target_ip#port, e.g.

```
terraform import tencentcloud_alb_target_group_target.example lbtg-0zrnc9qa#10.0.1.10#80
```

