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

func tioneBillingResourceGroupsStr(s string) *string    { return &s }
func tioneBillingResourceGroupsUint64(v uint64) *uint64 { return &v }
func tioneBillingResourceGroupsBool(v bool) *bool       { return &v }

// tioneBillingResourceGroupsSchema returns the framework data source schema
// used to build the raw config/state value.
func tioneBillingResourceGroupsSchema(t *testing.T) schema.Schema {
	d := svtione.NewTioneBillingResourceGroupsDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// tioneBillingResourceGroupsFilterType builds the tftypes.Object type for a
// filters element.
func tioneBillingResourceGroupsFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":     tftypes.String,
			"values":   tftypes.List{ElementType: tftypes.String},
			"negative": tftypes.Bool,
			"fuzzy":    tftypes.Bool,
		},
	}
}

// tioneBillingResourceGroupsTagFilterType builds the tftypes.Object type for
// a tag_filters element.
func tioneBillingResourceGroupsTagFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":    tftypes.String,
			"tag_values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// tioneBillingResourceGroupsGpuDetailType builds the tftypes.Object type for
// a gpu_detail_set element.
func tioneBillingResourceGroupsGpuDetailType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":  tftypes.String,
			"value": tftypes.Number,
		},
	}
}

// tioneBillingResourceGroupsGroupResourceType builds the tftypes.Object type
// for a used_resource or total_resource element of a resource group.
func tioneBillingResourceGroupsGroupResourceType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"cpu":            tftypes.Number,
			"memory":         tftypes.Number,
			"gpu":            tftypes.Number,
			"gpu_detail_set": tftypes.List{ElementType: tioneBillingResourceGroupsGpuDetailType()},
		},
	}
}

// tioneBillingResourceGroupsResourceInfoType builds the tftypes.Object type
// for a used_resource, total_resource or available_resource element of a
// resource group node.
func tioneBillingResourceGroupsResourceInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"cpu":                 tftypes.Number,
			"memory":              tftypes.Number,
			"gpu":                 tftypes.Number,
			"gpu_type":            tftypes.String,
			"real_gpu":            tftypes.Number,
			"real_gpu_detail_set": tftypes.List{ElementType: tioneBillingResourceGroupsGpuDetailType()},
			"enable_rdma":         tftypes.Bool,
			"rdma_number":         tftypes.Number,
			"root_disk":           tftypes.Number,
			"data_disk":           tftypes.Number,
			"rdma":                tftypes.Number,
		},
	}
}

// tioneBillingResourceGroupsRepairTaskInfoType builds the tftypes.Object type
// for a repair_task_info element.
func tioneBillingResourceGroupsRepairTaskInfoType() tftypes.Object {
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

// tioneBillingResourceGroupsInstanceType builds the tftypes.Object type for
// an instance_set element.
func tioneBillingResourceGroupsInstanceType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"instance_id":        tftypes.String,
			"used_resource":      tioneBillingResourceGroupsResourceInfoType(),
			"total_resource":     tioneBillingResourceGroupsResourceInfoType(),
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
			"available_resource": tioneBillingResourceGroupsResourceInfoType(),
			"instance_ip":        tftypes.String,
			"instance_name":      tftypes.String,
			"cvm_instance_type":  tftypes.String,
			"auto_renew":         tftypes.Bool,
			"isolated":           tftypes.Bool,
			"repair_task_info":   tioneBillingResourceGroupsRepairTaskInfoType(),
			"zone_name":          tftypes.String,
		},
	}
}

// tioneBillingResourceGroupsTagType builds the tftypes.Object type for a
// tag_set element.
func tioneBillingResourceGroupsTagType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":   tftypes.String,
			"tag_value": tftypes.String,
		},
	}
}

// tioneBillingResourceGroupsItemType builds the tftypes.Object type for a
// resource_group_set element.
func tioneBillingResourceGroupsItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"resource_group_id":      tftypes.String,
			"resource_group_name":    tftypes.String,
			"free_instance":          tftypes.Number,
			"total_instance":         tftypes.Number,
			"used_resource":          tioneBillingResourceGroupsGroupResourceType(),
			"total_resource":         tioneBillingResourceGroupsGroupResourceType(),
			"instance_set":           tftypes.List{ElementType: tioneBillingResourceGroupsInstanceType()},
			"tag_set":                tftypes.List{ElementType: tioneBillingResourceGroupsTagType()},
			"resource_group_sw_type": tftypes.String,
		},
	}
}

