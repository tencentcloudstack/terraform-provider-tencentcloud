---
subcategory: "Application Load Balancer(ALB)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_listener_additional_certificate_attachment"
sidebar_current: "docs-tencentcloud-resource-alb_listener_additional_certificate_attachment"
description: |-
  Provides a resource to manage an additional certificate attached to an Application Load Balancer listener.
---

# tencentcloud_alb_listener_additional_certificate_attachment

Provides a resource to manage an additional certificate attached to an Application Load Balancer listener.

## Example Usage

```hcl
resource "tencentcloud_alb_listener_additional_certificate_attachment" "example" {
  load_balancer_id = "alb-12345678"
  listener_id      = "lst-12345678"
  certificate_id   = "cert-12345678"

  timeouts {
    create = "15m"
    delete = "15m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `certificate_id` - (Required, String) Certificate ID.
* `listener_id` - (Required, String) Listener ID, in the format of lst- followed by 8 alphanumeric characters.
* `load_balancer_id` - (Required, String) CLB instance ID. The format is alb- followed by 8 alphanumeric characters.
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/delete operations.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the attachment, formatted as `load_balancer_id#listener_id#certificate_id`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [AssociateListenerAdditionalCertificates](https://www.tencentcloud.com/document/api/1311/84263)
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)
  - [DescribeListenerCertificates](https://www.tencentcloud.com/document/api/1311/84260)
  - [DescribeTargetGroupTargets](https://www.tencentcloud.com/document/api/1311/84231)
* Read: [DescribeListenerCertificates](https://www.tencentcloud.com/document/api/1311/84260)
* Delete:
  - [DescribeAsyncJobs](https://www.tencentcloud.com/document/api/1311/84253)
  - [DescribeTargetGroupTargets](https://www.tencentcloud.com/document/api/1311/84231)
  - [DisassociateListenerAdditionalCertificates](https://www.tencentcloud.com/document/api/1311/84256)

## Import

ALB listener additional certificate attachment can be imported using the composite id load_balancer_id#listener_id#certificate_id, e.g.

```
terraform import tencentcloud_alb_listener_additional_certificate_attachment.example alb-12345678#lst-12345678#cert-12345678
```

