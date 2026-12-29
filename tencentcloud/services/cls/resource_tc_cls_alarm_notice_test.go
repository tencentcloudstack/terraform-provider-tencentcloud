package cls_test

import (
	"context"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	cls "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cls/v20201016"
	sdkcommon "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
	sdkjson "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
	tag "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tag/v20180813"

	tcacctest "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/acctest"
	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	localcls "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cls"
)

type mockMetaForClsAlarmNotice struct {
	client *connectivity.TencentCloudClient
}

func (m *mockMetaForClsAlarmNotice) GetAPIV3Conn() *connectivity.TencentCloudClient {
	return m.client
}

var _ tccommon.ProviderMeta = &mockMetaForClsAlarmNotice{}

func newMockMetaForClsAlarmNotice() *mockMetaForClsAlarmNotice {
	return &mockMetaForClsAlarmNotice{client: &connectivity.TencentCloudClient{}}
}

func ptrStringAlarmNotice(s string) *string { return &s }

// patchAlarmNoticeReadBack stubs the read-back performed at the end of Update:
// DescribeAlarmNotices (through the cls client) and the resource tag read.
func patchAlarmNoticeReadBack(patches *gomonkey.Patches, client *connectivity.TencentCloudClient, clsClient *cls.Client) {
	patches.ApplyMethodFunc(clsClient, "DescribeAlarmNotices", func(request *cls.DescribeAlarmNoticesRequest) (*cls.DescribeAlarmNoticesResponse, error) {
		resp := cls.NewDescribeAlarmNoticesResponse()
		resp.Response = &cls.DescribeAlarmNoticesResponseParams{
			AlarmNotices: []*cls.AlarmNotice{},
			RequestId:    ptrStringAlarmNotice("fake-request-id"),
		}
		return resp, nil
	})

	tagClient := &tag.Client{}
	patches.ApplyMethodReturn(client, "UseTagClient", tagClient)
	patches.ApplyMethodFunc(tagClient, "DescribeResourceTagsByResourceIds", func(request *tag.DescribeResourceTagsByResourceIdsRequest) (*tag.DescribeResourceTagsByResourceIdsResponse, error) {
		return &tag.DescribeResourceTagsByResourceIdsResponse{
			Response: &tag.DescribeResourceTagsByResourceIdsResponseParams{},
		}, nil
	})
}

// patchAlarmNoticeDescribeRules stubs DescribeAlarmNotices with the given notice rules
// and the resource tag read, so Read can be exercised without a cloud call.
func patchAlarmNoticeDescribeRules(patches *gomonkey.Patches, meta *mockMetaForClsAlarmNotice, clsClient *cls.Client, rules []*cls.NoticeRule) {
	patches.ApplyMethodFunc(clsClient, "DescribeAlarmNotices", func(request *cls.DescribeAlarmNoticesRequest) (*cls.DescribeAlarmNoticesResponse, error) {
		resp := cls.NewDescribeAlarmNoticesResponse()
		resp.Response = &cls.DescribeAlarmNoticesResponseParams{
			AlarmNotices: []*cls.AlarmNotice{
				{
					AlarmNoticeId: ptrStringAlarmNotice("alarm-notice-123"),
					Name:          ptrStringAlarmNotice("tf-test-alarm-notice"),
					NoticeRules:   rules,
				},
			},
			RequestId: ptrStringAlarmNotice("fake-request-id"),
		}
		return resp, nil
	})

	tagClient := &tag.Client{}
	patches.ApplyMethodReturn(meta.client, "UseTagClient", tagClient)
	patches.ApplyMethodFunc(tagClient, "DescribeResourceTagsByResourceIds", func(request *tag.DescribeResourceTagsByResourceIdsRequest) (*tag.DescribeResourceTagsByResourceIdsResponse, error) {
		return &tag.DescribeResourceTagsByResourceIdsResponse{
			Response: &tag.DescribeResourceTagsByResourceIdsResponseParams{},
		}, nil
	})
}

