package tione_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

func tioneBillingResourceGroupStr(s string) *string    { return &s }
func tioneBillingResourceGroupBool(v bool) *bool       { return &v }
func tioneBillingResourceGroupUint64(v uint64) *uint64 { return &v }

// tioneBillingResourceGroupSchema returns the framework data source schema
// used to build the raw config/state value.
func tioneBillingResourceGroupSchema(t *testing.T) schema.Schema {
	d := svtione.NewTioneBillingResourceGroupDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// tioneBillingResourceGroupFilterType builds the tftypes.Object type for a
// filters element.
func tioneBillingResourceGroupFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":     tftypes.String,
			"values":   tftypes.List{ElementType: tftypes.String},
			"negative": tftypes.Bool,
			"fuzzy":    tftypes.Bool,
		},
	}
}

// tioneBillingResourceGroupGpuDetailType builds the tftypes.Object type for a
// real_gpu_detail_set element.
func tioneBillingResourceGroupGpuDetailType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":  tftypes.String,
			"value": tftypes.Number,
		},
	}
}

// tioneBillingResourceGroupResourceInfoType builds the tftypes.Object type
// for the used/total/available resource objects.
func tioneBillingResourceGroupResourceInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"cpu":                 tftypes.Number,
			"memory":              tftypes.Number,
			"gpu":                 tftypes.Number,
			"gpu_type":            tftypes.String,
			"real_gpu":            tftypes.Number,
			"real_gpu_detail_set": tftypes.List{ElementType: tioneBillingResourceGroupGpuDetailType()},
			"enable_rdma":         tftypes.Bool,
			"rdma_number":         tftypes.Number,
			"root_disk":           tftypes.Number,
			"data_disk":           tftypes.Number,
			"rdma":                tftypes.Number,
		},
	}
}

// tioneBillingResourceGroupRepairTaskInfoType builds the tftypes.Object type
// for a repair_task_info element.
func tioneBillingResourceGroupRepairTaskInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"task_id":        tftypes.String,
			"task_type_id":   tftypes.Number,
			"task_type_name": tftypes.String,
			"create_time":    tftypes.String,
			"task_detail":    tftypes.String,
			"product":        tftypes.String,
		},
	}
}

// tioneBillingResourceGroupItemType builds the tftypes.Object type for an
// instance_set element.
func tioneBillingResourceGroupItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"instance_id":        tftypes.String,
			"used_resource":      tioneBillingResourceGroupResourceInfoType(),
			"total_resource":     tioneBillingResourceGroupResourceInfoType(),
			"instance_status":    tftypes.String,
			"sub_uin":            tftypes.String,
			"create_time":        tftypes.String,
			"expire_time":        tftypes.String,
			"auto_renew_flag":    tftypes.String,
			"spec_id":            tftypes.String,
			"spec_alias":         tftypes.String,
			"spec_features":      tftypes.List{ElementType: tftypes.String},
			"cvm_instance_id":    tftypes.String,
			"err_code":           tftypes.String,
			"err_msg":            tftypes.String,
			"available_resource": tioneBillingResourceGroupResourceInfoType(),
			"instance_ip":        tftypes.String,
			"instance_name":      tftypes.String,
			"cvm_instance_type":  tftypes.String,
			"auto_renew":         tftypes.Bool,
			"isolated":           tftypes.Bool,
			"repair_task_info":   tioneBillingResourceGroupRepairTaskInfoType(),
			"zone_name":          tftypes.String,
		},
	}
}

// tioneBillingResourceGroupRootType builds the tftypes.Object type for the
// data source root, mirroring every schema attribute.
func tioneBillingResourceGroupRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                     tftypes.String,
			"resource_group_id":      tftypes.String,
			"ti_project_id":          tftypes.String,
			"order":                  tftypes.String,
			"order_field":            tftypes.String,
			"filters":                tftypes.List{ElementType: tioneBillingResourceGroupFilterType()},
			"instance_set":           tftypes.List{ElementType: tioneBillingResourceGroupItemType()},
			"resource_group_sw_type": tftypes.String,
		},
	}
}

