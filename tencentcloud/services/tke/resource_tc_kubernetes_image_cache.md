Provides a resource to manage a Kubernetes image cache.

~> **NOTE:** `tencentcloud_kubernetes_image_cache` does not support `terraform import`: DescribeImageCaches does not return `subnet_id` / `vpc_id`, which are required and force replacement, so an imported state would always plan a rebuild of the billed image cache. Keep the resource definition under version control and create it with Terraform.

Example Usage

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