// captureExplicitBody patches UseOmitNilClient so the common-request path records the
// JSON body that is actually sent, mirroring the real encoder behaviour (OmitEmpty).
func captureExplicitBody(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *map[string]interface{} {
	sent := make(map[string]interface{})
	patches.ApplyMethodFunc(client, "UseOmitNilClient", func(module string) *sdkcommon.Client {
		commonClient := &sdkcommon.Client{}
		patches.ApplyMethodFunc(commonClient, "Send", func(request tchttp.Request, response tchttp.Response) error {
			raw, e := sdkjson.Marshal(request)
			if e != nil {
				return e
			}
			return sdkjson.Unmarshal(raw, &sent)
		})
		return commonClient
	})
	return &sent
}

func TestAccTencentCloudClsAlarmNoticeResource_basic(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tcacctest.AccPreCheck(t)
		},
		Providers: tcacctest.AccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccClsAlarmNotice,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("tencentcloud_cls_alarm_notice.alarm_notice", "id"),
					resource.TestCheckResourceAttr("tencentcloud_cls_alarm_notice.alarm_notice", "secure_detail_status", "2"),
				),
			},
			{
				Config: testAccClsAlarmNoticeUpdate,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloud_cls_alarm_notice.alarm_notice", "name", "terraform-alarm-notice-for-test"),
					resource.TestCheckResourceAttr("tencentcloud_cls_alarm_notice.alarm_notice", "secure_detail_status", "1"),
				),
			},
			{
				ResourceName:      "tencentcloud_cls_alarm_notice.alarm_notice",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

const testAccClsAlarmNotice = `

resource "tencentcloud_cls_alarm_notice" "alarm_notice" {
  name = "terraform-alarm-notice-test"
  tags = {
    "createdBy" = "terraform"
  }
  type = "All"
  secure_detail_status = 2

  notice_receivers {
    index             = 0
    receiver_channels = [
      "Sms",
    ]
    receiver_ids = [
      13478043,
      15972111,
    ]
    receiver_type = "Uin"
    start_time    = "00:00:00"
    end_time      = "23:59:59"
  }
}

`

const testAccClsAlarmNoticeUpdate = `

resource "tencentcloud_cls_alarm_notice" "alarm_notice" {
  name = "terraform-alarm-notice-for-test"
  tags = {
    "createdBy" = "terraform"
  }
  type = "All"
  secure_detail_status = 1

  notice_receivers {
    index             = 0
    receiver_channels = [
      "Sms",
    ]
    receiver_ids = [
      13478043,
      15972111,
    ]
    receiver_type = "Uin"
    start_time    = "00:00:00"
    end_time      = "23:59:59"
  }
}

`

// TestClsAlarmNoticeUpdateClearsWebCallbacks verifies that removing the web_callbacks block
// sends an explicit `WebCallbacks: []` through the common-request path (the typed SDK request
// drops empty slices in OmitEmpty mode), and that the same config group (Type / NoticeReceivers)
// is carried along as the API requires.
func TestClsAlarmNoticeUpdateClearsWebCallbacks(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaForClsAlarmNotice()
	clsClient := &cls.Client{}
	patches.ApplyMethodReturn(meta.client, "UseClsClient", clsClient)
	patchAlarmNoticeReadBack(patches, meta.client, clsClient)
	sent := captureExplicitBody(patches, meta.client)

	typedCalls := 0
	patches.ApplyMethodFunc(clsClient, "ModifyAlarmNotice", func(request *cls.ModifyAlarmNoticeRequest) (*cls.ModifyAlarmNoticeResponse, error) {
		typedCalls++
		resp := cls.NewModifyAlarmNoticeResponse()
		resp.Response = &cls.ModifyAlarmNoticeResponseParams{RequestId: ptrStringAlarmNotice("fake-request-id")}
		return resp, nil
	})

	res := localcls.ResourceTencentCloudClsAlarmNotice()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"name": "tf-test-alarm-notice",
		"type": "All",
		"notice_receivers": []interface{}{
			map[string]interface{}{
				"receiver_type":     "Uin",
				"receiver_ids":      []interface{}{1001},
				"receiver_channels": []interface{}{"Sms"},
				"notice_content_id": "",
				"start_time":        "",
				"end_time":          "",
			},
		},
	})
	d.SetId("alarm-notice-123")

	// Simulate the config change: web_callbacks block was removed.
	patches.ApplyMethodFunc(d, "HasChange", func(key string) bool {
		return key == "web_callbacks"
	})

	err := res.Update(d, meta)
	assert.NoError(t, err)

	assert.Equal(t, 0, typedCalls, "clearing web_callbacks must use the common-request path")

	callbacks, ok := (*sent)["WebCallbacks"]
	assert.True(t, ok, "request body %v does not carry WebCallbacks", *sent)
	list, isList := callbacks.([]interface{})
	assert.True(t, isList, "WebCallbacks = %v, want an explicit empty array", callbacks)
	assert.Len(t, list, 0, "WebCallbacks = %v, want an explicit empty array", callbacks)

	// Same group fields must be sent together with the explicit empty WebCallbacks.
	assert.Equal(t, "All", (*sent)["Type"], "Type must be carried with the cleared callbacks")
	_, ok = (*sent)["NoticeReceivers"]
	assert.True(t, ok, "request body %v does not carry NoticeReceivers", *sent)
}