// buildTioneBillingResourceGroupRawValue builds the raw config value with the
// given query inputs; every other attribute is unset (nil).
func buildTioneBillingResourceGroupRawValue(withFilters bool) tftypes.Value {
	var filtersVal tftypes.Value
	if withFilters {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneBillingResourceGroupFilterType()}, []tftypes.Value{
			tftypes.NewValue(tioneBillingResourceGroupFilterType(), map[string]tftypes.Value{
				"name":     tftypes.NewValue(tftypes.String, "InstanceId"),
				"values":   tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "ins-xxxxxxxx")}),
				"negative": tftypes.NewValue(tftypes.Bool, false),
				"fuzzy":    tftypes.NewValue(tftypes.Bool, true),
			}),
		})
	} else {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneBillingResourceGroupFilterType()}, nil)
	}

	attrs := map[string]tftypes.Value{
		"id":                     tftypes.NewValue(tftypes.String, nil),
		"resource_group_id":      tftypes.NewValue(tftypes.String, "ersg-8jpj27jc"),
		"ti_project_id":          tftypes.NewValue(tftypes.String, "0"),
		"order":                  tftypes.NewValue(tftypes.String, "DESC"),
		"order_field":            tftypes.NewValue(tftypes.String, "CreateTime"),
		"filters":                filtersVal,
		"instance_set":           tftypes.NewValue(tftypes.List{ElementType: tioneBillingResourceGroupItemType()}, nil),
		"resource_group_sw_type": tftypes.NewValue(tftypes.String, nil),
	}

	return tftypes.NewValue(tioneBillingResourceGroupRootType(), attrs)
}

