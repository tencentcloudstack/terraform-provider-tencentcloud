package lighthouse_test

import (
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	lighthouse "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/lighthouse/v20200324"

	tcacctest "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/acctest"
	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	svclighthouse "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/lighthouse"
)

func TestAccTencentCloudLighthouseFirewallRuleResource_basic(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { tcacctest.AccPreCheckCommon(t, tcacctest.ACCOUNT_TYPE_PREPAY) },
		Providers: tcacctest.AccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccLighthouseFirewallRule,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("tencentcloud_lighthouse_firewall_rule.firewall_rule", "id"),
					resource.TestCheckResourceAttr("tencentcloud_lighthouse_firewall_rule.firewall_rule", "firewall_rules.0.cidr_block", "10.0.0.1"),
					resource.TestCheckResourceAttr("tencentcloud_lighthouse_firewall_rule.firewall_rule", "firewall_rules.1.cidr_block", "10.0.0.2"),
				),
			},
			{
				Config: testAccLighthouseFirewallRuleUpdate,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("tencentcloud_lighthouse_firewall_rule.firewall_rule", "id"),
					resource.TestCheckResourceAttr("tencentcloud_lighthouse_firewall_rule.firewall_rule", "firewall_rules.0.cidr_block", "10.0.0.1"),
					resource.TestCheckResourceAttr("tencentcloud_lighthouse_firewall_rule.firewall_rule", "firewall_rules.1.cidr_block", "10.0.0.3"),
				),
			},
			{
				ResourceName:      "tencentcloud_lighthouse_firewall_rule.firewall_rule",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// mockMetaForFirewallRule implements tccommon.ProviderMeta
type mockMetaForFirewallRule struct {
	client *connectivity.TencentCloudClient
}

func (m *mockMetaForFirewallRule) GetAPIV3Conn() *connectivity.TencentCloudClient {
	return m.client
}

var _ tccommon.ProviderMeta = &mockMetaForFirewallRule{}

func newMockMetaForFirewallRule() *mockMetaForFirewallRule {
	return &mockMetaForFirewallRule{client: &connectivity.TencentCloudClient{}}
}

// go test ./tencentcloud/services/lighthouse/ -run "TestLighthouseFirewallRuleIpv6CidrBlock" -v -count=1 -gcflags="all=-l"

func TestLighthouseFirewallRuleIpv6CidrBlock_Create(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	lighthouseClient := &lighthouse.Client{}
	patches.ApplyMethodReturn(newMockMetaForFirewallRule().client, "UseLighthouseClient", lighthouseClient)

	var createdRules []*lighthouse.FirewallRule
	patches.ApplyMethodFunc(lighthouseClient, "CreateFirewallRules", func(request *lighthouse.CreateFirewallRulesRequest) (*lighthouse.CreateFirewallRulesResponse, error) {
		createdRules = request.FirewallRules
		resp := lighthouse.NewCreateFirewallRulesResponse()
		resp.Response = &lighthouse.CreateFirewallRulesResponseParams{
			RequestId: ptrStr("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(lighthouseClient, "DescribeFirewallRules", func(request *lighthouse.DescribeFirewallRulesRequest) (*lighthouse.DescribeFirewallRulesResponse, error) {
		resp := lighthouse.NewDescribeFirewallRulesResponse()
		resp.Response = &lighthouse.DescribeFirewallRulesResponseParams{
			TotalCount: ptrInt64(1),
			FirewallRuleSet: []*lighthouse.FirewallRuleInfo{
				{
					Protocol:                ptrStr("ICMPv6"),
					Ipv6CidrBlock:           ptrStr("::/0"),
					Action:                  ptrStr("ACCEPT"),
					FirewallRuleDescription: ptrStr("ipv6 rule"),
				},
			},
			RequestId: ptrStr("fake-request-id"),
		}
		return resp, nil
	})

	meta := newMockMetaForFirewallRule()
	res := svclighthouse.ResourceTencentCloudLighthouseFirewallRule()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id": "lhins-xxxxxxx",
		"firewall_rules": []interface{}{
			map[string]interface{}{
				"protocol":                  "ICMPv6",
				"ipv6_cidr_block":           "::/0",
				"action":                    "ACCEPT",
				"firewall_rule_description": "ipv6 rule",
			},
		},
	})

	err := res.Create(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "lhins-xxxxxxx", d.Id())
	assert.Len(t, createdRules, 1)
	assert.NotNil(t, createdRules[0].Ipv6CidrBlock)
	assert.Equal(t, "::/0", *createdRules[0].Ipv6CidrBlock)

	rules := d.Get("firewall_rules").([]interface{})
	assert.Len(t, rules, 1)
	rule := rules[0].(map[string]interface{})
	assert.Equal(t, "::/0", rule["ipv6_cidr_block"])
}

func TestLighthouseFirewallRuleIpv6CidrBlock_ReadNilResponse(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	lighthouseClient := &lighthouse.Client{}
	patches.ApplyMethodReturn(newMockMetaForFirewallRule().client, "UseLighthouseClient", lighthouseClient)

	patches.ApplyMethodFunc(lighthouseClient, "DescribeFirewallRules", func(request *lighthouse.DescribeFirewallRulesRequest) (*lighthouse.DescribeFirewallRulesResponse, error) {
		resp := lighthouse.NewDescribeFirewallRulesResponse()
		resp.Response = &lighthouse.DescribeFirewallRulesResponseParams{
			TotalCount:      ptrInt64(0),
			FirewallRuleSet: []*lighthouse.FirewallRuleInfo{},
			RequestId:       ptrStr("fake-request-id"),
		}
		return resp, nil
	})

	meta := newMockMetaForFirewallRule()
	res := svclighthouse.ResourceTencentCloudLighthouseFirewallRule()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id": "lhins-xxxxxxx",
		"firewall_rules": []interface{}{
			map[string]interface{}{
				"protocol":        "ICMPv6",
				"ipv6_cidr_block": "::/0",
			},
		},
	})
	d.SetId("lhins-xxxxxxx")

	err := res.Read(d, meta)
	assert.NoError(t, err)
	assert.Equal(t, "", d.Id())
}

