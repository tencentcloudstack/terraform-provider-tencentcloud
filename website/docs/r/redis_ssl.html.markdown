---
subcategory: "TencentDB for Redis(crs)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_redis_ssl"
sidebar_current: "docs-tencentcloud-resource-redis_ssl"
description: |-
  Provides a resource to create a redis ssl
---

# tencentcloud_redis_ssl

Provides a resource to create a redis ssl

## Example Usage

```hcl
data "tencentcloud_redis_zone_config" "zone" {
  type_id = 7
  region  = "ap-guangzhou"
}

resource "tencentcloud_vpc" "vpc" {
  cidr_block = "10.0.0.0/16"
  name       = "tf_redis_vpc"
}

resource "tencentcloud_subnet" "subnet" {
  vpc_id            = tencentcloud_vpc.vpc.id
  availability_zone = data.tencentcloud_redis_zone_config.zone.list[2].zone
  name              = "tf_redis_subnet"
  cidr_block        = "10.0.1.0/24"
}

resource "tencentcloud_security_group" "security_group" {
  name = "tf-redis-sg"
}

resource "tencentcloud_security_group_rule_set" "example" {
  security_group_id = tencentcloud_security_group.security_group.id

  ingress {
    action     = "ACCEPT"
    cidr_block = "192.168.1.0/24"
    protocol   = "TCP"
    port       = "80"
  }

  ingress {
    action     = "DROP"
    cidr_block = "8.8.8.8"
    protocol   = "UDP"
    port       = "80,90"
  }

  ingress {
    action     = "DROP"
    cidr_block = "0.0.0.0/0"
    protocol   = "TCP"
    port       = "80-90"
  }

  egress {
    action     = "ACCEPT"
    cidr_block = "192.168.0.0/16"
    protocol   = "TCP"
    port       = "ALL"
  }

  egress {
    action     = "ACCEPT"
    cidr_block = "10.0.0.0/8"
    protocol   = "ICMP"
    port       = "ALL"
  }

  egress {
    action     = "DROP"
    cidr_block = "0.0.0.0/0"
    protocol   = "ALL"
    port       = "ALL"
  }
}

resource "tencentcloud_redis_instance" "example" {
  availability_zone  = data.tencentcloud_redis_zone_config.zone.list[2].zone
  type_id            = data.tencentcloud_redis_zone_config.zone.list[2].type_id
  password           = "Password@123"
  mem_size           = 8192
  redis_shard_num    = data.tencentcloud_redis_zone_config.zone.list[2].redis_shard_nums[0]
  redis_replicas_num = data.tencentcloud_redis_zone_config.zone.list[2].redis_replicas_nums[0]
  name               = "tf_example"
  port               = 6379
  vpc_id             = tencentcloud_vpc.vpc.id
  subnet_id          = tencentcloud_subnet.subnet.id
  security_groups    = [tencentcloud_security_group_rule_set.example.id]
}

resource "tencentcloud_redis_ssl" "example" {
  instance_id = tencentcloud_redis_instance.example.id
  ssl_config  = "enabled"
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String, ForceNew) The ID of instance.
* `ssl_config` - (Required, String) The SSL configuration status of the instance: `enabled`,`disabled`.
* `address_type` - (Optional, Int) SSL address type. Enumeration values: 0: Unlimited.; 1: Private IPv4 address.; 2: Private IPv6 address.; 3: Public network.; -1: Unspecified. Default value: 0.
* `cert_id` - (Optional, String) Certificate ID of the SSL certificate service. Required when CertSource=1.
* `cert_source` - (Optional, Int) Key type. Enumeration values: 0: Tencent Cloud provides; 1: User-defined certificate Default value: 0.
* `encryption_mode` - (Optional, String) Target encryption mode Enumeration values: required: Enforced encryption; flexible: Compatible mode Default value: flexible.
* `ssl_min_version` - (Optional, String) Min TLS version Enumeration values: TLSv1.0: TLSv1.0; TLSv1.1: TLSv1.1; TLSv1.2: TLSv1.2.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.


## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CloseSSL](https://www.tencentcloud.com/document/api/239/51197)
  - [DescribeTaskInfo](https://www.tencentcloud.com/document/api/239/32064)
  - [OpenSSL](https://www.tencentcloud.com/document/api/239/51196)
* Read: [DescribeSSLStatus](https://www.tencentcloud.com/document/api/239/54350)
* Update:
  - [CloseSSL](https://www.tencentcloud.com/document/api/239/51197)
  - [DescribeTaskInfo](https://www.tencentcloud.com/document/api/239/32064)
  - [OpenSSL](https://www.tencentcloud.com/document/api/239/51196)

## Import

redis ssl can be imported using the instanceId, e.g.

```
terraform import tencentcloud_redis_ssl.example crs-c1nl9rpv
```

