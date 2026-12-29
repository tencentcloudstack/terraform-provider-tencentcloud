---
subcategory: "Tencent Kubernetes Engine(TKE)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_kubernetes_image_cache"
sidebar_current: "docs-tencentcloud-resource-kubernetes_image_cache"
description: |-
  Provides a resource to manage a Kubernetes image cache.
---

# tencentcloud_kubernetes_image_cache

Provides a resource to manage a Kubernetes image cache.

~> **NOTE:** `tencentcloud_kubernetes_image_cache` does not support `terraform import`: DescribeImageCaches does not return `subnet_id` / `vpc_id`, which are required and force replacement, so an imported state would always plan a rebuild of the billed image cache. Keep the resource definition under version control and create it with Terraform.

## Example Usage

```hcl
resource "tencentcloud_kubernetes_image_cache" "example" {
  images             = ["nginx:1.27-alpine"]
  subnet_id          = "subnet-12345678"
  vpc_id             = "vpc-12345678"
  image_cache_name   = "tf-example-image-cache"
  security_group_ids = ["sg-12345678"]
  image_registry_credentials = [
    {
      server   = "harbor.example.com"
      username = "tf-example-user"
      password = "tf-example-password"
      name     = "tf-example-credential"
    },
  ]
  image_cache_size = 20
  retention_days   = 7
  tags = [
    {
      key   = "created_by"
      value = "terraform"
    },
  ]

  timeouts {
    create = "30m"
    update = "30m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `images` - (Required, Set) Set of container images used to build the image cache. UpdateImageCache accepts it as well, so a change is applied in place.
* `subnet_id` - (Required, String) ID of the subnet the instance belongs to. UpdateImageCache does not accept it, so a change forces replacement.
* `vpc_id` - (Required, String) ID of the VPC the instance belongs to. UpdateImageCache does not accept it, so a change forces replacement.
* `auto_create_eip_attribute` - (Optional, Object) Optional parameters for automatically creating an EIP. If this parameter is passed, an EIP is created automatically. This parameter is mutually exclusive with ExistedEipId. UpdateImageCache does not accept it, so a change forces replacement.
* `auto_create_eip` - (Optional, Bool) Whether to automatically create an EIP for the container instance. Default value: `false`. If it is set to `true`, it is mutually exclusive with ExistedEipId. UpdateImageCache does not accept it, so a change forces replacement.
* `existed_eip_id` - (Optional, String) An existing EIP to be bound to the container instance. UpdateImageCache does not accept it, so a change forces replacement.
* `image_cache_name` - (Optional, String) Name of the image cache. UpdateImageCache accepts it as well, so a change is applied in place.
* `image_cache_size` - (Optional, Int) Size of the image cache in GiB. Default value: 20 GiB. For the value range, see the size limit of the high-performance cloud disk type in [Cloud Disk Types](https://cloud.tencent.com/document/product/362/2353). UpdateImageCache accepts it as well, so a change is applied in place.
* `image_registry_credentials` - (Optional, List) Array of image registry credentials. UpdateImageCache accepts it as well, so a change is applied in place. Every update re-sends the configured credentials (the cloud clears any list an update request omits). Clearing the list is not supported by UpdateImageCache, so removing the configuration forces replacement of the resource (which recreates the billed image cache build instance and snapshot).
* `registry_http_end_point_list` - (Optional, Set) Use the HTTP protocol when pulling images from the specified image registries, e.g. `["harbor.example.com"]`. UpdateImageCache does not accept it, so a change forces replacement.
* `registry_skip_verify_list` - (Optional, Set) Do not verify the certificate when pulling images from the specified image registries, e.g. `["harbor.example.com"]`. UpdateImageCache does not accept it, so a change forces replacement.
* `resolve_config` - (Optional, String) DNS on the host of the container instance during the custom image cache building process, e.g. "nameserver 4.4.4.4\nnameserver 8.8.8.8". UpdateImageCache does not accept it, so a change forces replacement.
* `retention_days` - (Optional, Int) Retention period of the image cache in days. It is automatically cleaned up after it expires. Default value: 0, which means it never expires. UpdateImageCache accepts it as well, so a change is applied in place.
* `security_group_ids` - (Optional, Set) Set of security group IDs. UpdateImageCache accepts it as well, so a change (including clearing the set with an explicit empty array) is applied in place.
* `tags` - (Optional, List) Tencent Cloud tags. UpdateImageCache accepts them as well, so a change is applied in place. Every update re-sends the configured tags (the cloud clears any list an update request omits). Clearing the list is not supported by UpdateImageCache, so removing the configuration forces replacement of the resource (which recreates the billed image cache build instance and snapshot).
* `timeouts` - (Optional, Object) The timeouts block allows you to specify the timeout for the create/update operations.

The `auto_create_eip_attribute` object supports the following:

* `delete_policy` - (Required, String) Whether the EIP is released after the container instance is deleted. `Never` means it is not released; any other value, including an empty string, means it is released.
* `internet_max_bandwidth_out` - (Optional, Int) Upper limit of the EIP outbound bandwidth in Mbps. Note: this field may return null, indicating that no valid value can be obtained.
* `internet_service_provider` - (Optional, String) EIP line type. Default value: `BGP`. Optional values for users who have been whitelisted for static single-line IPs: `CMCC` (China Mobile), `CTCC` (China Telecom), `CUCC` (China Unicom). Note: static single-line IPs are supported in only some regions.

The `image_registry_credentials` object supports the following:

* `name` - (Optional, String) Name of the image registry credential.
* `password` - (Optional, String) Password.
* `server` - (Optional, String) Address of the image registry.
* `username` - (Optional, String) User name.

The `tags` object supports the following:

* `key` - (Optional, String) Tag key.
* `value` - (Optional, String) Tag value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

  * `first_timestamp` - Time the event first occurred.
  * `image_cache_id` - ID of the image cache the event belongs to.
  * `last_timestamp` - Time the event last occurred.
  * `message` - Detailed message of the event.
  * `reason` - Short reason of the event.
  * `type` - Event type, `Normal` or `Warning`.
* `creation_time` - Creation time of the image cache.
* `events` - Events recorded for the image cache, e.g. the failure reason when the status is `Failed`.
* `expire_date_time` - Expiration time of the image cache.
* `id` - ID of the image cache.
* `image_cache_type` - Type of the image cache.
* `last_matched_time` - Time the image cache was last matched.
* `snapshot_id` - ID of the snapshot the image cache is built from.
* `snapshotter` - Snapshotter type the image cache uses.
* `status` - Status of the image cache. Possible values: `Pending` (creating), `Ready` (created successfully), `Failed` (creation failed), `Updating` (updating), `UpdateFailed` (update failed). Only a `Ready` image cache can be used.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [CreateImageCache](https://www.tencentcloud.com/search/?wd=CreateImageCache&type=document&lang=en)
  - [DescribeImageCaches](https://www.tencentcloud.com/search/?wd=DescribeImageCaches&type=document&lang=en)
* Read: [DescribeImageCaches](https://www.tencentcloud.com/search/?wd=DescribeImageCaches&type=document&lang=en)
* Update:
  - [DescribeImageCaches](https://www.tencentcloud.com/search/?wd=DescribeImageCaches&type=document&lang=en)
  - [UpdateImageCache](https://www.tencentcloud.com/search/?wd=UpdateImageCache&type=document&lang=en)
* Delete: [DeleteImageCaches](https://www.tencentcloud.com/search/?wd=DeleteImageCaches&type=document&lang=en)

