---
subcategory: "Application Load Balancer(ALB)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_load_balancer_bandwidth_package_attachment"
sidebar_current: "docs-tencentcloud-resource-alb_load_balancer_bandwidth_package_attachment"
description: |-
  Provides a resource to attach a bandwidth package to an application load balancer instance.
---

# tencentcloud_alb_load_balancer_bandwidth_package_attachment

Provides a resource to attach a bandwidth package to an application load balancer instance.

## Example Usage

```hcl
resource "tencentcloud_alb_load_balancer_bandwidth_package_attachment" "example" {
  load_balancer_id     = "alb-12345678"
  bandwidth_package_id = "bwp-12345678"

  timeouts {
    create = "15m"
    delete = "15m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `bandwidth_package_id` - (Required, String) Bandwidth package ID.
* `load_balancer_id` - (Required, String) ALB instance ID. The format is alb- followed by 8 alphanumeric characters.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/delete operations.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the attachment, formatted as `load_balancer_id#bandwidth_package_id`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [AssociateBandwidthPackageWithLoadBalancer](https://www.tencentcloud.com/document/api/1311/84237)
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)
  - [DescribeLoadBalancerDetail](https://www.tencentcloud.com/document/api/1311/84267)
  - [DescribeTargetGroupTargets](https://www.tencentcloud.com/document/api/1311/84231)
* Read: [DescribeLoadBalancerDetail](https://www.tencentcloud.com/document/api/1311/84267)
* Delete:
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)
  - [DescribeLoadBalancerDetail](https://www.tencentcloud.com/document/api/1311/84267)
  - [DescribeTargetGroupTargets](https://www.tencentcloud.com/document/api/1311/84231)
  - [DisassociateBandwidthPackageFromLoadBalancer](https://www.tencentcloud.com/document/api/1311/84236)

## Import

ALB load balancer bandwidth package attachment can be imported using the composite id `load_balancer_id#bandwidth_package_id`, e.g.

```
terraform import tencentcloud_alb_load_balancer_bandwidth_package_attachment.example alb-12345678#bwp-12345678
```

