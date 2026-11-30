package cdwdoris_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	cdwdorisv20211228 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cdwdoris/v20211228"

	cdwdoris "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cdwdoris"
)

// specAttrMap builds the flat state attribute map for one spec (fe_spec/be_spec).
func specAttrMap(prefix, specName string, count int) map[string]string {
	return map[string]string{
		prefix + ".#":             "1",
		prefix + ".0.count":       strconvInt(count),
		prefix + ".0.spec_name":   specName,
		prefix + ".0.disk_size":   "200",
		prefix + ".0.del_hosts.#": "0",
	}
}

func strconvInt(i int) string {
	return fmt.Sprintf("%d", i)
}

// specDiff builds an InstanceDiff that changes one spec's count (and optionally
// spec_name / del_hosts) from the old value to the new value.
func specDiff(prefix, oldSpecName, newSpecName string, oldCount, newCount int, newDelHosts []string) *terraform.InstanceDiff {
	diff := terraform.NewInstanceDiff()
	diff.Attributes[prefix+".#"] = &terraform.ResourceAttrDiff{Old: "1", New: "1"}
	diff.Attributes[prefix+".0.disk_size"] = &terraform.ResourceAttrDiff{Old: "200", New: "200"}
	diff.Attributes[prefix+".0.spec_name"] = &terraform.ResourceAttrDiff{Old: oldSpecName, New: newSpecName}
	diff.Attributes[prefix+".0.count"] = &terraform.ResourceAttrDiff{Old: strconvInt(oldCount), New: strconvInt(newCount)}
	delHostsNew := "0"
	if len(newDelHosts) > 0 {
		delHostsNew = strconvInt(len(newDelHosts))
	}
	diff.Attributes[prefix+".0.del_hosts.#"] = &terraform.ResourceAttrDiff{Old: "0", New: delHostsNew}
	for i, ip := range newDelHosts {
		diff.Attributes[prefix+".0.del_hosts."+strconvInt(i)] = &terraform.ResourceAttrDiff{Old: "", New: ip}
	}
	return diff
}

func specDiffMeta() map[string]interface{} {
	timeout := &schema.ResourceTimeout{Update: ptrDuration(10 * time.Minute)}
	meta := map[string]interface{}{}
	_ = timeout.DiffEncode(&terraform.InstanceDiff{Meta: meta})
	return meta
}

func ptrDuration(d time.Duration) *time.Duration {
	return &d
}

