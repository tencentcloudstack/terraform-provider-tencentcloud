package waf_test

import (
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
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
	return &mockMetaWafClbInstance{client: &connectivity.TencentCloudClient{Region: region}}
}

func ptrStringWCI(s string) *string { return &s }
func ptrInt64WCI(i int64) *int64    { return &i }
func ptrUint64WCI(i uint64) *uint64 { return &i }

// patchWafClbInstanceSdk stubs the WAF SDK client accessor and registers the
// mock responses used by the create flow (pay + read back).
func patchWafClbInstanceSdk(
	patches *gomonkey.Patches,
	meta *mockMetaWafClbInstance,
	captured **wafv20180125.GenerateDealsAndPayNewRequest,
) {
	wafClient := &wafv20180125.Client{}
	patches.ApplyMethodFunc(meta.client, "UseWafClient", func(_ ...connectivity.IacExtInfo) *wafv20180125.Client {
		return wafClient
	})

	patches.ApplyMethodFunc(wafClient, "GenerateDealsAndPayNew", func(req *wafv20180125.GenerateDealsAndPayNewRequest) (*wafv20180125.GenerateDealsAndPayNewResponse, error) {
		if captured != nil {
			*captured = req
		}
		resp := wafv20180125.NewGenerateDealsAndPayNewResponse()
		resp.Response = &wafv20180125.GenerateDealsAndPayNewResponseParams{
			Status:     ptrInt64WCI(1),
			InstanceId: ptrStringWCI("waf_2kxtlbky11b4wcrb"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(wafClient, "DescribeInstances", func(req *wafv20180125.DescribeInstancesRequest) (*wafv20180125.DescribeInstancesResponse, error) {
		resp := wafv20180125.NewDescribeInstancesResponse()
		resp.Response = &wafv20180125.DescribeInstancesResponseParams{
			Total: ptrUint64WCI(1),
			Instances: []*wafv20180125.InstanceInfo{
				{
					InstanceId:   ptrStringWCI("waf_2kxtlbky11b4wcrb"),
					InstanceName: ptrStringWCI("tf-example-clb-waf"),
					Edition:      ptrStringWCI("clb-waf"),
				},
			},
		}
		return resp, nil
	})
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
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaWafClbInstance("ap-guangzhou")
	var captured *wafv20180125.GenerateDealsAndPayNewRequest
	patchWafClbInstanceSdk(patches, meta, &captured)

	res := waf.ResourceTencentCloudWafClbInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"goods_category": "premium_clb",
		"instance_name":  "tf-example-clb-waf",
	})

	assert.NoError(t, res.Create(d, meta))
	assert.Equal(t, "waf_2kxtlbky11b4wcrb", d.Id())
	assert.NotNil(t, captured)
	assert.Len(t, captured.Goods, 1)

	detail := captured.Goods[0].GoodsDetail
	assert.Equal(t, []string{"sv_wsm_waf_package_premium_clb"}, helper.PStrings(detail.LabelTypes))
	assert.Equal(t, []int64{1}, pInt64sWCI(detail.LabelCounts))
}

// TestWafClbInstanceCreateLabelTypesIntl verifies the non-mainland label type
// is sent to the billing API.
func TestWafClbInstanceCreateLabelTypesIntl(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaWafClbInstance("ap-seoul")
	var captured *wafv20180125.GenerateDealsAndPayNewRequest
	patchWafClbInstanceSdk(patches, meta, &captured)

	res := waf.ResourceTencentCloudWafClbInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"goods_category": "enterprise_clb",
		"instance_name":  "tf-example-clb-waf",
	})

	assert.NoError(t, res.Create(d, meta))
	assert.NotNil(t, captured)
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
