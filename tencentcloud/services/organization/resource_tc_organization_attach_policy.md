Provides a resource to attach a policy to an organization target.

Example Usage

```hcl
resource "tencentcloud_organization_attach_policy" "example" {
  target_id   = 1234567890
  target_type = "MEMBER"
  policy_id   = 9876543210
  type        = "SERVICE_CONTROL_POLICY"
}
```

Import

Organization attach policy can be imported using the composite id target_id#target_type#policy_id, e.g.

```
terraform import tencentcloud_organization_attach_policy.example 1234567890#MEMBER#9876543210
```
