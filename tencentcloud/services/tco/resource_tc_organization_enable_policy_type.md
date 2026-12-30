Provides a resource to manage the enabled policy type of a Tencent Cloud Organization. Create and update both call the EnablePolicyType API, read calls DescribePolicyConfig. Destroying this resource only removes it from state; the cloud-side policy type enablement remains and must be disabled manually (for example with the DisablePolicyType API) if it should no longer stay enabled.

Example Usage

```hcl
resource "tencentcloud_organization_enable_policy_type" "example" {
  organization_id = 210955
  policy_type     = "TAG_POLICY"
}
```

Import

Organization enable policy type can be imported using the composite id organization_id#policy_type, e.g.

```
terraform import tencentcloud_organization_enable_policy_type.example 100000000001#SERVICE_CONTROL_POLICY
```
