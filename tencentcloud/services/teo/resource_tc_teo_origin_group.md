Provides a resource to create a TEO origin group

~> **NOTE:** Please note that `tencentcloud_teo_origin_group` had to undergo incompatible changes in version v1.81.96.

Example Usage

If type is HTTP

```hcl
resource "tencentcloud_teo_origin_group" "example" {
  name    = "tf-example"
  type    = "HTTP"
  zone_id = "zone-3fkff38fyw8s"

  records {
    record  = "1.1.1.1"
    type    = "IP_DOMAIN"
    weight  = 10
  }
}
```

If type is GENERAL

```hcl
resource "tencentcloud_teo_origin_group" "example" {
  name    = "tf-example"
  type    = "GENERAL"
  zone_id = "zone-3fkff38fyw8s"

  records {
    record  = "domain.com"
    type    = "IP_DOMAIN"
  }
}
```

Import

TEO origin group can be imported using the zone_id#originGroup_id, e.g.

````
terraform import tencentcloud_teo_origin_group.example zone-3fkff38fyw8s#og-3z88b2ai8uf1
````
