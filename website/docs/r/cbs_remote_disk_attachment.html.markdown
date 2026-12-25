---
subcategory: "Cloud Block Storage(CBS)"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_cbs_remote_disk_attachment"
sidebar_current: "docs-tencentcloud-resource-cbs_remote_disk_attachment"
description: |-
  Provides a resource to attach a remote disk to a CBS instance.
---

# tencentcloud_cbs_remote_disk_attachment

Provides a resource to attach a remote disk to a CBS instance.

## Example Usage

```hcl
resource "tencentcloud_cbs_remote_disk_attachment" "example" {
  instance_id    = "ins-12345"
  remote_disk_id = "rdisk-12345"
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) CVM instance to which the single-replica SSD disk is to be attached.
* `remote_disk_id` - (Required, String) ID of the single-replica SSD disk.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the attachment, formatted as `instance_id#remote_disk_id`.

## API Reference

This resource interacts with the following TencentCloud APIs:

* Create:
  - [AttachRemoteDisks](https://www.tencentcloud.com/search/?wd=AttachRemoteDisks&type=document&lang=en)
  - [DescribeRemoteDisks](https://www.tencentcloud.com/search/?wd=DescribeRemoteDisks&type=document&lang=en)
* Read: [DescribeRemoteDisks](https://www.tencentcloud.com/search/?wd=DescribeRemoteDisks&type=document&lang=en)
* Delete: [DetachRemoteDisks](https://www.tencentcloud.com/search/?wd=DetachRemoteDisks&type=document&lang=en)

## Import

CBS remote disk attachment can be imported using the composite id instance_id#remote_disk_id, e.g.

```
terraform import tencentcloud_cbs_remote_disk_attachment.example ins-12345#rdisk-12345
```

