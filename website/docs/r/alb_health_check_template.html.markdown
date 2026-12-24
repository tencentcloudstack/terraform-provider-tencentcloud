---
subcategory: "Application Load Balancer(ALB)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_alb_health_check_template"
sidebar_current: "docs-tencentcloud-resource-alb_health_check_template"
description: |-
  Provides a resource to manage an ALB health check template.
---

# tencentcloud_alb_health_check_template

Provides a resource to manage an ALB health check template.

## Example Usage

```hcl
resource "tencentcloud_alb_health_check_template" "example" {
  health_check_template_name       = "tf-example-hct"
  health_check_protocol            = "HTTP"
  health_check_port                = 80
  health_check_interval            = 5
  health_check_timeout             = 2
  health_check_healthy_threshold   = 3
  health_check_unhealthy_threshold = 3
  health_check_method              = "GET"
  health_check_path                = "/health"
  health_check_host                = "example.com"
  health_check_http_version        = "HTTP1.1"
  health_check_codes               = ["http_2xx"]
  tags = [
    {
      tag_key   = "createdBy"
      tag_value = "terraform"
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `health_check_codes` - (Optional, Set) Health check status code. Value: - When the health check protocol is **HTTP/HTTPS**: - **http_1xx** - **http_2xx** (default value) - **http_3xx** - **http_4xx** - **http_5xx** - When the health check protocol is **GRPC/GRPCS**: the default value is **12**, the value range is **0-99**, and the input value can be a numerical value, multiple values, a range, or a composite, for example: - **"20"** - **"0-99"**.
* `health_check_healthy_threshold` - (Optional, Int) Threshold for determining backend service health. After the health check succeeds consecutively for this number of times, the backend service status changes from **unhealthy** to **healthy**. Value range: **2**-**10**. Default value: **2**.
* `health_check_host` - (Optional, String) Health check domain name. Use 1-255 lowercase letters, digits, hyphens, or periods. This field applies to **HTTP**, **HTTPS**, **GRPC**, and **GRPCS**. When creating a template with the default **HTTP** protocol, set `health_check_host` explicitly. Otherwise, the API returns `MissingParameter` for `HealthCheckHost`.
* `health_check_http_version` - (Optional, String) HTTP version for health check. Value: - **HTTP1.1** (default) - **HTTP1.0** > This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP** or **HTTPS**.
* `health_check_interval` - (Optional, Int) The interval of health check. Unit: second. Value range: **2**-**300**. Default value: **5**.
* `health_check_method` - (Optional, String) Health check method. Valid values: - **GET** - **HEAD** (default value) > This parameter takes effect only when **HealthCheckProtocol** is set to **HTTP** or **HTTPS**.
* `health_check_path` - (Optional, String) Forwarding rule path for health check. Length: **1-80** characters. Only can use letters, numbers, characters `-/.%?#&=` as well as extended characters `_;~!()*[]@$^:',+`. The URL must start with a forward slash (/). > The forwarding rule path parameter takes effect only when **HealthCheckProtocol** is **HTTP/HTTPS/GRPC/GRPCS**.
* `health_check_port` - (Optional, Int) Health check access to the backend server port. Value range: **0-65535**. Default value: **0**, which means the backend server port.
* `health_check_protocol` - (Optional, String) Health check protocol. Valid values: - **HTTP** (default): Check whether the server application is healthy by sending HEAD or GET requests to simulate browser access requests. - **HTTPS**: Check whether the server application is healthy by sending HEAD or GET requests to simulate browser access requests. (Data encryption, more secure compared with HTTP.) - **TCP**: Detect whether the server port is alive by sending SYN handshake messages. - **GRPC**: Check whether the server application is healthy by sending a POST or GET request. - **GRPCS**: Check whether the server application is healthy by sending a POST or GET request.
* `health_check_template_name` - (Optional, String) Health check template name. It must be 1-255 characters long and can contain digits, upper- and lower-case letters, Chinese characters, half-width periods (.), underscores (_), and dashes (-).
* `health_check_timeout` - (Optional, Int) timeout period for the health check. Unit: seconds. Valid values: **2**-**60**. Default value: **2**.
* `health_check_unhealthy_threshold` - (Optional, Int) Threshold for determining an unhealthy backend service. The backend service status changes from healthy to unhealthy after the health check fails consecutively for this number of times. Value range: **2**-**10**. Default value: **2**.
* `tags` - (Optional, Set) Tag.

The `tags` object supports the following:

* `tag_key` - (Required, String) Tag key.
* `tag_value` - (Required, String) Tag value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateHealthCheckTemplate](https://www.tencentcloud.com/document/api/1311/84272)
  - [DescribeHealthCheckTemplates](https://www.tencentcloud.com/document/api/1311/84270)
* Read: [DescribeHealthCheckTemplates](https://www.tencentcloud.com/document/api/1311/84270)
* Update:
  - [DescribeHealthCheckTemplates](https://www.tencentcloud.com/document/api/1311/84270)
  - [ModifyHealthCheckTemplate](https://www.tencentcloud.com/document/api/1311/84269)
* Delete: [DeleteHealthCheckTemplates](https://www.tencentcloud.com/document/api/1311/84271)

## Import

ALB health check template can be imported using the id, e.g.

```
terraform import tencentcloud_alb_health_check_template.example hct-12345678
```

