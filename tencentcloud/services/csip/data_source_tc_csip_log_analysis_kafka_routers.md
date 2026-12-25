Use this data source to query the CKafka routers of a CSIP log analysis CKafka instance.

Example Usage

```hcl
data "tencentcloud_csip_log_analysis_kafka_routers" "example" {
  region_id  = "ap-guangzhou"
  instance   = "ckafka-7ghz3q2m"
  ckafka_uin = "100000000001"
  member_id  = ["mem-6wfo0fzks3"]
}
```