// tioneBillingResourceGroupsRootType builds the tftypes.Object type for the
// data source root, mirroring every schema attribute.
func tioneBillingResourceGroupsRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                 tftypes.String,
			"ti_project_id":      tftypes.String,
			"search_word":        tftypes.String,
			"filters":            tftypes.List{ElementType: tioneBillingResourceGroupsFilterType()},
			"tag_filters":        tftypes.List{ElementType: tioneBillingResourceGroupsTagFilterType()},
			"resource_group_set": tftypes.List{ElementType: tioneBillingResourceGroupsItemType()},
		},
	}
}

// buildTioneBillingResourceGroupsRawValue builds the raw config value with
// the given query inputs; every other attribute is unset (nil).
func buildTioneBillingResourceGroupsRawValue(withFilters bool) tftypes.Value {
	var filtersVal tftypes.Value
	if withFilters {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneBillingResourceGroupsFilterType()}, []tftypes.Value{
			tftypes.NewValue(tioneBillingResourceGroupsFilterType(), map[string]tftypes.Value{
				"name":     tftypes.NewValue(tftypes.String, "ResourceGroupName"),
				"values":   tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "tf-test-group")}),
				"negative": tftypes.NewValue(tftypes.Bool, false),
				"fuzzy":    tftypes.NewValue(tftypes.Bool, true),
			}),
		})
	} else {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneBillingResourceGroupsFilterType()}, nil)
	}

	var tagFiltersVal tftypes.Value
	if withFilters {
		tagFiltersVal = tftypes.NewValue(tftypes.List{ElementType: tioneBillingResourceGroupsTagFilterType()}, []tftypes.Value{
			tftypes.NewValue(tioneBillingResourceGroupsTagFilterType(), map[string]tftypes.Value{
				"tag_key":    tftypes.NewValue(tftypes.String, "env"),
				"tag_values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "tf-test")}),
			}),
		})
	} else {
		tagFiltersVal = tftypes.NewValue(tftypes.List{ElementType: tioneBillingResourceGroupsTagFilterType()}, nil)
	}

	var searchWord interface{} = nil
	if withFilters {
		searchWord = "tf-test"
	}

	attrs := map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, nil),
		"ti_project_id":      tftypes.NewValue(tftypes.String, "0"),
		"search_word":        tftypes.NewValue(tftypes.String, searchWord),
		"filters":            filtersVal,
		"tag_filters":        tagFiltersVal,
		"resource_group_set": tftypes.NewValue(tftypes.List{ElementType: tioneBillingResourceGroupsItemType()}, nil),
	}

	return tftypes.NewValue(tioneBillingResourceGroupsRootType(), attrs)
}

