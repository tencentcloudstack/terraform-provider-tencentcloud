Provides a resource to manage an MQTT device identity.

Example Usage

```hcl
resource "tencentcloud_mqtt_device_identity" "example" {
  instance_id   = "mqtt-12345"
  device_id     = "device-12345"
  status        = "1"
  primary_key   = "dGVzdC1wcmltYXJ5LWtleQ=="
  secondary_key = "dGVzdC1zZWNvbmRhcnkta2V5"
  propagating_properties = [
    {
      key   = "property-key"
      value = "property-value"
    },
  ]
}
```

Import

Mqtt device identity can be imported using the composite id instance_id#device_id, e.g.

```
terraform import tencentcloud_mqtt_device_identity.example mqtt-12345#device-12345
```