// TestClsAlarmNoticeUpdateClearsNoticeReceivers verifies that removing notice_receivers
// sends an explicit `NoticeReceivers: []` together with the other same-group fields.
func TestClsAlarmNoticeUpdateClearsNoticeReceivers(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaForClsAlarmNotice()
	clsClient := &cls.Client{}
	patches.ApplyMethodReturn(meta.client, "UseClsClient", clsClient)
	patchAlarmNoticeReadBack(patches, meta.client, clsClient)
	sent := captureExplicitBody(patches, meta.client)

	res := localcls.ResourceTencentCloudClsAlarmNotice()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"name": "tf-test-alarm-notice",
		"type": "All",
	})
	d.SetId("alarm-notice-123")

	patches.ApplyMethodFunc(d, "HasChange", func(key string) bool {
		return key == "notice_receivers"
	})

	err := res.Update(d, meta)
	assert.NoError(t, err)

	receivers, ok := (*sent)["NoticeReceivers"]
	assert.True(t, ok, "request body %v does not carry NoticeReceivers", *sent)
	list, isList := receivers.([]interface{})
	assert.True(t, isList, "NoticeReceivers = %v, want an explicit empty array", receivers)
	assert.Len(t, list, 0, "NoticeReceivers = %v, want an explicit empty array", receivers)
	assert.Equal(t, "All", (*sent)["Type"], "Type must be carried with the cleared receivers")
}

// TestClsAlarmNoticeUpdateClearsNoticeRules verifies that removing the whole notice_rules
// block sends an explicit `NoticeRules: []`.
func TestClsAlarmNoticeUpdateClearsNoticeRules(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaForClsAlarmNotice()
	clsClient := &cls.Client{}
	patches.ApplyMethodReturn(meta.client, "UseClsClient", clsClient)
	patchAlarmNoticeReadBack(patches, meta.client, clsClient)
	sent := captureExplicitBody(patches, meta.client)

	res := localcls.ResourceTencentCloudClsAlarmNotice()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"name": "tf-test-alarm-notice",
	})
	d.SetId("alarm-notice-123")

	patches.ApplyMethodFunc(d, "HasChange", func(key string) bool {
		return key == "notice_rules"
	})

	err := res.Update(d, meta)
	assert.NoError(t, err)

	rules, ok := (*sent)["NoticeRules"]
	assert.True(t, ok, "request body %v does not carry NoticeRules", *sent)
	list, isList := rules.([]interface{})
	assert.True(t, isList, "NoticeRules = %v, want an explicit empty array", rules)
	assert.Len(t, list, 0, "NoticeRules = %v, want an explicit empty array", rules)
}

// TestClsAlarmNoticeUpdateClearsRuleWebCallbacks verifies that removing web_callbacks from
// inside a notice rule sends an explicit `WebCallbacks: []` on that rule.
func TestClsAlarmNoticeUpdateClearsRuleWebCallbacks(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaForClsAlarmNotice()
	clsClient := &cls.Client{}
	patches.ApplyMethodReturn(meta.client, "UseClsClient", clsClient)
	patchAlarmNoticeReadBack(patches, meta.client, clsClient)
	sent := captureExplicitBody(patches, meta.client)

	res := localcls.ResourceTencentCloudClsAlarmNotice()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"name": "tf-test-alarm-notice",
		"notice_rules": []interface{}{
			map[string]interface{}{
				"rule":     `{"Value":"AND","Type":"Operation"}`,
				"escalate": false,
				"notice_receivers": []interface{}{
					map[string]interface{}{
						"receiver_type":     "Uin",
						"receiver_ids":      []interface{}{1001},
						"receiver_channels": []interface{}{"Sms"},
					},
				},
			},
		},
	})
	d.SetId("alarm-notice-123")

	patches.ApplyMethodFunc(d, "HasChange", func(key string) bool {
		return key == "notice_rules"
	})

	err := res.Update(d, meta)
	assert.NoError(t, err)

	rules, ok := (*sent)["NoticeRules"].([]interface{})
	assert.True(t, ok, "NoticeRules = %v, want one rule", (*sent)["NoticeRules"])
	assert.Len(t, rules, 1, "NoticeRules = %v, want one rule", (*sent)["NoticeRules"])

	rule, ok := rules[0].(map[string]interface{})
	assert.True(t, ok, "NoticeRules[0] = %v, want an object", rules[0])

	callbacks, ok := rule["WebCallbacks"]
	assert.True(t, ok, "rule body %v does not carry WebCallbacks", rule)
	list, isList := callbacks.([]interface{})
	assert.True(t, isList, "rule WebCallbacks = %v, want an explicit empty array", callbacks)
	assert.Len(t, list, 0, "rule WebCallbacks = %v, want an explicit empty array", callbacks)
}