// setTioneBillingResourceGroupsClient injects a mock connectivity client
// into the data source instance via the Configure method.
func setTioneBillingResourceGroupsClient(d *svtione.TioneBillingResourceGroupsDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTioneBillingResourceGroupsReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTioneBillingResourceGroupsReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTioneBillingResourceGroups_MetadataAndSchema validates metadata and
// schema definition.
func TestTioneBillingResourceGroups_MetadataAndSchema(t *testing.T) {
	d := svtione.NewTioneBillingResourceGroupsDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_tione_billing_resource_groups", metaResp.TypeName)

	sch := tioneBillingResourceGroupsSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["ti_project_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["search_word"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["tag_filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["resource_group_set"].(schema.ListNestedAttribute).Computed)

	filterNested := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filterNested["name"].(schema.StringAttribute).Optional)
	assert.True(t, filterNested["values"].(schema.ListAttribute).Optional)
	assert.True(t, filterNested["negative"].(schema.BoolAttribute).Optional)
	assert.True(t, filterNested["fuzzy"].(schema.BoolAttribute).Optional)

	tagFilterNested := attrs["tag_filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, tagFilterNested["tag_key"].(schema.StringAttribute).Optional)
	assert.True(t, tagFilterNested["tag_values"].(schema.ListAttribute).Optional)

	itemNested := attrs["resource_group_set"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, itemNested["resource_group_id"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["resource_group_name"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["free_instance"].(schema.Int64Attribute).Computed)
	assert.True(t, itemNested["total_instance"].(schema.Int64Attribute).Computed)
	assert.True(t, itemNested["used_resource"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, itemNested["total_resource"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, itemNested["instance_set"].(schema.ListNestedAttribute).Computed)
	assert.True(t, itemNested["tag_set"].(schema.ListNestedAttribute).Computed)
	assert.True(t, itemNested["resource_group_sw_type"].(schema.StringAttribute).Computed)

	instanceNested := itemNested["instance_set"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, instanceNested["instance_id"].(schema.StringAttribute).Computed)
	assert.True(t, instanceNested["used_resource"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, instanceNested["total_resource"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, instanceNested["available_resource"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, instanceNested["spec_features"].(schema.ListAttribute).Computed)
	assert.True(t, instanceNested["repair_task_info"].(schema.SingleNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTioneBillingResourceGroups_ReadBasic tests a successful read with
// query inputs and asserts every leaf field is read back.
func TestTioneBillingResourceGroups_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroups", func(request *tionev20211111.DescribeBillingResourceGroupsRequest) (*tionev20211111.DescribeBillingResourceGroupsResponse, error) {
		if request.TiProjectId == nil || *request.TiProjectId != "0" {
			t.Errorf("expected ti_project_id to be passed to the API request, got %v", request.TiProjectId)
		}
		if request.SearchWord == nil || *request.SearchWord != "tf-test" {
			t.Errorf("expected search word tf-test, got %v", request.SearchWord)
		}
		if request.DontShowInstanceSet == nil || *request.DontShowInstanceSet != true {
			t.Errorf("expected DontShowInstanceSet true, got %v", request.DontShowInstanceSet)
		}
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter, got %d", len(request.Filters))
		}
		if request.Filters[0].Name == nil || *request.Filters[0].Name != "ResourceGroupName" {
			t.Errorf("expected filter name ResourceGroupName, got %v", request.Filters[0].Name)
		}
		if len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "tf-test-group" {
			t.Errorf("expected filter values [tf-test-group], got %v", request.Filters[0].Values)
		}
		if request.Filters[0].Fuzzy == nil || *request.Filters[0].Fuzzy != true {
			t.Errorf("expected filter fuzzy true, got %v", request.Filters[0].Fuzzy)
		}
		if len(request.TagFilters) != 1 {
			t.Fatalf("expected 1 tag filter, got %d", len(request.TagFilters))
		}
		if request.TagFilters[0].TagKey == nil || *request.TagFilters[0].TagKey != "env" {
			t.Errorf("expected tag_key env, got %v", request.TagFilters[0].TagKey)
		}
		if len(request.TagFilters[0].TagValues) != 1 || *request.TagFilters[0].TagValues[0] != "tf-test" {
			t.Errorf("expected tag_values [tf-test], got %v", request.TagFilters[0].TagValues)
		}

		return &tionev20211111.DescribeBillingResourceGroupsResponse{Response: &tionev20211111.DescribeBillingResourceGroupsResponseParams{
			TotalCount: tioneBillingResourceGroupsUint64(1),
			ResourceGroupSet: []*tionev20211111.ResourceGroup{
				{
					ResourceGroupId:   tioneBillingResourceGroupsStr("rsg-123456789"),
					ResourceGroupName: tioneBillingResourceGroupsStr("tf-test-group"),
					FreeInstance:      tioneBillingResourceGroupsUint64(2),
					TotalInstance:     tioneBillingResourceGroupsUint64(3),
					UsedResource: &tionev20211111.GroupResource{
						Cpu:    tioneBillingResourceGroupsUint64(1000),
						Memory: tioneBillingResourceGroupsUint64(2048),
						Gpu:    tioneBillingResourceGroupsUint64(100),
						GpuDetailSet: []*tionev20211111.GpuDetail{
							{Name: tioneBillingResourceGroupsStr("T4"), Value: tioneBillingResourceGroupsUint64(100)},
						},
					},
					TotalResource: &tionev20211111.GroupResource{
						Cpu:    tioneBillingResourceGroupsUint64(4000),
						Memory: tioneBillingResourceGroupsUint64(8192),
						Gpu:    tioneBillingResourceGroupsUint64(400),
						GpuDetailSet: []*tionev20211111.GpuDetail{
							{Name: tioneBillingResourceGroupsStr("V100"), Value: tioneBillingResourceGroupsUint64(400)},
						},
					},
					InstanceSet: nil,
					TagSet: []*tionev20211111.Tag{
						{TagKey: tioneBillingResourceGroupsStr("env"), TagValue: tioneBillingResourceGroupsStr("tf-test")},
					},
				},
			},
			RequestId: tioneBillingResourceGroupsStr("fake-request-id"),
		}}, nil
	})
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroup", func(request *tionev20211111.DescribeBillingResourceGroupRequest) (*tionev20211111.DescribeBillingResourceGroupResponse, error) {
		if request.ResourceGroupId == nil || *request.ResourceGroupId != "rsg-123456789" {
			t.Errorf("expected resource group id rsg-123456789, got %v", request.ResourceGroupId)
		}
		if request.TiProjectId == nil || *request.TiProjectId != "0" {
			t.Errorf("expected ti_project_id 0, got %v", request.TiProjectId)
		}

		return &tionev20211111.DescribeBillingResourceGroupResponse{Response: &tionev20211111.DescribeBillingResourceGroupResponseParams{
			TotalCount:          tioneBillingResourceGroupsUint64(1),
			ResourceGroupSWType: tioneBillingResourceGroupsStr("SW"),
			InstanceSet: []*tionev20211111.Instance{
				{
					InstanceId: tioneBillingResourceGroupsStr("instance-123456789"),
					UsedResource: &tionev20211111.ResourceInfo{
						Cpu:     tioneBillingResourceGroupsUint64(1000),
						Memory:  tioneBillingResourceGroupsUint64(1024),
						Gpu:     tioneBillingResourceGroupsUint64(50),
						GpuType: tioneBillingResourceGroupsStr("T4"),
						RealGpu: tioneBillingResourceGroupsUint64(25),
						RealGpuDetailSet: []*tionev20211111.GpuDetail{
							{Name: tioneBillingResourceGroupsStr("T4"), Value: tioneBillingResourceGroupsUint64(25)},
						},
						EnableRDMA: tioneBillingResourceGroupsBool(false),
						RdmaNumber: tioneBillingResourceGroupsUint64(0),
						RootDisk:   tioneBillingResourceGroupsUint64(50),
						DataDisk:   tioneBillingResourceGroupsUint64(100),
						Rdma:       tioneBillingResourceGroupsUint64(0),
					},
					TotalResource: &tionev20211111.ResourceInfo{
						Cpu:      tioneBillingResourceGroupsUint64(4000),
						Memory:   tioneBillingResourceGroupsUint64(4096),
						Gpu:      tioneBillingResourceGroupsUint64(100),
						GpuType:  tioneBillingResourceGroupsStr("T4"),
						RealGpu:  tioneBillingResourceGroupsUint64(100),
						RootDisk: tioneBillingResourceGroupsUint64(50),
						DataDisk: tioneBillingResourceGroupsUint64(500),
					},
					InstanceStatus: tioneBillingResourceGroupsStr("RUNNING"),
					SubUin:         tioneBillingResourceGroupsStr("100032979603"),
					CreateTime:     tioneBillingResourceGroupsStr("2021-12-01 12:00:00"),
					ExpireTime:     tioneBillingResourceGroupsStr("2021-12-11 12:00:00"),
					AutoRenewFlag:  tioneBillingResourceGroupsStr("NOTIFY_AND_AUTO_RENEW"),
					SpecId:         tioneBillingResourceGroupsStr("spec-123"),
					SpecAlias:      tioneBillingResourceGroupsStr("TI.S.LARGE"),
					SpecFeatures:   []*string{tioneBillingResourceGroupsStr("PostPaid")},
					CvmInstanceId:  tioneBillingResourceGroupsStr("cvm-123456789"),
					AvailableResource: &tionev20211111.ResourceInfo{
						Cpu:    tioneBillingResourceGroupsUint64(3000),
						Memory: tioneBillingResourceGroupsUint64(3072),
						Gpu:    tioneBillingResourceGroupsUint64(50),
					},
					InstanceIP:      tioneBillingResourceGroupsStr("10.0.0.1"),
					InstanceName:    tioneBillingResourceGroupsStr("tf-test-node"),
					CvmInstanceType: tioneBillingResourceGroupsStr("GN7.8XLARGE128"),
					AutoRenew:       tioneBillingResourceGroupsBool(true),
					Isolated:        tioneBillingResourceGroupsBool(false),
					RepairTaskInfo: &tionev20211111.RepairTaskInfo{
						TaskId:       tioneBillingResourceGroupsStr("task-123456789"),
						TaskTypeId:   tioneBillingResourceGroupsUint64(101),
						TaskTypeName: tioneBillingResourceGroupsStr("instance running risk"),
						CreateTime:   tioneBillingResourceGroupsStr("2025-01-01 00:00:00"),
						TaskDetail:   tioneBillingResourceGroupsStr("disk repair"),
						Product:      tioneBillingResourceGroupsStr("CVM"),
					},
					ZoneName: tioneBillingResourceGroupsStr("ap-guangzhou-3"),
				},
			},
			RequestId: tioneBillingResourceGroupsStr("fake-request-id"),
		}}, nil
	})

	ds := svtione.NewTioneBillingResourceGroupsDataSource().(*svtione.TioneBillingResourceGroupsDataSource)
	setTioneBillingResourceGroupsClient(ds, client)

	sch := tioneBillingResourceGroupsSchema(t)
	raw := buildTioneBillingResourceGroupsRawValue(true)
	req := newTioneBillingResourceGroupsReadRequest(sch, raw)
	resp := newTioneBillingResourceGroupsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneBillingResourceGroupsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.ResourceGroupSet.IsNull())

	var items []svtione.TioneBillingResourceGroupsItemModel
	resp.Diagnostics.Append(result.ResourceGroupSet.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	item := items[0]
	assert.Equal(t, "rsg-123456789", item.ResourceGroupId.ValueString())
	assert.Equal(t, "tf-test-group", item.ResourceGroupName.ValueString())
	assert.Equal(t, int64(2), item.FreeInstance.ValueInt64())
	assert.Equal(t, int64(3), item.TotalInstance.ValueInt64())
	assert.Equal(t, "SW", item.ResourceGroupSWType.ValueString())

	var usedResource svtione.TioneBillingResourceGroupsGroupResourceModel
	resp.Diagnostics.Append(item.UsedResource.As(context.Background(), &usedResource, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, int64(1000), usedResource.Cpu.ValueInt64())
	assert.Equal(t, int64(2048), usedResource.Memory.ValueInt64())
	assert.Equal(t, int64(100), usedResource.Gpu.ValueInt64())

	var gpuDetails []svtione.TioneBillingResourceGroupsGpuDetailModel
	resp.Diagnostics.Append(usedResource.GpuDetailSet.ElementsAs(context.Background(), &gpuDetails, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, gpuDetails, 1)
	assert.Equal(t, "T4", gpuDetails[0].Name.ValueString())
	assert.Equal(t, int64(100), gpuDetails[0].Value.ValueInt64())

	var totalResource svtione.TioneBillingResourceGroupsGroupResourceModel
	resp.Diagnostics.Append(item.TotalResource.As(context.Background(), &totalResource, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, int64(4000), totalResource.Cpu.ValueInt64())
	assert.Equal(t, int64(8192), totalResource.Memory.ValueInt64())
	assert.Equal(t, int64(400), totalResource.Gpu.ValueInt64())

	var totalGpuDetails []svtione.TioneBillingResourceGroupsGpuDetailModel
	resp.Diagnostics.Append(totalResource.GpuDetailSet.ElementsAs(context.Background(), &totalGpuDetails, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, totalGpuDetails, 1)
	assert.Equal(t, "V100", totalGpuDetails[0].Name.ValueString())
	assert.Equal(t, int64(400), totalGpuDetails[0].Value.ValueInt64())

	assert.False(t, item.InstanceSet.IsNull())
	var instances []svtione.TioneBillingResourceGroupsInstanceModel
	resp.Diagnostics.Append(item.InstanceSet.ElementsAs(context.Background(), &instances, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, instances, 1)

	instance := instances[0]
	assert.Equal(t, "instance-123456789", instance.InstanceId.ValueString())
	assert.Equal(t, "RUNNING", instance.InstanceStatus.ValueString())
	assert.Equal(t, "100032979603", instance.SubUin.ValueString())
	assert.Equal(t, "2021-12-01 12:00:00", instance.CreateTime.ValueString())
	assert.Equal(t, "2021-12-11 12:00:00", instance.ExpireTime.ValueString())
	assert.Equal(t, "NOTIFY_AND_AUTO_RENEW", instance.AutoRenewFlag.ValueString())
	assert.Equal(t, "spec-123", instance.SpecId.ValueString())
	assert.Equal(t, "TI.S.LARGE", instance.SpecAlias.ValueString())
	assert.Equal(t, "cvm-123456789", instance.CvmInstanceId.ValueString())
	assert.Equal(t, "10.0.0.1", instance.InstanceIP.ValueString())
	assert.Equal(t, "tf-test-node", instance.InstanceName.ValueString())
	assert.Equal(t, "GN7.8XLARGE128", instance.CvmInstanceType.ValueString())
	assert.True(t, instance.AutoRenew.ValueBool())
	assert.False(t, instance.Isolated.ValueBool())
	assert.Equal(t, "ap-guangzhou-3", instance.ZoneName.ValueString())

	var specFeatures []types.String
	resp.Diagnostics.Append(instance.SpecFeatures.ElementsAs(context.Background(), &specFeatures, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, specFeatures, 1)
	assert.Equal(t, "PostPaid", specFeatures[0].ValueString())

	var instanceUsedResource svtione.TioneBillingResourceGroupsResourceInfoModel
	resp.Diagnostics.Append(instance.UsedResource.As(context.Background(), &instanceUsedResource, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, int64(1000), instanceUsedResource.Cpu.ValueInt64())
	assert.Equal(t, int64(1024), instanceUsedResource.Memory.ValueInt64())
	assert.Equal(t, int64(50), instanceUsedResource.Gpu.ValueInt64())
	assert.Equal(t, "T4", instanceUsedResource.GpuType.ValueString())
	assert.Equal(t, int64(25), instanceUsedResource.RealGpu.ValueInt64())
	assert.False(t, instanceUsedResource.EnableRDMA.ValueBool())
	assert.Equal(t, int64(0), instanceUsedResource.RdmaNumber.ValueInt64())
	assert.Equal(t, int64(50), instanceUsedResource.RootDisk.ValueInt64())
	assert.Equal(t, int64(100), instanceUsedResource.DataDisk.ValueInt64())
	assert.Equal(t, int64(0), instanceUsedResource.Rdma.ValueInt64())

	var realGpuDetails []svtione.TioneBillingResourceGroupsGpuDetailModel
	resp.Diagnostics.Append(instanceUsedResource.RealGpuDetailSet.ElementsAs(context.Background(), &realGpuDetails, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, realGpuDetails, 1)
	assert.Equal(t, "T4", realGpuDetails[0].Name.ValueString())
	assert.Equal(t, int64(25), realGpuDetails[0].Value.ValueInt64())

	var instanceTotalResource svtione.TioneBillingResourceGroupsResourceInfoModel
	resp.Diagnostics.Append(instance.TotalResource.As(context.Background(), &instanceTotalResource, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, int64(4000), instanceTotalResource.Cpu.ValueInt64())
	assert.Equal(t, int64(4096), instanceTotalResource.Memory.ValueInt64())
	assert.Equal(t, int64(100), instanceTotalResource.Gpu.ValueInt64())
	assert.Equal(t, int64(500), instanceTotalResource.DataDisk.ValueInt64())

	var instanceAvailableResource svtione.TioneBillingResourceGroupsResourceInfoModel
	resp.Diagnostics.Append(instance.AvailableResource.As(context.Background(), &instanceAvailableResource, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, int64(3000), instanceAvailableResource.Cpu.ValueInt64())
	assert.Equal(t, int64(3072), instanceAvailableResource.Memory.ValueInt64())
	assert.Equal(t, int64(50), instanceAvailableResource.Gpu.ValueInt64())

	var repairTaskInfo svtione.TioneBillingResourceGroupsRepairTaskInfoModel
	resp.Diagnostics.Append(instance.RepairTaskInfo.As(context.Background(), &repairTaskInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "task-123456789", repairTaskInfo.TaskId.ValueString())
	assert.Equal(t, int64(101), repairTaskInfo.TaskTypeId.ValueInt64())
	assert.Equal(t, "instance running risk", repairTaskInfo.TaskTypeName.ValueString())
	assert.Equal(t, "2025-01-01 00:00:00", repairTaskInfo.CreateTime.ValueString())
	assert.Equal(t, "disk repair", repairTaskInfo.TaskDetail.ValueString())
	assert.Equal(t, "CVM", repairTaskInfo.Product.ValueString())

	assert.False(t, item.TagSet.IsNull())
	var tags []svtione.TioneBillingResourceGroupsTagModel
	resp.Diagnostics.Append(item.TagSet.ElementsAs(context.Background(), &tags, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, tags, 1)
	assert.Equal(t, "env", tags[0].TagKey.ValueString())
	assert.Equal(t, "tf-test", tags[0].TagValue.ValueString())
}

// TestTioneBillingResourceGroups_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an
// empty list.
func TestTioneBillingResourceGroups_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroups", func(request *tionev20211111.DescribeBillingResourceGroupsRequest) (*tionev20211111.DescribeBillingResourceGroupsResponse, error) {
		return &tionev20211111.DescribeBillingResourceGroupsResponse{Response: &tionev20211111.DescribeBillingResourceGroupsResponseParams{}}, nil
	})

	ds := svtione.NewTioneBillingResourceGroupsDataSource().(*svtione.TioneBillingResourceGroupsDataSource)
	setTioneBillingResourceGroupsClient(ds, client)

	sch := tioneBillingResourceGroupsSchema(t)
	raw := buildTioneBillingResourceGroupsRawValue(false)
	req := newTioneBillingResourceGroupsReadRequest(sch, raw)
	resp := newTioneBillingResourceGroupsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneBillingResourceGroupsDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.ResourceGroupSet.IsNull())

	var items []svtione.TioneBillingResourceGroupsItemModel
	resp.Diagnostics.Append(result.ResourceGroupSet.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTioneBillingResourceGroups_ReadApiError covers an API-level failure:
// the error must surface through diagnostics instead of silently persisting
// empty state.
func TestTioneBillingResourceGroups_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroups", func(request *tionev20211111.DescribeBillingResourceGroupsRequest) (*tionev20211111.DescribeBillingResourceGroupsResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svtione.NewTioneBillingResourceGroupsDataSource().(*svtione.TioneBillingResourceGroupsDataSource)
	setTioneBillingResourceGroupsClient(ds, client)

	sch := tioneBillingResourceGroupsSchema(t)
	raw := buildTioneBillingResourceGroupsRawValue(false)
	req := newTioneBillingResourceGroupsReadRequest(sch, raw)
	resp := newTioneBillingResourceGroupsReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTioneBillingResourceGroupsService_ReadAllPages verifies that the
// service layer loops through every page with the fixed page size and
// returns the complete set (the total count stays internal).
func TestTioneBillingResourceGroupsService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	callCount := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroups", func(request *tionev20211111.DescribeBillingResourceGroupsRequest) (*tionev20211111.DescribeBillingResourceGroupsResponse, error) {
		callCount++
		if request.Limit == nil || *request.Limit != 100 {
			t.Errorf("expected Limit 100 on call %d, got %v", callCount, request.Limit)
		}
		var offset int64
		if request.Offset != nil {
			offset = *request.Offset
		}
		switch callCount {
		case 1:
			if offset != 0 {
				t.Errorf("expected offset 0 on first call, got %d", offset)
			}
			groups := make([]*tionev20211111.ResourceGroup, 0, 100)
			for i := 0; i < 100; i++ {
				groups = append(groups, &tionev20211111.ResourceGroup{
					ResourceGroupId: tioneBillingResourceGroupsStr(fmt.Sprintf("rsg-page1-%d", i)),
				})
			}

			return &tionev20211111.DescribeBillingResourceGroupsResponse{Response: &tionev20211111.DescribeBillingResourceGroupsResponseParams{
				TotalCount:       tioneBillingResourceGroupsUint64(101),
				ResourceGroupSet: groups,
				RequestId:        tioneBillingResourceGroupsStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &tionev20211111.DescribeBillingResourceGroupsResponse{Response: &tionev20211111.DescribeBillingResourceGroupsResponseParams{
				TotalCount: tioneBillingResourceGroupsUint64(101),
				ResourceGroupSet: []*tionev20211111.ResourceGroup{
					{ResourceGroupId: tioneBillingResourceGroupsStr("rsg-page2-0")},
				},
				RequestId: tioneBillingResourceGroupsStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &tionev20211111.DescribeBillingResourceGroupsResponse{}, nil
		}
	})

	service := svtione.NewTioneService(client)
	describeBillingResourceGroupsRequest := tionev20211111.NewDescribeBillingResourceGroupsRequest()
	describeBillingResourceGroupsRequest.TiProjectId = tioneBillingResourceGroupsStr("0")

	groups, err := service.DescribeBillingResourceGroups(context.Background(), describeBillingResourceGroupsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(groups) != 101 {
		t.Fatalf("expected 101 resource groups across pages, got %d", len(groups))
	}
	if groups[0].ResourceGroupId == nil || *groups[0].ResourceGroupId != "rsg-page1-0" {
		t.Errorf("unexpected first resource group id: %v", groups[0].ResourceGroupId)
	}
	if groups[100].ResourceGroupId == nil || *groups[100].ResourceGroupId != "rsg-page2-0" {
		t.Errorf("unexpected last resource group id: %v", groups[100].ResourceGroupId)
	}
}

// TestTioneBillingResourceGroupService_ReadAllPages verifies that the
// per-group node query pages internally with the fixed page size and returns
// the complete node set together with the group hosting type.
func TestTioneBillingResourceGroupService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	callCount := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroup", func(request *tionev20211111.DescribeBillingResourceGroupRequest) (*tionev20211111.DescribeBillingResourceGroupResponse, error) {
		callCount++
		if request.ResourceGroupId == nil || *request.ResourceGroupId != "rsg-123456789" {
			t.Errorf("expected resource group id rsg-123456789, got %v", request.ResourceGroupId)
		}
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
					InstanceId: tioneBillingResourceGroupsStr(fmt.Sprintf("instance-page1-%d", i)),
				})
			}

			return &tionev20211111.DescribeBillingResourceGroupResponse{Response: &tionev20211111.DescribeBillingResourceGroupResponseParams{
				TotalCount:          tioneBillingResourceGroupsUint64(101),
				ResourceGroupSWType: tioneBillingResourceGroupsStr("SW"),
				InstanceSet:         instances,
				RequestId:           tioneBillingResourceGroupsStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}

			return &tionev20211111.DescribeBillingResourceGroupResponse{Response: &tionev20211111.DescribeBillingResourceGroupResponseParams{
				TotalCount:          tioneBillingResourceGroupsUint64(101),
				ResourceGroupSWType: tioneBillingResourceGroupsStr("SW"),
				InstanceSet: []*tionev20211111.Instance{
					{InstanceId: tioneBillingResourceGroupsStr("instance-page2-0")},
				},
				RequestId: tioneBillingResourceGroupsStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &tionev20211111.DescribeBillingResourceGroupResponse{}, nil
		}
	})

	service := svtione.NewTioneService(client)
	describeBillingResourceGroupRequest := tionev20211111.NewDescribeBillingResourceGroupRequest()
	describeBillingResourceGroupRequest.ResourceGroupId = tioneBillingResourceGroupsStr("rsg-123456789")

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
	if instances[0].InstanceId == nil || *instances[0].InstanceId != "instance-page1-0" {
		t.Errorf("unexpected first instance id: %v", instances[0].InstanceId)
	}
	if instances[100].InstanceId == nil || *instances[100].InstanceId != "instance-page2-0" {
		t.Errorf("unexpected last instance id: %v", instances[100].InstanceId)
	}
	if resourceGroupSWType != "SW" {
		t.Errorf("expected resource group hosting type SW, got %q", resourceGroupSWType)
	}
}
