Use this ephemeral resource to query the access credentials of an etcd instance. The value is not persisted in state and expires after use.

~> **NOTE:** Ephemeral Resources are supported in HashiCorp Terraform version 1.10 and later.

Example Usage

```hcl
ephemeral "tencentcloud_cetcd_credential" "example" {
  instance_id = "etcd-abcd1234"
}
```
