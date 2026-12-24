package waf_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	sdkCommon "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	wafv20180125 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/waf/v20180125"

	tcacctest "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/acctest"
	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/waf"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

// go test -i; go test -test.run TestAccTencentCloudNeedFixWafClbInstanceResource_basic -v
func TestAccTencentCloudNeedFixWafClbInstanceResource_basic(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tcacctest.AccPreCheck(t)
		},
		Providers: tcacctest.AccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccWafClbInstance,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("tencentcloud_waf_clb_instance.example", "id"),
				),
			},
			{
				ResourceName:      "tencentcloud_waf_clb_instance.example",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccWafClbInstanceUpdate,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("tencentcloud_waf_clb_instance.example", "id"),
				),
			},
		},
	})
}

const testAccWafClbInstance = `
resource "tencentcloud_waf_clb_instance" "example" {
  goods_category   = "ultimate_clb"
  instance_name    = "tf-example-clb-waf"
  time_span        = 1
  time_unit        = "m"
  auto_renew_flag  = 1
  elastic_mode     = 1
  is_cn_mainland   = 1
  domain_pkg_count = 3
  qps_pkg_count    = 3
}
`

const testAccWafClbInstanceUpdate = `
resource "tencentcloud_waf_clb_instance" "example" {
  goods_category   = "ultimate_clb"
  instance_name    = "tf-example-clb-waf-update"
  time_span        = 1
  time_unit        = "m"
  auto_renew_flag  = 0
  elastic_mode     = 0
  is_cn_mainland   = 1
  domain_pkg_count = 3
  qps_pkg_count    = 3
}
`

type mockMetaWafClbInstance struct {
	client *connectivity.TencentCloudClient
}

func (m *mockMetaWafClbInstance) GetAPIV3Conn() *connectivity.TencentCloudClient {
	return m.client
}

var _ tccommon.ProviderMeta = &mockMetaWafClbInstance{}

func newMockMetaWafClbInstance(region string) *mockMetaWafClbInstance {
	return &mockMetaWafClbInstance{client: &connectivity.TencentCloudClient{
		Credential: sdkCommon.NewCredential("test-secret-id", "test-secret-key"),
		Region:     region,
	}}
}

// patchWafClbInstanceSdk replaces the default HTTP transport with an in-memory
// mock of the WAF APIs used by the create flow (pay + read back). It avoids
// method patching so the tests do not depend on compiler inlining flags.
func patchWafClbInstanceSdk(
	t *testing.T,
	captured **wafv20180125.GenerateDealsAndPayNewRequestParams,
) func() {
	t.Helper()

	oldTransport := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		action := req.Header.Get("X-Tc-Action")
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}

		var payload string
		switch action {
		case "GenerateDealsAndPayNew":
			if captured != nil {
				params := &wafv20180125.GenerateDealsAndPayNewRequestParams{}
				if err := json.Unmarshal(body, params); err != nil {
					return nil, fmt.Errorf("unmarshal GenerateDealsAndPayNew request: %w", err)
				}
				*captured = params
			}
			payload = `{"Response":{"Status":1,"InstanceId":"waf_2kxtlbky11b4wcrb","RequestId":"test-request-id"}}`
		case "DescribeInstances":
			payload = `{"Response":{"Total":1,"Instances":[{"InstanceId":"waf_2kxtlbky11b4wcrb","InstanceName":"tf-example-clb-waf","Edition":"clb-waf"}],"RequestId":"test-request-id"}}`
		default:
			return nil, fmt.Errorf("unexpected WAF API action: %s", action)
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(payload)),
			Request:    req,
		}, nil
	})

	return func() {
		http.DefaultTransport = oldTransport
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// TestWafClbInstanceLabelTypesEnums verifies the CLB billing detail label
// enum values are defined for both mainland and non-mainland regions.
func TestWafClbInstanceLabelTypesEnums(t *testing.T) {
	assert.Equal(t, map[string]string{
		"premium_clb":    "sv_wsm_waf_package_premium_clb",
		"enterprise_clb": "sv_wsm_waf_package_enterprise_clb",
		"ultimate_clb":   "sv_wsm_waf_package_ultimate_clb",
	}, waf.LABEL_TYPES_CLB)
	assert.Equal(t, map[string]string{
		"premium_clb":    "sv_wsm_waf_package_premium_clb_intl",
		"enterprise_clb": "sv_wsm_waf_package_enterprise_clb_intl",
		"ultimate_clb":   "sv_wsm_waf_package_ultimate_clb_intl",
	}, waf.LABEL_TYPES_CLB_INTL)
	assert.Equal(t, "sv_wsm_waf_qps_ep_clb", waf.QPS_LABEL_TYPE_CLB)
	assert.Equal(t, "sv_wsm_waf_domain_clb", waf.DOMAIN_LABEL_TYPE_CLB)
}

// TestWafClbInstanceCreateLabelTypes verifies the mainland label type is sent
// to the billing API.
func TestWafClbInstanceCreateLabelTypes(t *testing.T) {
	meta := newMockMetaWafClbInstance("ap-guangzhou")
	var captured *wafv20180125.GenerateDealsAndPayNewRequestParams
	restore := patchWafClbInstanceSdk(t, &captured)
	defer restore()

	res := waf.ResourceTencentCloudWafClbInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"goods_category": "premium_clb",
		"instance_name":  "tf-example-clb-waf",
	})

	assert.NoError(t, res.Create(d, meta))
	assert.Equal(t, "waf_2kxtlbky11b4wcrb", d.Id())
	if !assert.NotNil(t, captured) {
		return
	}
	if !assert.Len(t, captured.Goods, 1) {
		return
	}

	detail := captured.Goods[0].GoodsDetail
	assert.Equal(t, []string{"sv_wsm_waf_package_premium_clb"}, helper.PStrings(detail.LabelTypes))
	assert.Equal(t, []int64{1}, pInt64sWCI(detail.LabelCounts))
}

// TestWafClbInstanceCreateLabelTypesIntl verifies the non-mainland label type
// is sent to the billing API.
func TestWafClbInstanceCreateLabelTypesIntl(t *testing.T) {
	meta := newMockMetaWafClbInstance("ap-seoul")
	var captured *wafv20180125.GenerateDealsAndPayNewRequestParams
	restore := patchWafClbInstanceSdk(t, &captured)
	defer restore()

	res := waf.ResourceTencentCloudWafClbInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"goods_category": "enterprise_clb",
		"instance_name":  "tf-example-clb-waf",
	})

	assert.NoError(t, res.Create(d, meta))
	if !assert.NotNil(t, captured) {
		return
	}
	if !assert.Len(t, captured.Goods, 1) {
		return
	}
	detail := captured.Goods[0].GoodsDetail
	assert.Equal(t, []string{"sv_wsm_waf_package_enterprise_clb_intl"}, helper.PStrings(detail.LabelTypes))
	assert.Equal(t, []int64{1}, pInt64sWCI(detail.LabelCounts))
}

func pInt64sWCI(in []*int64) []int64 {
	out := make([]int64, 0, len(in))
	for _, v := range in {
		out = append(out, *v)
	}
	return out
}
