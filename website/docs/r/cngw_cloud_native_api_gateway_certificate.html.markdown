---
subcategory: "Cloud Native API Gateway(cngw)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cngw_cloud_native_api_gateway_certificate"
sidebar_current: "docs-tencentcloud-resource-cngw_cloud_native_api_gateway_certificate"
description: |-
  Provides a resource to manage a CNGW cloud native API gateway certificate.
---

# tencentcloud_cngw_cloud_native_api_gateway_certificate

Provides a resource to manage a CNGW cloud native API gateway certificate.

## Example Usage

```hcl
resource "tencentcloud_cngw_cloud_native_api_gateway_certificate" "example" {
  gateway_id   = "gateway-12345678"
  cert_id      = "cert-12345678"
  bind_domains = ["example.com"]
  name         = "tf-example"
  cert_type    = "SVR"
  cert_usage   = "SERVER"
}
```

## Argument Reference

The following arguments are supported:

* `cert_id` - (Required, String) SSL platform certificate ID.
* `gateway_id` - (Required, String) Gateway ID.
* `bind_domains` - (Optional, Set) Bound domains. The cloud returns the domains as an unordered list, so the attribute is a set.
* `cert_source` - (Optional, String) Certificate source type. Valid values: `ssl`: SSL platform certificate (default), CertId must also be provided; `native`: custom certificate, Key and Crt must also be provided.
* `cert_type` - (Optional, String) Certificate type. Valid values: `SVR`: server certificate; `CA`: CA certificate.
* `cert_usage` - (Optional, String) Certificate usage. Valid values: `SERVER`: used as a server certificate; `CLIENT`: used as a client certificate. Default: SERVER.
* `crt` - (Optional, String) Certificate PEM content (deprecated, manage the certificate through the SSL platform with CertId instead).
* `key` - (Optional, String) Certificate private key (deprecated, manage the certificate through the SSL platform with CertId instead).
* `name` - (Optional, String) Certificate name.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource, in the format of `gateway_id#id`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateCloudNativeAPIGatewayCertificate](https://www.tencentcloud.com/search/?wd=CreateCloudNativeAPIGatewayCertificate&type=document&lang=en)
  - [DescribeCloudNativeAPIGatewayCertificateDetails](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGatewayCertificateDetails&type=document&lang=en)
  - [ModifyCloudNativeAPIGatewayCertificate](https://www.tencentcloud.com/search/?wd=ModifyCloudNativeAPIGatewayCertificate&type=document&lang=en)
* Read: [DescribeCloudNativeAPIGatewayCertificateDetails](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGatewayCertificateDetails&type=document&lang=en)
* Update:
  - [DescribeCloudNativeAPIGatewayCertificateDetails](https://www.tencentcloud.com/search/?wd=DescribeCloudNativeAPIGatewayCertificateDetails&type=document&lang=en)
  - [ModifyCloudNativeAPIGatewayCertificate](https://www.tencentcloud.com/search/?wd=ModifyCloudNativeAPIGatewayCertificate&type=document&lang=en)
* Delete: [DeleteCloudNativeAPIGatewayCertificate](https://www.tencentcloud.com/search/?wd=DeleteCloudNativeAPIGatewayCertificate&type=document&lang=en)

## Import

CNGW cloud native API gateway certificate can be imported using the composite id `gateway_id#id`, e.g.

```
terraform import tencentcloud_cngw_cloud_native_api_gateway_certificate.example gateway-12345678#cert-12345678
```

