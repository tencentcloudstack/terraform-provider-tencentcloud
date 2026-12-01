---
subcategory: "Anti-DDoS(antiddos)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_antiddos_protection_resource"
sidebar_current: "docs-tencentcloud-resource-antiddos_protection_resource"
description: |-
  Provides a resource to manage the protection resource of an Anti-DDoS protection instance.
---

# tencentcloud_antiddos_protection_resource

Provides a resource to manage the protection resource of an Anti-DDoS protection instance.

## Example Usage

```hcl
resource "tencentcloud_antiddos_protection_resource" "example" {
  protection_id     = "bgp-00000001"
  resource          = "qcs::cvm:ap-guangzhou:uin/100000000001:instance/ins-12345"
  conflict_strategy = "REJECT"
}
```

## Argument Reference

The following arguments are supported:

* `protection_id` - (Required, String) ID of the protection instance.
* `resource` - (Required, String) Protection resource, which must use the six-part resource format. The formats are as follows: Cloud Virtual Machine: `qcs::cvm:${region}:uin/${uin}:instance/${InstanceId}`; Lighthouse instance: `qcs::lighthouse:${region}:uin/${uin}:instance/${InstanceId}`; Load balancer: `qcs::clb:${region}:uin/${uin}:clb/${LoadBalancerId}`; Elastic IP: `qcs::cvm:${region}:uin/${uin}:eip/${AddressId}`; Web Application Firewall: `qcs::waf:${region}:uin/${uin}:waf/${InstanceId}`; EdgeOne domain: `qcs::teo::uin/${uin}:zone/${ZoneId}/Domain/${Domain}`; EdgeOne Layer-4 proxy: `qcs::teo::uin/${uin}:zone/${ZoneId}/L4Proxy/${InstanceId}`.
* `conflict_strategy` - (Optional, String) Conflict strategy. Valid values: `REJECT` (reject this operation if any protection resource already belongs to another protection instance) and `FORCE` (force adding a protection resource that already belongs to another protection instance to the current instance). Default value: `REJECT`.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the protection resource, formatted as `protection_id#resource`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [DescribeProtectionResources](https://www.tencentcloud.com/document/api/1213/86647)
  - [ModifyProtectionResource](https://www.tencentcloud.com/document/api/1213/86645)
* Read: [DescribeProtectionResources](https://www.tencentcloud.com/document/api/1213/86647)
* Update:
  - [DescribeSandboxInstances](https://www.tencentcloud.com/search/?wd=DescribeSandboxInstances&type=document&lang=en)
  - [UpdateSandboxInstance](https://www.tencentcloud.com/search/?wd=UpdateSandboxInstance&type=document&lang=en)
* Delete: [ModifyProtectionResource](https://www.tencentcloud.com/document/api/1213/86645)

## Import

Anti-DDoS protection resource can be imported using the composite id protection_id#resource, e.g.

```
terraform import tencentcloud_antiddos_protection_resource.example bgp-00000001#qcs::cvm:ap-guangzhou:uin/100000000001:instance/ins-12345
```

