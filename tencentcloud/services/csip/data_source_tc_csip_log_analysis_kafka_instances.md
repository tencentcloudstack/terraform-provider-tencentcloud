Use this data source to query the list of running CKafka instances under log analysis.

Example Usage

```hcl
data "tencentcloud_csip_log_analysis_kafka_instances" "example" {
  ckafka_uin = "100012345678"
  member_id  = ["mem-example-1a"]
}
```