// setTioneBillingResourceGroupClient injects a mock connectivity client into
// the data source instance via the Configure method.
func setTioneBillingResourceGroupClient(d *svtione.TioneBillingResourceGroupDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTioneBillingResourceGroupReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTioneBillingResourceGroupReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// tioneBillingResourceGroupFakeResourceInfo builds a fake SDK resource info.
func tioneBillingResourceGroupFakeResourceInfo() *tionev20211111.ResourceInfo {
	return &tionev20211111.ResourceInfo{
		Cpu:     tioneBillingResourceGroupUint64(1000),
		Memory:  tioneBillingResourceGroupUint64(2048),
		Gpu:     tioneBillingResourceGroupUint64(100),
		GpuType: tioneBillingResourceGroupStr("T4"),
		RealGpu: tioneBillingResourceGroupUint64(25),
		RealGpuDetailSet: []*tionev20211111.GpuDetail{
			{
				Name:  tioneBillingResourceGroupStr("T4"),
				Value: tioneBillingResourceGroupUint64(100),
			},
		},
		EnableRDMA: tioneBillingResourceGroupBool(false),
		RdmaNumber: tioneBillingResourceGroupUint64(0),
		RootDisk:   tioneBillingResourceGroupUint64(50),
		DataDisk:   tioneBillingResourceGroupUint64(100),
		Rdma:       tioneBillingResourceGroupUint64(0),
	}
}

// TestTioneBillingResourceGroup_MetadataAndSchema validates metadata and
// schema definition.
func TestTioneBillingResourceGroup_MetadataAndSchema(t *testing.T) {
	d := svtione.NewTioneBillingResourceGroupDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_tione_billing_resource_group", metaResp.TypeName)

	sch := tioneBillingResourceGroupSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["resource_group_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["ti_project_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["order"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["order_field"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["resource_group_sw_type"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["instance_set"].(schema.ListNestedAttribute).Computed)

	filterNested := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filterNested["name"].(schema.StringAttribute).Optional)
	assert.True(t, filterNested["values"].(schema.ListAttribute).Optional)
	assert.True(t, filterNested["negative"].(schema.BoolAttribute).Optional)
	assert.True(t, filterNested["fuzzy"].(schema.BoolAttribute).Optional)

	itemNested := attrs["instance_set"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, itemNested["instance_id"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["used_resource"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, itemNested["total_resource"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, itemNested["available_resource"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, itemNested["spec_features"].(schema.ListAttribute).Computed)
	assert.True(t, itemNested["auto_renew"].(schema.BoolAttribute).Computed)
	assert.True(t, itemNested["isolated"].(schema.BoolAttribute).Computed)
	assert.True(t, itemNested["repair_task_info"].(schema.SingleNestedAttribute).Computed)

	usedResourceNested := itemNested["used_resource"].(schema.SingleNestedAttribute).Attributes
	assert.True(t, usedResourceNested["cpu"].(schema.Int64Attribute).Computed)
	assert.True(t, usedResourceNested["real_gpu_detail_set"].(schema.ListNestedAttribute).Computed)
	assert.True(t, usedResourceNested["enable_rdma"].(schema.BoolAttribute).Computed)

	repairTaskNested := itemNested["repair_task_info"].(schema.SingleNestedAttribute).Attributes
	assert.True(t, repairTaskNested["task_id"].(schema.StringAttribute).Computed)
	assert.True(t, repairTaskNested["task_type_id"].(schema.Int64Attribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTioneBillingResourceGroup_ReadBasic tests a successful read with query
// inputs and asserts every leaf field is read back.
func TestTioneBillingResourceGroup_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroup", func(request *tionev20211111.DescribeBillingResourceGroupRequest) (*tionev20211111.DescribeBillingResourceGroupResponse, error) {
		if request.ResourceGroupId == nil || *request.ResourceGroupId != "ersg-8jpj27jc" {
			t.Errorf("expected resource_group_id to be passed to the API request, got %v", request.ResourceGroupId)
		}
		if request.TiProjectId == nil || *request.TiProjectId != "0" {
			t.Errorf("expected ti_project_id 0, got %v", request.TiProjectId)
		}
		if request.Order == nil || *request.Order != "DESC" {
			t.Errorf("expected order DESC, got %v", request.Order)
		}
		if request.OrderField == nil || *request.OrderField != "CreateTime" {
			t.Errorf("expected order_field CreateTime, got %v", request.OrderField)
		}
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter, got %d", len(request.Filters))
		}
		if request.Filters[0].Name == nil || *request.Filters[0].Name != "InstanceId" {
			t.Errorf("expected filter name InstanceId, got %v", request.Filters[0].Name)
		}
		if len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "ins-xxxxxxxx" {
			t.Errorf("expected filter values [ins-xxxxxxxx], got %v", request.Filters[0].Values)
		}
		if request.Filters[0].Fuzzy == nil || !*request.Filters[0].Fuzzy {
			t.Errorf("expected filter fuzzy true, got %v", request.Filters[0].Fuzzy)
		}
		if request.Filters[0].Negative == nil || *request.Filters[0].Negative {
			t.Errorf("expected filter negative false, got %v", request.Filters[0].Negative)
		}

		return &tionev20211111.DescribeBillingResourceGroupResponse{Response: &tionev20211111.DescribeBillingResourceGroupResponseParams{
			TotalCount: tioneBillingResourceGroupUint64(1),
			InstanceSet: []*tionev20211111.Instance{
				{
					InstanceId:        tioneBillingResourceGroupStr("ersg-node-12345"),
					UsedResource:      tioneBillingResourceGroupFakeResourceInfo(),
					TotalResource:     tioneBillingResourceGroupFakeResourceInfo(),
					InstanceStatus:    tioneBillingResourceGroupStr("RUNNING"),
					SubUin:            tioneBillingResourceGroupStr("100014761913"),
					CreateTime:        tioneBillingResourceGroupStr("2021-12-01 12:00:00"),
					ExpireTime:        tioneBillingResourceGroupStr("2021-12-11 12:00:00"),
					AutoRenewFlag:     tioneBillingResourceGroupStr("NOTIFY_AND_AUTO_RENEW"),
					SpecId:            tioneBillingResourceGroupStr("sp-12345"),
					SpecAlias:         tioneBillingResourceGroupStr("tf-test-spec"),
					SpecFeatures:      []*string{tioneBillingResourceGroupStr("feature-a")},
					CvmInstanceId:     tioneBillingResourceGroupStr("cvm-12345"),
					ErrCode:           tioneBillingResourceGroupStr(""),
					ErrMsg:            tioneBillingResourceGroupStr(""),
					AvailableResource: tioneBillingResourceGroupFakeResourceInfo(),
					InstanceIP:        tioneBillingResourceGroupStr("10.0.0.1"),
					InstanceName:      tioneBillingResourceGroupStr("tf-test-node"),
					CvmInstanceType:   tioneBillingResourceGroupStr("TI.GN10.2XLARGE40.POST"),
					AutoRenew:         tioneBillingResourceGroupBool(true),
					Isolated:          tioneBillingResourceGroupBool(false),
					RepairTaskInfo: &tionev20211111.RepairTaskInfo{
						TaskId:       tioneBillingResourceGroupStr("repair-12345"),
						TaskTypeId:   tioneBillingResourceGroupUint64(101),
						TaskTypeName: tioneBillingResourceGroupStr("tf-test-task-type"),
						CreateTime:   tioneBillingResourceGroupStr("2021-12-02 12:00:00"),
						TaskDetail:   tioneBillingResourceGroupStr("tf-test-task-detail"),
						Product:      tioneBillingResourceGroupStr("CVM"),
					},
					ZoneName: tioneBillingResourceGroupStr("ap-guangzhou-1"),
				},
			},
			ResourceGroupSWType: tioneBillingResourceGroupStr("NORMAL"),
			RequestId:           tioneBillingResourceGroupStr("fake-request-id"),
		}}, nil
	})

	ds := svtione.NewTioneBillingResourceGroupDataSource().(*svtione.TioneBillingResourceGroupDataSource)
	setTioneBillingResourceGroupClient(ds, client)

	sch := tioneBillingResourceGroupSchema(t)
	raw := buildTioneBillingResourceGroupRawValue(true)
	req := newTioneBillingResourceGroupReadRequest(sch, raw)
	resp := newTioneBillingResourceGroupReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneBillingResourceGroupDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())

	assert.Equal(t, "NORMAL", result.ResourceGroupSWType.ValueString())

	assert.False(t, result.InstanceSet.IsNull())

	var items []svtione.TioneBillingResourceGroupItemModel
	resp.Diagnostics.Append(result.InstanceSet.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	assert.Equal(t, "ersg-node-12345", items[0].InstanceId.ValueString())
	assert.Equal(t, "RUNNING", items[0].InstanceStatus.ValueString())
	assert.Equal(t, "100014761913", items[0].SubUin.ValueString())
	assert.Equal(t, "2021-12-01 12:00:00", items[0].CreateTime.ValueString())
	assert.Equal(t, "2021-12-11 12:00:00", items[0].ExpireTime.ValueString())
	assert.Equal(t, "NOTIFY_AND_AUTO_RENEW", items[0].AutoRenewFlag.ValueString())
	assert.Equal(t, "sp-12345", items[0].SpecId.ValueString())
	assert.Equal(t, "tf-test-spec", items[0].SpecAlias.ValueString())
	assert.Equal(t, "cvm-12345", items[0].CvmInstanceId.ValueString())
	assert.Equal(t, "10.0.0.1", items[0].InstanceIP.ValueString())
	assert.Equal(t, "tf-test-node", items[0].InstanceName.ValueString())
	assert.Equal(t, "TI.GN10.2XLARGE40.POST", items[0].CvmInstanceType.ValueString())
	assert.True(t, items[0].AutoRenew.ValueBool())
	assert.False(t, items[0].Isolated.ValueBool())
	assert.Equal(t, "ap-guangzhou-1", items[0].ZoneName.ValueString())

	assert.False(t, items[0].SpecFeatures.IsNull())
	var specFeatures []types.String
	resp.Diagnostics.Append(items[0].SpecFeatures.ElementsAs(context.Background(), &specFeatures, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, specFeatures, 1)
	assert.Equal(t, "feature-a", specFeatures[0].ValueString())

	// used_resource leaves.
	var usedResource svtione.TioneBillingResourceGroupResourceInfoModel
	resp.Diagnostics.Append(items[0].UsedResource.As(context.Background(), &usedResource, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, int64(1000), usedResource.Cpu.ValueInt64())
	assert.Equal(t, int64(2048), usedResource.Memory.ValueInt64())
	assert.Equal(t, int64(100), usedResource.Gpu.ValueInt64())
	assert.Equal(t, "T4", usedResource.GpuType.ValueString())
	assert.Equal(t, int64(25), usedResource.RealGpu.ValueInt64())
	assert.False(t, usedResource.EnableRDMA.ValueBool())
	assert.Equal(t, int64(50), usedResource.RootDisk.ValueInt64())
	assert.Equal(t, int64(100), usedResource.DataDisk.ValueInt64())

	var gpuDetails []svtione.TioneBillingResourceGroupGpuDetailModel
	resp.Diagnostics.Append(usedResource.RealGpuDetailSet.ElementsAs(context.Background(), &gpuDetails, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, gpuDetails, 1)
	assert.Equal(t, "T4", gpuDetails[0].Name.ValueString())
	assert.Equal(t, int64(100), gpuDetails[0].Value.ValueInt64())

	// total_resource is present as well.
	assert.False(t, items[0].TotalResource.IsNull())

	// repair_task_info leaves.
	var repairTaskInfo svtione.TioneBillingResourceGroupRepairTaskInfoModel
	resp.Diagnostics.Append(items[0].RepairTaskInfo.As(context.Background(), &repairTaskInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "repair-12345", repairTaskInfo.TaskId.ValueString())
	assert.Equal(t, int64(101), repairTaskInfo.TaskTypeId.ValueInt64())
	assert.Equal(t, "tf-test-task-type", repairTaskInfo.TaskTypeName.ValueString())
	assert.Equal(t, "2021-12-02 12:00:00", repairTaskInfo.CreateTime.ValueString())
	assert.Equal(t, "tf-test-task-detail", repairTaskInfo.TaskDetail.ValueString())
	assert.Equal(t, "CVM", repairTaskInfo.Product.ValueString())
}

// TestTioneBillingResourceGroup_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an
// empty list.
func TestTioneBillingResourceGroup_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroup", func(request *tionev20211111.DescribeBillingResourceGroupRequest) (*tionev20211111.DescribeBillingResourceGroupResponse, error) {
		return &tionev20211111.DescribeBillingResourceGroupResponse{Response: &tionev20211111.DescribeBillingResourceGroupResponseParams{}}, nil
	})

	ds := svtione.NewTioneBillingResourceGroupDataSource().(*svtione.TioneBillingResourceGroupDataSource)
	setTioneBillingResourceGroupClient(ds, client)

	sch := tioneBillingResourceGroupSchema(t)
	raw := buildTioneBillingResourceGroupRawValue(false)
	req := newTioneBillingResourceGroupReadRequest(sch, raw)
	resp := newTioneBillingResourceGroupReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneBillingResourceGroupDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.InstanceSet.IsNull())

	var items []svtione.TioneBillingResourceGroupItemModel
	resp.Diagnostics.Append(result.InstanceSet.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTioneBillingResourceGroup_ReadApiError covers an API-level failure: the
// error must surface through diagnostics instead of silently persisting empty
// state.
func TestTioneBillingResourceGroup_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroup", func(request *tionev20211111.DescribeBillingResourceGroupRequest) (*tionev20211111.DescribeBillingResourceGroupResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svtione.NewTioneBillingResourceGroupDataSource().(*svtione.TioneBillingResourceGroupDataSource)
	setTioneBillingResourceGroupClient(ds, client)

	sch := tioneBillingResourceGroupSchema(t)
	raw := buildTioneBillingResourceGroupRawValue(false)
	req := newTioneBillingResourceGroupReadRequest(sch, raw)
	resp := newTioneBillingResourceGroupReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTioneBillingResourceGroupService_ReadAllPages verifies that the service
// layer loops through every page with the fixed page size and returns the
// complete set (the total count stays internal).
func TestTioneBillingResourceGroupService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	callCount := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroup", func(request *tionev20211111.DescribeBillingResourceGroupRequest) (*tionev20211111.DescribeBillingResourceGroupResponse, error) {
		callCount++
		// The service must drive pagination itself with the page size 100.
		if request.Limit == nil || *request.Limit != 100 {
			t.Errorf("expected Limit 100 on call %d, got %v", callCount, request.Limit)
		}
		var offset uint64
		if request.Offset != nil {
			offset = *request.Offset
		}
		switch callCount {
		case 1:
			if offset != 0 {
				t.Errorf("expected offset 0 on first call, got %d", offset)
			}
			instances := make([]*tionev20211111.Instance, 0, 100)
			for i := 0; i < 100; i++ {
				instances = append(instances, &tionev20211111.Instance{
					InstanceId:     tioneBillingResourceGroupStr(fmt.Sprintf("ersg-node-page1-%d", i)),
					InstanceStatus: tioneBillingResourceGroupStr("RUNNING"),
				})
			}

			return &tionev20211111.DescribeBillingResourceGroupResponse{Response: &tionev20211111.DescribeBillingResourceGroupResponseParams{
				TotalCount:          tioneBillingResourceGroupUint64(101),
				InstanceSet:         instances,
				ResourceGroupSWType: tioneBillingResourceGroupStr("NORMAL"),
				RequestId:           tioneBillingResourceGroupStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &tionev20211111.DescribeBillingResourceGroupResponse{Response: &tionev20211111.DescribeBillingResourceGroupResponseParams{
				TotalCount:          tioneBillingResourceGroupUint64(101),
				InstanceSet:         []*tionev20211111.Instance{{InstanceId: tioneBillingResourceGroupStr("ersg-node-page2-0"), InstanceStatus: tioneBillingResourceGroupStr("RUNNING")}},
				ResourceGroupSWType: tioneBillingResourceGroupStr("NORMAL"),
				RequestId:           tioneBillingResourceGroupStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &tionev20211111.DescribeBillingResourceGroupResponse{}, nil
		}
	})

	service := svtione.NewTioneService(client)
	describeBillingResourceGroupRequest := tionev20211111.NewDescribeBillingResourceGroupRequest()
	describeBillingResourceGroupRequest.ResourceGroupId = tioneBillingResourceGroupStr("ersg-8jpj27jc")

	instances, resourceGroupSWType, err := service.DescribeBillingResourceGroup(context.Background(), describeBillingResourceGroupRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(instances) != 101 {
		t.Fatalf("expected 101 instances across pages, got %d", len(instances))
	}
	if instances[0].InstanceId == nil || *instances[0].InstanceId != "ersg-node-page1-0" {
		t.Errorf("unexpected first instance id: %v", instances[0].InstanceId)
	}
	if instances[100].InstanceId == nil || *instances[100].InstanceId != "ersg-node-page2-0" {
		t.Errorf("unexpected last instance id: %v", instances[100].InstanceId)
	}
	if resourceGroupSWType == nil || *resourceGroupSWType != "NORMAL" {
		t.Errorf("unexpected resource group SW type: %v", resourceGroupSWType)
	}
}