func mockSpecUpdateApis(patches *gomonkey.Patches, scaleOutCalled, reduceCalled, scaleUpCalled *bool,
	capturedDelHosts *[]*string, capturedType *string, capturedNodeCount *uint64, capturedSpecName *string,
	nodes []*cdwdorisv20211228.InstanceNode) {

	cdwdorisClient := &cdwdorisv20211228.Client{}
	patches.ApplyMethodReturn(newMockMetaCdwdoris().client, "UseCdwdorisV20211228Client", cdwdorisClient)

	patches.ApplyMethodFunc(cdwdorisClient, "ScaleOutInstanceWithContext", func(_ context.Context, request *cdwdorisv20211228.ScaleOutInstanceRequest) (*cdwdorisv20211228.ScaleOutInstanceResponse, error) {
		*scaleOutCalled = true
		*capturedType = *request.Type
		*capturedNodeCount = *request.NodeCount
		flowId := "flow-1"
		resp := cdwdorisv20211228.NewScaleOutInstanceResponse()
		resp.Response = &cdwdorisv20211228.ScaleOutInstanceResponseParams{
			FlowId:    &flowId,
			RequestId: ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(cdwdorisClient, "ReduceInstanceWithContext", func(_ context.Context, request *cdwdorisv20211228.ReduceInstanceRequest) (*cdwdorisv20211228.ReduceInstanceResponse, error) {
		*reduceCalled = true
		*capturedDelHosts = request.DelHosts
		*capturedType = *request.Type
		flowId := "flow-1"
		resp := cdwdorisv20211228.NewReduceInstanceResponse()
		resp.Response = &cdwdorisv20211228.ReduceInstanceResponseParams{
			FlowId:    &flowId,
			RequestId: ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	patches.ApplyMethodFunc(cdwdorisClient, "ScaleUpInstanceWithContext", func(_ context.Context, request *cdwdorisv20211228.ScaleUpInstanceRequest) (*cdwdorisv20211228.ScaleUpInstanceResponse, error) {
		*scaleUpCalled = true
		*capturedSpecName = *request.SpecName
		*capturedType = *request.Type
		flowId := "flow-1"
		resp := cdwdorisv20211228.NewScaleUpInstanceResponse()
		resp.Response = &cdwdorisv20211228.ScaleUpInstanceResponseParams{
			FlowId:    &flowId,
			RequestId: ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	// wait loop after spec change
	patches.ApplyMethodFunc(cdwdorisClient, "DescribeInstanceStateWithContext", func(_ context.Context, request *cdwdorisv20211228.DescribeInstanceStateRequest) (*cdwdorisv20211228.DescribeInstanceStateResponse, error) {
		state := "Serving"
		resp := cdwdorisv20211228.NewDescribeInstanceStateResponse()
		resp.Response = &cdwdorisv20211228.DescribeInstanceStateResponseParams{
			InstanceState: &state,
			RequestId:     ptrStringCdwdoris("fake-request-id"),
		}
		return resp, nil
	})

	if nodes != nil {
		patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisInstanceNodesByFilter", func(_ context.Context, param map[string]interface{}) ([]*cdwdorisv20211228.InstanceNode, []*string, error) {
			return nodes, nil, nil
		})
	}

	// final Read inside Update: return empty info so the in-memory state stays untouched
	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisInstanceById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.InstanceInfo, error) {
		return &cdwdorisv20211228.InstanceInfo{}, nil
	})

	patches.ApplyMethodFunc(&cdwdoris.CdwdorisService{}, "DescribeCdwdorisWorkloadGroupsById", func(_ context.Context, instanceId string) (*cdwdorisv20211228.DescribeWorkloadGroupResponseParams, error) {
		return &cdwdorisv20211228.DescribeWorkloadGroupResponseParams{}, nil
	})
}

// applySpecUpdate drives one spec change through the real Resource.Apply path,
// so Update sees a genuine ResourceData (real GetChange/HasChange/timeouts).
func applySpecUpdate(t *testing.T, res *schema.Resource, key, oldSpecName, newSpecName string, oldCount, newCount int, newDelHosts []string) *terraform.InstanceState {
	oldState := &terraform.InstanceState{
		ID:         "cdwdoris-spec-123",
		Attributes: specAttrMap(key, oldSpecName, oldCount),
	}
	diff := specDiff(key, oldSpecName, newSpecName, oldCount, newCount, newDelHosts)
	diff.Meta = specDiffMeta()

	newState, diags := res.Apply(context.Background(), oldState, diff, newMockMetaCdwdoris())
	assert.False(t, diags.HasError(), "apply diff: %v", diags)
	return newState
}

func TestAccCdwdorisInstance_ScaleOutFeSpec(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	var scaleOutCalled, reduceCalled, scaleUpCalled bool
	var capturedType string
	var capturedNodeCount uint64
	var capturedSpecName string

	mockSpecUpdateApis(patches, &scaleOutCalled, &reduceCalled, &scaleUpCalled, nil, &capturedType, &capturedNodeCount, &capturedSpecName, nil)

	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	// old count 3 -> new count 5, spec name unchanged
	applySpecUpdate(t, res, "fe_spec", "S_4_16_P", "S_4_16_P", 3, 5, nil)

	assert.True(t, scaleOutCalled)
	assert.False(t, reduceCalled)
	assert.False(t, scaleUpCalled)
	assert.Equal(t, "FE", capturedType)
	assert.Equal(t, uint64(5), capturedNodeCount)
}

func TestAccCdwdorisInstance_ScaleOutBeSpec(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	var scaleOutCalled, reduceCalled, scaleUpCalled bool
	var capturedType string
	var capturedNodeCount uint64
	var capturedSpecName string

	mockSpecUpdateApis(patches, &scaleOutCalled, &reduceCalled, &scaleUpCalled, nil, &capturedType, &capturedNodeCount, &capturedSpecName, nil)

	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	// old count 3 -> new count 5 on be_spec, Type should be BE
	applySpecUpdate(t, res, "be_spec", "S_4_16_P", "S_4_16_P", 3, 5, nil)

	assert.True(t, scaleOutCalled)
	assert.False(t, reduceCalled)
	assert.False(t, scaleUpCalled)
	assert.Equal(t, "BE", capturedType)
	assert.Equal(t, uint64(5), capturedNodeCount)
}

func TestAccCdwdorisInstance_ScaleInFeSpecWithDelHosts(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	var scaleOutCalled, reduceCalled, scaleUpCalled bool
	var capturedType string
	var capturedNodeCount uint64
	var capturedSpecName string
	var capturedDelHosts []*string

	mockSpecUpdateApis(patches, &scaleOutCalled, &reduceCalled, &scaleUpCalled, &capturedDelHosts, &capturedType, &capturedNodeCount, &capturedSpecName, nil)

	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	// old count 5 -> new count 3, del_hosts specified, ReduceInstance uses them directly
	applySpecUpdate(t, res, "fe_spec", "S_4_16_P", "S_4_16_P", 5, 3, []string{"10.0.0.1", "10.0.0.2"})

	assert.True(t, reduceCalled)
	assert.False(t, scaleOutCalled)
	assert.False(t, scaleUpCalled)
	assert.Equal(t, "FE", capturedType)
	assert.Len(t, capturedDelHosts, 2)
	assert.Equal(t, "10.0.0.1", *capturedDelHosts[0])
	assert.Equal(t, "10.0.0.2", *capturedDelHosts[1])
}

func TestAccCdwdorisInstance_ScaleInBeSpecAutoDelHosts(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	var scaleOutCalled, reduceCalled, scaleUpCalled bool
	var capturedType string
	var capturedNodeCount uint64
	var capturedSpecName string
	var capturedDelHosts []*string

	nodes := make([]*cdwdorisv20211228.InstanceNode, 0, 5)
	for i := 1; i <= 5; i++ {
		nodes = append(nodes, &cdwdorisv20211228.InstanceNode{
			Ip: ptrStringCdwdoris(fmt.Sprintf("10.0.0.%d", i)),
		})
	}

	mockSpecUpdateApis(patches, &scaleOutCalled, &reduceCalled, &scaleUpCalled, &capturedDelHosts, &capturedType, &capturedNodeCount, &capturedSpecName, nodes)

	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	// old count 5 -> new count 3, no del_hosts: auto fetch node IPs and remove the last 2
	applySpecUpdate(t, res, "be_spec", "S_4_16_P", "S_4_16_P", 5, 3, nil)

	assert.True(t, reduceCalled)
	assert.False(t, scaleOutCalled)
	assert.False(t, scaleUpCalled)
	assert.Equal(t, "BE", capturedType)
	assert.Len(t, capturedDelHosts, 2)
}

func TestAccCdwdorisInstance_ModifyFeSpecName(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	var scaleOutCalled, reduceCalled, scaleUpCalled bool
	var capturedType string
	var capturedNodeCount uint64
	var capturedSpecName string

	mockSpecUpdateApis(patches, &scaleOutCalled, &reduceCalled, &scaleUpCalled, nil, &capturedType, &capturedNodeCount, &capturedSpecName, nil)

	res := cdwdoris.ResourceTencentCloudCdwdorisInstance()
	// spec name changed only: ScaleUpInstance called, no scale out / scale in
	applySpecUpdate(t, res, "fe_spec", "S_4_16_P", "S_8_32_P", 3, 3, nil)

	assert.True(t, scaleUpCalled)
	assert.False(t, scaleOutCalled)
	assert.False(t, reduceCalled)
	assert.Equal(t, "FE", capturedType)
	assert.Equal(t, "S_8_32_P", capturedSpecName)
}