func TestLighthouseFirewallRuleIpv6CidrBlock_Update(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	lighthouseClient := &lighthouse.Client{}
	patches.ApplyMethodReturn(newMockMetaForFirewallRule().client, "UseLighthouseClient", lighthouseClient)

	var updatedRules []*lighthouse.FirewallRule
	patches.ApplyMethodFunc(lighthouseClient, "ModifyFirewallRules", func(request *lighthouse.ModifyFirewallRulesRequest) (*lighthouse.ModifyFirewallRulesResponse, error) {
		updatedRules = request.FirewallRules
		resp := lighthouse.NewModifyFirewallRulesResponse()
		resp.Response = &lighthouse.ModifyFirewallRulesResponseParams{
			RequestId: ptrStr("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(lighthouseClient, "DescribeFirewallRules", func(request *lighthouse.DescribeFirewallRulesRequest) (*lighthouse.DescribeFirewallRulesResponse, error) {
		resp := lighthouse.NewDescribeFirewallRulesResponse()
		resp.Response = &lighthouse.DescribeFirewallRulesResponseParams{
			TotalCount: ptrInt64(1),
			FirewallRuleSet: []*lighthouse.FirewallRuleInfo{
				{
					Protocol:      ptrStr("ICMPv6"),
					Ipv6CidrBlock: ptrStr("fd00::/64"),
				},
			},
			RequestId: ptrStr("fake-request-id"),
		}
		return resp, nil
	})

	meta := newMockMetaForFirewallRule()
	res := svclighthouse.ResourceTencentCloudLighthouseFirewallRule()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"instance_id": "lhins-xxxxxxx",
		"firewall_rules": []interface{}{
			map[string]interface{}{
				"protocol":        "ICMPv6",
				"ipv6_cidr_block": "::/0",
			},
		},
	})
	d.SetId("lhins-xxxxxxx")

	err := d.Set("firewall_rules", []interface{}{
		map[string]interface{}{
			"protocol":        "ICMPv6",
			"ipv6_cidr_block": "fd00::/64",
		},
	})
	assert.NoError(t, err)

	err = res.Update(d, meta)
	assert.NoError(t, err)
	assert.Len(t, updatedRules, 1)
	assert.NotNil(t, updatedRules[0].Ipv6CidrBlock)
	assert.Equal(t, "fd00::/64", *updatedRules[0].Ipv6CidrBlock)

	rules := d.Get("firewall_rules").([]interface{})
	assert.Len(t, rules, 1)
	rule := rules[0].(map[string]interface{})
	assert.Equal(t, "fd00::/64", rule["ipv6_cidr_block"])
}

const testAccLighthouseFirewallRule = tcacctest.DefaultLighthoustVariables + `

resource "tencentcloud_lighthouse_firewall_rule" "firewall_rule" {
  instance_id = var.lighthouse_id
  firewall_rules {
	protocol = "TCP"
	port = "80"
	cidr_block = "10.0.0.1"
	action = "ACCEPT"
	firewall_rule_description = "description 1"
  }
  firewall_rules {
	protocol = "TCP"
	port = "80"
	cidr_block = "10.0.0.2"
	action = "ACCEPT"
	firewall_rule_description = "description 2"
  }
}
`

const testAccLighthouseFirewallRuleUpdate = tcacctest.DefaultLighthoustVariables + `

resource "tencentcloud_lighthouse_firewall_rule" "firewall_rule" {
  instance_id = var.lighthouse_id
  firewall_rules {
	protocol = "TCP"
	port = "80"
	cidr_block = "10.0.0.1"
	action = "ACCEPT"
	firewall_rule_description = "description 1"
  }
  firewall_rules {
	protocol = "TCP"
	port = "80"
	cidr_block = "10.0.0.3"
	action = "ACCEPT"
	firewall_rule_description = "description 2"
  }
}
`
