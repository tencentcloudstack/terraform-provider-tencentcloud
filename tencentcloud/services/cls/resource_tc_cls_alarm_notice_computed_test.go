package cls_test

import (
	"context"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	cls "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cls/v20201016"
	tag "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tag/v20180813"

	localcls "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cls"
)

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
