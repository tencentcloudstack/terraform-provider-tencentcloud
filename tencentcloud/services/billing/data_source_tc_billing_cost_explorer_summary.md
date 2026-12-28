Use this data source to query the cost explorer summary.

Example Usage

```hcl
data "tencentcloud_billing_cost_explorer_summary" "example" {
  begin_time  = "2024-01-01 00:00:00"
  end_time    = "2024-01-31 23:59:59"
  bill_type   = "1"
  period_type = "month"
  dimensions  = "business"
  fee_type    = "cost"

  conditions = {
    business_codes = "cvm"
    region_ids     = "ap-guangzhou"
    pay_modes      = "postPay"
  }
}
```
