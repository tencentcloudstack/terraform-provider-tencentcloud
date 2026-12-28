---
subcategory: "Billing"
layout: "tencentcloud"
page_title: "TencentCloud: tencentcloud_billing_cost_explorer_summary"
sidebar_current: "docs-tencentcloud-data_source-billing_cost_explorer_summary"
description: |-
  Use this data source to query the cost explorer summary.
---

# tencentcloud_billing_cost_explorer_summary

Use this data source to query the cost explorer summary.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `begin_time` - (Required, String) The start time of the period in the format of yyyy-mm-dd hh:ii:ss.
* `bill_type` - (Required, String) Bill type: 1-cost bill, 2-consumption bill.
* `dimensions` - (Required, String) Classification dimension (data aggregation dimension). Query classification dimension. (Use classification dimension code input parameter.) Input parameter enumeration value:default = Total only feeType = Fee typebillType = Bill typebusiness = Product product = Sub-productregion=Region zone = Availability zoneactionType = Transaction typepayMode = Billing modetags = Tagproject = ProjectpayerUin = Payer accountownerUin = User account.
* `end_time` - (Required, String) The end time of the period in the format of yyyy-mm-dd hh:ii:ss.
* `fee_type` - (Required, String) Fee type: cost-discounted total cost, totalCost-original price cost.
* `period_type` - (Required, String) Statistical period: day-day, month-month.
* `conditions` - (Optional, Object) Filter parameters.
* `need_condition_value` - (Optional, String) Whether the filter box is needed: 1- indicates it is needed, 0- indicates it is not needed. If it is not specified, it is not required by default.
* `tag_key_str` - (Optional, String) Cost allocation tag key.

The `conditions` object supports the following:

* `action_types` - (Optional, String) Transaction type. Query transaction type (please use transaction type code as input parameter).
* `business_codes` - (Optional, String) Product name code.
* `component_code` - (Optional, String) Component type code.
* `consumption_types` - (Optional, String) Consumption type. Query consumption type (please use consumption type code input parameter).
* `fee_type` - (Optional, String) Fee type. Query fee type (please use fee type code input parameter). The input parameter enumeration is as follows: cashPayAmount: Cash incentivePayAmount: Bonus voucherPayAmount: Coupon tax: tax amountBeforeTax: pre-tax price.
* `owner_uins` - (Optional, String) User UIN for using resources.
* `pay_modes` - (Optional, String) Billing mode prePay (yearly/monthly subscription)/postPay (pay-as-you-go billing).
* `payer_uins` - (Optional, String) User UIN for querying cost analysis data.
* `product_codes` - (Optional, String) Subproduct name code.
* `project_ids` - (Optional, String) Project ID: Project ID of the resource.
* `region_ids` - (Optional, String) Region ID: Resource region ID.
* `tags` - (Optional, String) Cost allocation tag key and value.
* `zone_ids` - (Optional, String) Availability zone ID: The availability zone ID where the resource is located.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

    * `action_type_name` - Transaction type Name.
    * `action_type` - Transaction type code.
    * `business_code_name` - Product name.
    * `business_code` - Product code.
    * `display` - Indicates whether to display.
    * `key` - Fee type.
    * `money` - Amount.
    * `money` - Amount.
    * `name` - Date.
    * `owner_uin` - User uin.
    * `pay_mode_name` - Billing mode Name.
    * `pay_mode` - Billing mode code.
    * `project_id` - Project ID.
    * `project_name` - default project.
    * `region_id` - Region ID.
    * `region_name` - Region name.
    * `time` - Date.
    * `time` - Date.
    * `zone_id` - AZ ID.
    * `zone_name` - Available zone Name.
  * `action_type` - Transaction type.
  * `amount` - Fee type.
  * `business` - product.
  * `head_detail` - Header date.
  * `name` - Time.
  * `name` - Time.
  * `name` - Time.
  * `owner_uin` - Resource owner Uin.
  * `pay_mode` - Billing mode.
  * `project` - Project.
  * `region` - Region.
  * `time_detail` - Date Detail Amount.
  * `time_detail` - Date Detail Amount.
  * `total` - Amount.
  * `total` - Amount.
  * `total` - total.
  * `zone` - Availability zone.
* `condition_value` - filtering box.
* `detail` - Data details.
* `header` - Header information.
* `id` - ID of the data source, a random token.
* `total_detail` - data total.


