---
subcategory: "Web Application Firewall(WAF)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_waf_clb_instance"
sidebar_current: "docs-tencentcloud-resource-waf_clb_instance"
description: |-
  Provides a resource to create a waf clb instance
---

# tencentcloud_waf_clb_instance

Provides a resource to create a waf clb instance

~> **NOTE:** Region only supports `ap-guangzhou` and `ap-seoul`.

## Example Usage

### Create a basic waf premium clb instance

```hcl
resource "tencentcloud_waf_clb_instance" "example" {
  goods_category = "premium_clb"
  instance_name  = "tf-example-clb-waf"
}
```

### Create a complete waf ultimate_clb instance

```hcl
resource "tencentcloud_waf_clb_instance" "example" {
  goods_category  = "ultimate_clb"
  instance_name   = "tf-example-clb-waf"
  time_span       = 1
  time_unit       = "m"
  auto_renew_flag = 1
  elastic_mode    = 1
  bot_management  = 1
  api_security    = 1
}
```

### Set waf ultimate_clb instance qps limit

```hcl
resource "tencentcloud_waf_clb_instance" "example" {
  goods_category  = "ultimate_clb"
  instance_name   = "tf-example-clb-waf"
  time_span       = 1
  time_unit       = "m"
  auto_renew_flag = 1
  elastic_mode    = 1
  qps_limit       = 200000
  bot_management  = 1
  api_security    = 1
}
```

### Create a waf premium clb instance with billing detail labels

```hcl
resource "tencentcloud_waf_clb_instance" "example" {
  goods_category = "premium_clb"
  instance_name  = "tf-example-clb-waf"
  label_types = [
    "sv_wsm_waf_package_premium_clb",
    "sv_wsm_waf_domain_clb",
  ]
}
```

## Argument Reference

The following arguments are supported:

* `goods_category` - (Required, String) Billing order parameters. support: premium_clb, enterprise_clb, ultimate_clb.
* `api_security` - (Optional, Int) Whether to purchase API Security, 1: yes, 0: no. Default is 0.
* `auto_renew_flag` - (Optional, Int) Auto renew flag, 1: enable, 0: disable.
* `bot_management` - (Optional, Int) Whether to purchase Bot management, 1: yes, 0: no. Default is 0.
* `elastic_mode` - (Optional, Int) Is elastic billing enabled, 1: enable, 0: disable.
* `instance_name` - (Optional, String) Waf instance name.
* `label_types` - (Optional, List: [`String`]) Billing detail label array. If not set, it is derived from `goods_category`. support: sv_wsm_waf_package_premium_clb, sv_wsm_waf_package_enterprise_clb, sv_wsm_waf_package_ultimate_clb, sv_wsm_waf_package_premium_clb_intl, sv_wsm_waf_package_enterprise_clb_intl, sv_wsm_waf_package_ultimate_clb_intl, sv_wsm_waf_qps_ep_clb, sv_wsm_waf_domain_clb.
* `qps_limit` - (Optional, Int) QPS Limit, Minimum setting 10000. Only `elastic_mode` is 1, can be set.
* `time_span` - (Optional, Int) Time interval.
* `time_unit` - (Optional, String) Time unit, support d, m, y. d: day, m: month, y: year.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `begin_time` - waf instance start time.
* `edition` - waf instance edition, clb or saas.
* `instance_id` - waf instance id.
* `status` - waf instance status.
* `valid_time` - waf instance valid time.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [GenerateDealsAndPayNew](https://www.tencentcloud.com/document/api/627/64577)
  - [ModifyInstanceQpsLimit](https://www.tencentcloud.com/document/api/627/64762)
  - [SwitchElasticMode](https://www.tencentcloud.com/document/api/627/64756)
* Read: [DescribeInstances](https://www.tencentcloud.com/document/api/627/64766)
* Update:
  - [ModifyInstanceName](https://www.tencentcloud.com/document/api/627/64763)
  - [ModifyInstanceQpsLimit](https://www.tencentcloud.com/document/api/627/64762)
  - [ModifyInstanceRenewFlag](https://www.tencentcloud.com/document/api/627/64761)
  - [SwitchElasticMode](https://www.tencentcloud.com/document/api/627/64756)

