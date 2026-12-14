Provides a resource to manage a TKE image cache.

Example Usage

```hcl
resource "tencentcloud_tke_image_cache" "example" {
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
}
```

Import

TKE image cache can be imported using the id, e.g.

```
terraform import tencentcloud_tke_image_cache.example imgcache-12345678
```
