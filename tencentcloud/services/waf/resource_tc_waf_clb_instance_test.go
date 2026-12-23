package waf_test

import (
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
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

// TestWafClbInstanceLabelTypesSchema verifies `label_types` accepts the CLB
// billing detail label enum values and rejects anything else.
func TestWafClbInstanceLabelTypesSchema(t *testing.T) {
	res := waf.ResourceTencentCloudWafClbInstance()
	labelTypes := res.Schema["label_types"]
	assert.NotNil(t, labelTypes)
	assert.Equal(t, schema.TypeList, labelTypes.Type)
	assert.True(t, labelTypes.Optional)

	elem := labelTypes.Elem.(*schema.Schema)
	assert.Equal(t, schema.TypeString, elem.Type)

	warns, errs := elem.ValidateFunc("sv_wsm_waf_package_premium_clb", "label_types.0")
	assert.Empty(t, warns)
	assert.Empty(t, errs)

	valid := []string{
		"sv_wsm_waf_package_premium_clb",
		"sv_wsm_waf_package_enterprise_clb",
		"sv_wsm_waf_package_ultimate_clb",
		"sv_wsm_waf_package_premium_clb_intl",
		"sv_wsm_waf_package_enterprise_clb_intl",
		"sv_wsm_waf_package_ultimate_clb_intl",
		"sv_wsm_waf_qps_ep_clb",
		"sv_wsm_waf_domain_clb",
	}
	for _, v := range valid {
		_, errs = elem.ValidateFunc(v, "label_types.0")
		assert.Empty(t, errs, "label type %q should be allowed", v)
	}

	_, errs = elem.ValidateFunc("sv_wsm_waf_package_premium", "label_types.0")
	assert.NotEmpty(t, errs, "saas label type should not be allowed")
}

// TestWafClbInstanceCreateWithLabelTypes verifies that user supplied
// `label_types` are sent to the billing API with one count per label.
func TestWafClbInstanceCreateWithLabelTypes(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaWafClbInstance("ap-guangzhou")
	var captured *wafv20180125.GenerateDealsAndPayNewRequest
	patchWafClbInstanceSdk(patches, meta, &captured)

	res := waf.ResourceTencentCloudWafClbInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"goods_category": "premium_clb",
		"instance_name":  "tf-example-clb-waf",
		"label_types": []interface{}{
			"sv_wsm_waf_package_premium_clb",
			"sv_wsm_waf_domain_clb",
		},
	})

	assert.NoError(t, res.Create(d, meta))
	assert.Equal(t, "waf_2kxtlbky11b4wcrb", d.Id())
	assert.NotNil(t, captured)
	assert.Len(t, captured.Goods, 1)

	detail := captured.Goods[0].GoodsDetail
	assert.Equal(t, []string{"sv_wsm_waf_package_premium_clb", "sv_wsm_waf_domain_clb"}, helper.PStrings(detail.LabelTypes))
	assert.Equal(t, []int64{1, 1}, pInt64sWCI(detail.LabelCounts))
}

// TestWafClbInstanceCreateLabelTypesFallback verifies the default label type is
// still derived from `goods_category` when `label_types` is omitted.
func TestWafClbInstanceCreateLabelTypesFallback(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaWafClbInstance("ap-guangzhou")
	var captured *wafv20180125.GenerateDealsAndPayNewRequest
	patchWafClbInstanceSdk(patches, meta, &captured)

	res := waf.ResourceTencentCloudWafClbInstance()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"goods_category": "ultimate_clb",
		"instance_name":  "tf-example-clb-waf",
	})

	assert.NoError(t, res.Create(d, meta))
	assert.NotNil(t, captured)
	detail := captured.Goods[0].GoodsDetail
	assert.Equal(t, []string{"sv_wsm_waf_package_ultimate_clb"}, helper.PStrings(detail.LabelTypes))
	assert.Equal(t, []int64{1}, pInt64sWCI(detail.LabelCounts))
}

// TestWafClbInstanceUpdateLabelTypesImmutable verifies `label_types` cannot be
// changed after creation.
func TestWafClbInstanceUpdateLabelTypesImmutable(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	meta := newMockMetaWafClbInstance("ap-guangzhou")
	patchWafClbInstanceSdk(patches, meta, nil)

	res := waf.ResourceTencentCloudWafClbInstance()
	state := &terraform.InstanceState{
		ID: "waf_2kxtlbky11b4wcrb",
		Attributes: map[string]string{
			"goods_category": "premium_clb",
			"label_types.#":  "1",
			"label_types.0":  "sv_wsm_waf_package_premium_clb",
		},
	}
	diff := &terraform.InstanceDiff{
		Attributes: map[string]*terraform.ResourceAttrDiff{
			"label_types.#": {Old: "1", New: "1"},
			"label_types.0": {
				Old: "sv_wsm_waf_package_premium_clb",
				New: "sv_wsm_waf_domain_clb",
			},
		},
	}
	d, err := schema.InternalMap(res.Schema).Data(state, diff)
	assert.NoError(t, err)
	assert.True(t, d.HasChange("label_types"))

	err = res.Update(d, meta)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "label_types")
}

func pInt64sWCI(in []*int64) []int64 {
	out := make([]int64, 0, len(in))
	for _, v := range in {
		out = append(out, *v)
	}
	return out
}
