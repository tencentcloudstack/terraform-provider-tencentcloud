package cls_test

import (
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	cls "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cls/v20201016"
	sdkcommon "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
	sdkjson "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
	tag "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tag/v20180813"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	localcls "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cls"
)

type mockMetaAlarmNotice struct {
	client *connectivity.TencentCloudClient
}

func (m *mockMetaAlarmNotice) GetAPIV3Conn() *connectivity.TencentCloudClient {
	return m.client
}

var _ tccommon.ProviderMeta = &mockMetaAlarmNotice{}

func newMockMetaAlarmNotice() *mockMetaAlarmNotice {
	return &mockMetaAlarmNotice{client: &connectivity.TencentCloudClient{}}
}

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

func ptrStringAlarmNotice(s string) *string { return &s }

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

// TestClsAlarmNoticeUpdateClearsWebCallbacks verifies that removing the web_callbacks block
// sends an explicit `WebCallbacks: []` through the common-request path (the typed SDK request
// drops empty slices in OmitEmpty mode), and that the same config group (Type / NoticeReceivers)
// is carried along as the API requires.
func TestClsAlarmNoticeUpdateClearsWebCallbacks(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaAlarmNotice()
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

	if typedCalls != 0 {
		t.Errorf("typed ModifyAlarmNotice called %d time(s); clearing web_callbacks must use the common-request path", typedCalls)
	}

	callbacks, ok := (*sent)["WebCallbacks"]
	if !ok {
		t.Fatalf("request body %v does not carry WebCallbacks", *sent)
	}
	list, isList := callbacks.([]interface{})
	if !isList || len(list) != 0 {
		t.Errorf("WebCallbacks = %v, want an explicit empty array", callbacks)
	}

	// Same group fields must be sent together with the explicit empty WebCallbacks.
	if v, ok := (*sent)["Type"]; !ok || v != "All" {
		t.Errorf("Type = %v, want the planned value to be carried with the cleared callbacks", v)
	}
	if _, ok := (*sent)["NoticeReceivers"]; !ok {
		t.Errorf("request body %v does not carry NoticeReceivers", *sent)
	}
}

// TestClsAlarmNoticeUpdateClearsNoticeReceivers verifies that removing notice_receivers
// sends an explicit `NoticeReceivers: []` together with the other same-group fields.
func TestClsAlarmNoticeUpdateClearsNoticeReceivers(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaAlarmNotice()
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
	if !ok {
		t.Fatalf("request body %v does not carry NoticeReceivers", *sent)
	}
	list, isList := receivers.([]interface{})
	if !isList || len(list) != 0 {
		t.Errorf("NoticeReceivers = %v, want an explicit empty array", receivers)
	}
	if v, ok := (*sent)["Type"]; !ok || v != "All" {
		t.Errorf("Type = %v, want the planned value to be carried with the cleared receivers", v)
	}
}

// TestClsAlarmNoticeUpdateClearsNoticeRules verifies that removing the whole notice_rules
// block sends an explicit `NoticeRules: []`.
func TestClsAlarmNoticeUpdateClearsNoticeRules(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaAlarmNotice()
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
	if !ok {
		t.Fatalf("request body %v does not carry NoticeRules", *sent)
	}
	list, isList := rules.([]interface{})
	if !isList || len(list) != 0 {
		t.Errorf("NoticeRules = %v, want an explicit empty array", rules)
	}
}

// TestClsAlarmNoticeUpdateClearsRuleWebCallbacks verifies that removing web_callbacks from
// inside a notice rule sends an explicit `WebCallbacks: []` on that rule.
func TestClsAlarmNoticeUpdateClearsRuleWebCallbacks(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaAlarmNotice()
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
	if !ok || len(rules) != 1 {
		t.Fatalf("NoticeRules = %v, want one rule", (*sent)["NoticeRules"])
	}
	rule, ok := rules[0].(map[string]interface{})
	if !ok {
		t.Fatalf("NoticeRules[0] = %v, want an object", rules[0])
	}
	callbacks, ok := rule["WebCallbacks"]
	if !ok {
		t.Fatalf("rule body %v does not carry WebCallbacks", rule)
	}
	list, isList := callbacks.([]interface{})
	if !isList || len(list) != 0 {
		t.Errorf("rule WebCallbacks = %v, want an explicit empty array", callbacks)
	}
}