// TestClsAlarmNoticeIntervalComputedNoDiff verifies that the cloud-filled defaults of
// notice_rules[].interval / notice_rules[].escalate_notices[].interval (the API returns
// Interval=1 and Type=1 when they are omitted from the request) do not cause a permanent
// diff after they are written back to state. The schema must mark them Computed, and the
// next plan with the same configuration must be empty.
func TestClsAlarmNoticeIntervalComputedNoDiff(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaForClsAlarmNotice()
	clsClient := &cls.Client{}
	patches.ApplyMethodReturn(meta.client, "UseClsClient", clsClient)

	ruleJson := `{"Value":"AND","Type":"Operation"}`
	interval := uint64(1)
	ruleType := uint64(1)
	escalateInterval := uint64(1)
	escalateType := uint64(1)
	escalateNotice := &cls.EscalateNoticeInfo{
		Interval: &escalateInterval,
		Type:     &escalateType,
		NoticeReceivers: []*cls.NoticeReceiver{
			{ReceiverType: ptrStringAlarmNotice("Uin")},
		},
	}
	patchAlarmNoticeDescribeRules(patches, meta, clsClient, []*cls.NoticeRule{
		{
			Rule:           &ruleJson,
			Interval:       &interval,
			Type:           &ruleType,
			EscalateNotice: escalateNotice,
			NoticeReceivers: []*cls.NoticeReceiver{
				{ReceiverType: ptrStringAlarmNotice("Uin")},
			},
		},
	})

	raw := map[string]interface{}{
		"name": "tf-test-alarm-notice",
		"notice_rules": []interface{}{
			map[string]interface{}{
				"rule": ruleJson,
				"notice_receivers": []interface{}{
					map[string]interface{}{
						"receiver_type":     "Uin",
						"receiver_ids":      []interface{}{1001},
						"receiver_channels": []interface{}{"Sms"},
					},
				},
				"escalate_notices": []interface{}{
					map[string]interface{}{
						"notice_receivers": []interface{}{
							map[string]interface{}{
								"receiver_type":     "Uin",
								"receiver_ids":      []interface{}{1001},
								"receiver_channels": []interface{}{"Sms"},
							},
						},
					},
				},
			},
		},
	}

	res := localcls.ResourceTencentCloudClsAlarmNotice()
	d := schema.TestResourceDataRaw(t, res.Schema, raw)
	d.SetId("alarm-notice-123")

	err := res.Read(d, meta)
	assert.NoError(t, err)

	// The cloud-filled defaults must be recorded in state.
	assert.Equal(t, 1, d.Get("notice_rules.0.interval"))
	assert.Equal(t, 1, d.Get("notice_rules.0.type"))
	assert.Equal(t, 1, d.Get("notice_rules.0.escalate_notices.0.interval"))
	assert.Equal(t, 1, d.Get("notice_rules.0.escalate_notices.0.type"))

	// Planning again with the same configuration (interval omitted) must not produce
	// a diff for the computed fields.
	cfg := terraform.NewResourceConfigRaw(raw)
	diff, err := res.Diff(context.Background(), d.State(), cfg, meta)
	assert.NoError(t, err)
	assert.NotNil(t, diff)
	for _, key := range []string{
		"notice_rules.0.interval",
		"notice_rules.0.type",
		"notice_rules.0.escalate_notices.0.interval",
		"notice_rules.0.escalate_notices.0.type",
	} {
		if attr, ok := diff.Attributes[key]; ok {
			assert.Failf(t, "unexpected diff", "%s: %q -> %q", key, attr.Old, attr.New)
		}
	}

	// An explicit configured interval must still be honoured and produce a diff.
	rawWithInterval := map[string]interface{}{
		"name": "tf-test-alarm-notice",
		"notice_rules": []interface{}{
			map[string]interface{}{
				"rule":     ruleJson,
				"interval": 5,
				"notice_receivers": []interface{}{
					map[string]interface{}{
						"receiver_type":     "Uin",
						"receiver_ids":      []interface{}{1001},
						"receiver_channels": []interface{}{"Sms"},
					},
				},
			},
		},
	}
	cfgWithInterval := terraform.NewResourceConfigRaw(rawWithInterval)
	diff, err = res.Diff(context.Background(), d.State(), cfgWithInterval, meta)
	assert.NoError(t, err)
	assert.NotNil(t, diff)
	attr, ok := diff.Attributes["notice_rules.0.interval"]
	assert.True(t, ok, "a configured interval must produce a diff")
	assert.Equal(t, "1", attr.Old)
	assert.Equal(t, "5", attr.New)
}
