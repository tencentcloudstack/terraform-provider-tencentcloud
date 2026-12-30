Provides a resource to attach a policy to a target of the Tencent Cloud Organization.

Example Usage

```hcl
resource "tencentcloud_organization_attach_policy" "example" {
  policy_id   = 100001
  target_type = "MEMBER"
  target_id   = 100022242314
  type        = "SERVICE_CONTROL_POLICY"
}
```

Import

Organization attach policy can be imported using the composite id policy_id#target_type#target_id#policy_type, e.g.

```
terraform import tencentcloud_organization_attach_policy.example 100001#MEMBER#100022242314#SERVICE_CONTROL_POLICY
```
