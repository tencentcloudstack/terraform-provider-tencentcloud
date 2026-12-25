package tione_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	common "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

func tioneBillingResourceGroupsStr(s string) *string    { return &s }
func tioneBillingResourceGroupsBool(v bool) *bool       { return &v }
func tioneBillingResourceGroupsUint64(v uint64) *uint64 { return &v }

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
// a gpu_detail_set / real_gpu_detail_set element.
func tioneBillingResourceGroupsGpuDetailType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":  tftypes.String,
			"value": tftypes.Number,
		},
	}
}

// tioneBillingResourceGroupsGroupResourceType builds the tftypes.Object type
// for a resource group used_resource / total_resource object.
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
// for a node used_resource / total_resource / available_resource object.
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
// for a repair_task_info object.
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

// tioneBillingResourceGroupsInstanceItemType builds the tftypes.Object type
// for an instance_set element.
func tioneBillingResourceGroupsInstanceItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"instance_id":        tftypes.String,
			"used_resource":      tioneBillingResourceGroupsResourceInfoType(),
			"total_resource":     tioneBillingResourceGroupsResourceInfoType(),
			"available_resource": tioneBillingResourceGroupsResourceInfoType(),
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
			"resource_group_id":   tftypes.String,
			"resource_group_name": tftypes.String,
			"free_instance":       tftypes.Number,
			"total_instance":      tftypes.Number,
			"used_resource":       tioneBillingResourceGroupsGroupResourceType(),
			"total_resource":      tioneBillingResourceGroupsGroupResourceType(),
			"instance_set":        tftypes.List{ElementType: tioneBillingResourceGroupsInstanceItemType()},
			"tag_set":             tftypes.List{ElementType: tioneBillingResourceGroupsTagType()},
		},
	}
}

// tioneBillingResourceGroupsRootType builds the tftypes.Object type for the
// data source root, mirroring every schema attribute.
func tioneBillingResourceGroupsRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                     tftypes.String,
			"ti_project_id":          tftypes.String,
			"filters":                tftypes.List{ElementType: tioneBillingResourceGroupsFilterType()},
			"tag_filters":            tftypes.List{ElementType: tioneBillingResourceGroupsTagFilterType()},
			"search_word":            tftypes.String,
			"dont_show_instance_set": tftypes.Bool,
			"resource_group_set":     tftypes.List{ElementType: tioneBillingResourceGroupsItemType()},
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

	var searchWordVal tftypes.Value
	if withFilters {
		searchWordVal = tftypes.NewValue(tftypes.String, "tf-test")
	} else {
		searchWordVal = tftypes.NewValue(tftypes.String, nil)
	}

	var dontShowInstanceSetVal tftypes.Value
	if withFilters {
		dontShowInstanceSetVal = tftypes.NewValue(tftypes.Bool, false)
	} else {
		dontShowInstanceSetVal = tftypes.NewValue(tftypes.Bool, nil)
	}

	attrs := map[string]tftypes.Value{
		"id":                     tftypes.NewValue(tftypes.String, nil),
		"ti_project_id":          tftypes.NewValue(tftypes.String, "0"),
		"filters":                filtersVal,
		"tag_filters":            tagFiltersVal,
		"search_word":            searchWordVal,
		"dont_show_instance_set": dontShowInstanceSetVal,
		"resource_group_set":     tftypes.NewValue(tftypes.List{ElementType: tioneBillingResourceGroupsItemType()}, nil),
	}

	return tftypes.NewValue(tioneBillingResourceGroupsRootType(), attrs)
}

// setTioneBillingResourceGroupsClient injects a mock connectivity client into
// the data source instance via the Configure method.
func setTioneBillingResourceGroupsClient(d *svtione.TioneBillingResourceGroupsDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

type tioneBillingResourceGroupsRoundTripperFunc func(*http.Request) (*http.Response, error)

func (f tioneBillingResourceGroupsRoundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// newTioneBillingResourceGroupsTestClient wires a real TencentCloudClient whose
// TIONE SDK requests are answered by the fake HTTP transport. This keeps the
// tests independent of gomonkey/monkey-patching build flags.
func newTioneBillingResourceGroupsTestClient(t *testing.T, handler func(*tionev20211111.DescribeBillingResourceGroupsRequest) (*tionev20211111.DescribeBillingResourceGroupsResponse, error)) *connectivity.TencentCloudClient {
	t.Helper()

	oldTransport := http.DefaultTransport
	http.DefaultTransport = tioneBillingResourceGroupsRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}

		var sdkRequest tionev20211111.DescribeBillingResourceGroupsRequest
		if err := json.Unmarshal(body, &sdkRequest); err != nil {
			return nil, fmt.Errorf("decode DescribeBillingResourceGroups request: %w", err)
		}

		response, err := handler(&sdkRequest)
		if err != nil {
			// Surface the handler failure as a non-retryable SDK error so the
			// data source fails immediately instead of polling ReadRetryTimeout.
			payload, marshalErr := json.Marshal(map[string]any{
				"Response": map[string]any{
					"Error": map[string]any{
						"Code":    "InvalidParameterValue",
						"Message": err.Error(),
					},
					"RequestId": "fake-request-id",
				},
			})
			if marshalErr != nil {
				return nil, marshalErr
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Status:     "200 OK",
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(bytes.NewReader(payload)),
				Request:    req,
			}, nil
		}

		payload, err := json.Marshal(struct {
			Response *tionev20211111.DescribeBillingResourceGroupsResponseParams `json:"Response"`
		}{Response: response.Response})
		if err != nil {
			return nil, err
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewReader(payload)),
			Request:    req,
		}, nil
	})
	t.Cleanup(func() {
		http.DefaultTransport = oldTransport
	})

	return &connectivity.TencentCloudClient{
		Credential: common.NewCredential("test-secret-id", "test-secret-key"),
		Region:     "ap-guangzhou",
	}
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
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["tag_filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["search_word"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["dont_show_instance_set"].(schema.BoolAttribute).Optional)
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

	instanceNested := itemNested["instance_set"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, instanceNested["instance_id"].(schema.StringAttribute).Computed)
	assert.True(t, instanceNested["used_resource"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, instanceNested["total_resource"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, instanceNested["available_resource"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, instanceNested["auto_renew"].(schema.BoolAttribute).Computed)
	assert.True(t, instanceNested["isolated"].(schema.BoolAttribute).Computed)
	assert.True(t, instanceNested["repair_task_info"].(schema.SingleNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTioneBillingResourceGroups_ReadBasic tests a successful read with query
// inputs and asserts every leaf field is read back.
func TestTioneBillingResourceGroups_ReadBasic(t *testing.T) {
	client := newTioneBillingResourceGroupsTestClient(t, func(request *tionev20211111.DescribeBillingResourceGroupsRequest) (*tionev20211111.DescribeBillingResourceGroupsResponse, error) {
		if request.TiProjectId == nil || *request.TiProjectId != "0" {
			t.Errorf("expected ti_project_id to be passed to the API request, got %v", request.TiProjectId)
		}
		if request.SearchWord == nil || *request.SearchWord != "tf-test" {
			t.Errorf("expected search_word tf-test, got %v", request.SearchWord)
		}
		if request.DontShowInstanceSet == nil || *request.DontShowInstanceSet != false {
			t.Errorf("expected dont_show_instance_set false, got %v", request.DontShowInstanceSet)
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
		if request.Filters[0].Negative == nil || *request.Filters[0].Negative != false {
			t.Errorf("expected filter negative false, got %v", request.Filters[0].Negative)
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
					ResourceGroupId:   tioneBillingResourceGroupsStr("trsg-dwpqnjmk"),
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
						Cpu:    tioneBillingResourceGroupsUint64(2000),
						Memory: tioneBillingResourceGroupsUint64(4096),
						Gpu:    tioneBillingResourceGroupsUint64(200),
						GpuDetailSet: []*tionev20211111.GpuDetail{
							{Name: tioneBillingResourceGroupsStr("T4"), Value: tioneBillingResourceGroupsUint64(200)},
						},
					},
					InstanceSet: []*tionev20211111.Instance{
						{
							InstanceId:      tioneBillingResourceGroupsStr("instance-12345"),
							InstanceStatus:  tioneBillingResourceGroupsStr("RUNNING"),
							SubUin:          tioneBillingResourceGroupsStr("100032979603"),
							CreateTime:      tioneBillingResourceGroupsStr("2021-12-01 12:00:00"),
							ExpireTime:      tioneBillingResourceGroupsStr("2021-12-11 12:00:00"),
							AutoRenewFlag:   tioneBillingResourceGroupsStr("NOTIFY_AND_AUTO_RENEW"),
							SpecId:          tioneBillingResourceGroupsStr("spec-123"),
							SpecAlias:       tioneBillingResourceGroupsStr("tf-test-spec"),
							SpecFeatures:    []*string{tioneBillingResourceGroupsStr("feature-1")},
							CvmInstanceId:   tioneBillingResourceGroupsStr("cvm-12345"),
							ErrCode:         tioneBillingResourceGroupsStr("FailedOperation"),
							ErrMsg:          tioneBillingResourceGroupsStr("error message"),
							InstanceIP:      tioneBillingResourceGroupsStr("10.0.0.1"),
							InstanceName:    tioneBillingResourceGroupsStr("tf-test-node"),
							CvmInstanceType: tioneBillingResourceGroupsStr("GN7.8XLARGE32POST"),
							AutoRenew:       tioneBillingResourceGroupsBool(true),
							Isolated:        tioneBillingResourceGroupsBool(false),
							ZoneName:        tioneBillingResourceGroupsStr("ap-guangzhou-3"),
							UsedResource: &tionev20211111.ResourceInfo{
								Cpu:     tioneBillingResourceGroupsUint64(1000),
								Memory:  tioneBillingResourceGroupsUint64(2048),
								Gpu:     tioneBillingResourceGroupsUint64(100),
								GpuType: tioneBillingResourceGroupsStr("T4"),
								RealGpu: tioneBillingResourceGroupsUint64(100),
								RealGpuDetailSet: []*tionev20211111.GpuDetail{
									{Name: tioneBillingResourceGroupsStr("T4"), Value: tioneBillingResourceGroupsUint64(100)},
								},
								EnableRDMA: tioneBillingResourceGroupsBool(true),
								RdmaNumber: tioneBillingResourceGroupsUint64(2),
								RootDisk:   tioneBillingResourceGroupsUint64(50),
								DataDisk:   tioneBillingResourceGroupsUint64(500),
								Rdma:       tioneBillingResourceGroupsUint64(0),
							},
							TotalResource: &tionev20211111.ResourceInfo{
								Cpu:     tioneBillingResourceGroupsUint64(2000),
								Memory:  tioneBillingResourceGroupsUint64(4096),
								Gpu:     tioneBillingResourceGroupsUint64(200),
								GpuType: tioneBillingResourceGroupsStr("T4"),
								RealGpu: tioneBillingResourceGroupsUint64(200),
								RealGpuDetailSet: []*tionev20211111.GpuDetail{
									{Name: tioneBillingResourceGroupsStr("T4"), Value: tioneBillingResourceGroupsUint64(200)},
								},
								EnableRDMA: tioneBillingResourceGroupsBool(true),
								RdmaNumber: tioneBillingResourceGroupsUint64(2),
								RootDisk:   tioneBillingResourceGroupsUint64(50),
								DataDisk:   tioneBillingResourceGroupsUint64(500),
								Rdma:       tioneBillingResourceGroupsUint64(0),
							},
							AvailableResource: &tionev20211111.ResourceInfo{
								Cpu:     tioneBillingResourceGroupsUint64(1000),
								Memory:  tioneBillingResourceGroupsUint64(2048),
								Gpu:     tioneBillingResourceGroupsUint64(100),
								GpuType: tioneBillingResourceGroupsStr("T4"),
								RealGpu: tioneBillingResourceGroupsUint64(100),
								RealGpuDetailSet: []*tionev20211111.GpuDetail{
									{Name: tioneBillingResourceGroupsStr("T4"), Value: tioneBillingResourceGroupsUint64(100)},
								},
								EnableRDMA: tioneBillingResourceGroupsBool(true),
								RdmaNumber: tioneBillingResourceGroupsUint64(2),
								RootDisk:   tioneBillingResourceGroupsUint64(50),
								DataDisk:   tioneBillingResourceGroupsUint64(500),
								Rdma:       tioneBillingResourceGroupsUint64(0),
							},
							RepairTaskInfo: &tionev20211111.RepairTaskInfo{
								TaskId:       tioneBillingResourceGroupsStr("task-123"),
								TaskTypeId:   tioneBillingResourceGroupsUint64(107),
								TaskTypeName: tioneBillingResourceGroupsStr("Instance maintenance and upgrade"),
								CreateTime:   tioneBillingResourceGroupsStr("2021-12-02 12:00:00"),
								TaskDetail:   tioneBillingResourceGroupsStr("repair task detail"),
								Product:      tioneBillingResourceGroupsStr("CVM"),
							},
						},
					},
					TagSet: []*tionev20211111.Tag{
						{TagKey: tioneBillingResourceGroupsStr("env"), TagValue: tioneBillingResourceGroupsStr("tf-test")},
					},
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
	assert.Equal(t, "trsg-dwpqnjmk", item.ResourceGroupId.ValueString())
	assert.Equal(t, "tf-test-group", item.ResourceGroupName.ValueString())
	assert.Equal(t, int64(2), item.FreeInstance.ValueInt64())
	assert.Equal(t, int64(3), item.TotalInstance.ValueInt64())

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
	assert.Equal(t, int64(2000), totalResource.Cpu.ValueInt64())
	assert.Equal(t, int64(4096), totalResource.Memory.ValueInt64())
	assert.Equal(t, int64(200), totalResource.Gpu.ValueInt64())

	var tags []svtione.TioneBillingResourceGroupsTagModel
	resp.Diagnostics.Append(item.TagSet.ElementsAs(context.Background(), &tags, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, tags, 1)
	assert.Equal(t, "env", tags[0].TagKey.ValueString())
	assert.Equal(t, "tf-test", tags[0].TagValue.ValueString())

	var instances []svtione.TioneBillingResourceGroupsInstanceItemModel
	resp.Diagnostics.Append(item.InstanceSet.ElementsAs(context.Background(), &instances, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, instances, 1)

	instance := instances[0]
	assert.Equal(t, "instance-12345", instance.InstanceId.ValueString())
	assert.Equal(t, "RUNNING", instance.InstanceStatus.ValueString())
	assert.Equal(t, "100032979603", instance.SubUin.ValueString())
	assert.Equal(t, "2021-12-01 12:00:00", instance.CreateTime.ValueString())
	assert.Equal(t, "2021-12-11 12:00:00", instance.ExpireTime.ValueString())
	assert.Equal(t, "NOTIFY_AND_AUTO_RENEW", instance.AutoRenewFlag.ValueString())
	assert.Equal(t, "spec-123", instance.SpecId.ValueString())
	assert.Equal(t, "tf-test-spec", instance.SpecAlias.ValueString())
	assert.Equal(t, "cvm-12345", instance.CvmInstanceId.ValueString())
	assert.Equal(t, "FailedOperation", instance.ErrCode.ValueString())
	assert.Equal(t, "error message", instance.ErrMsg.ValueString())
	assert.Equal(t, "10.0.0.1", instance.InstanceIP.ValueString())
	assert.Equal(t, "tf-test-node", instance.InstanceName.ValueString())
	assert.Equal(t, "GN7.8XLARGE32POST", instance.CvmInstanceType.ValueString())
	assert.True(t, instance.AutoRenew.ValueBool())
	assert.False(t, instance.Isolated.ValueBool())
	assert.Equal(t, "ap-guangzhou-3", instance.ZoneName.ValueString())

	var specFeatures []basetypes.StringValue
	resp.Diagnostics.Append(instance.SpecFeatures.ElementsAs(context.Background(), &specFeatures, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, specFeatures, 1)
	assert.Equal(t, "feature-1", specFeatures[0].ValueString())

	var instanceUsedResource svtione.TioneBillingResourceGroupsResourceInfoModel
	resp.Diagnostics.Append(instance.UsedResource.As(context.Background(), &instanceUsedResource, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, int64(1000), instanceUsedResource.Cpu.ValueInt64())
	assert.Equal(t, int64(2048), instanceUsedResource.Memory.ValueInt64())
	assert.Equal(t, int64(100), instanceUsedResource.Gpu.ValueInt64())
	assert.Equal(t, "T4", instanceUsedResource.GpuType.ValueString())
	assert.Equal(t, int64(100), instanceUsedResource.RealGpu.ValueInt64())
	assert.True(t, instanceUsedResource.EnableRDMA.ValueBool())
	assert.Equal(t, int64(2), instanceUsedResource.RdmaNumber.ValueInt64())
	assert.Equal(t, int64(50), instanceUsedResource.RootDisk.ValueInt64())
	assert.Equal(t, int64(500), instanceUsedResource.DataDisk.ValueInt64())
	assert.Equal(t, int64(0), instanceUsedResource.Rdma.ValueInt64())
	var realGpuDetails []svtione.TioneBillingResourceGroupsGpuDetailModel
	resp.Diagnostics.Append(instanceUsedResource.RealGpuDetailSet.ElementsAs(context.Background(), &realGpuDetails, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, realGpuDetails, 1)
	assert.Equal(t, "T4", realGpuDetails[0].Name.ValueString())
	assert.Equal(t, int64(100), realGpuDetails[0].Value.ValueInt64())

	var instanceAvailableResource svtione.TioneBillingResourceGroupsResourceInfoModel
	resp.Diagnostics.Append(instance.AvailableResource.As(context.Background(), &instanceAvailableResource, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, int64(1000), instanceAvailableResource.Cpu.ValueInt64())

	var repairTaskInfo svtione.TioneBillingResourceGroupsRepairTaskInfoModel
	resp.Diagnostics.Append(instance.RepairTaskInfo.As(context.Background(), &repairTaskInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "task-123", repairTaskInfo.TaskId.ValueString())
	assert.Equal(t, int64(107), repairTaskInfo.TaskTypeId.ValueInt64())
	assert.Equal(t, "Instance maintenance and upgrade", repairTaskInfo.TaskTypeName.ValueString())
	assert.Equal(t, "2021-12-02 12:00:00", repairTaskInfo.CreateTime.ValueString())
	assert.Equal(t, "repair task detail", repairTaskInfo.TaskDetail.ValueString())
	assert.Equal(t, "CVM", repairTaskInfo.Product.ValueString())
}

// TestTioneBillingResourceGroups_ReadEmpty covers an empty result: a
// legitimate answer, not a failure — the data source must succeed with an
// empty list.
func TestTioneBillingResourceGroups_ReadEmpty(t *testing.T) {
	client := newTioneBillingResourceGroupsTestClient(t, func(request *tionev20211111.DescribeBillingResourceGroupsRequest) (*tionev20211111.DescribeBillingResourceGroupsResponse, error) {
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
	client := newTioneBillingResourceGroupsTestClient(t, func(request *tionev20211111.DescribeBillingResourceGroupsRequest) (*tionev20211111.DescribeBillingResourceGroupsResponse, error) {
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
// service layer loops through every page with the fixed page size and returns
// the complete set (the total count stays internal).
func TestTioneBillingResourceGroupsService_ReadAllPages(t *testing.T) {
	callCount := 0
	client := newTioneBillingResourceGroupsTestClient(t, func(request *tionev20211111.DescribeBillingResourceGroupsRequest) (*tionev20211111.DescribeBillingResourceGroupsResponse, error) {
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
			resourceGroups := make([]*tionev20211111.ResourceGroup, 0, 100)
			for i := 0; i < 100; i++ {
				resourceGroups = append(resourceGroups, &tionev20211111.ResourceGroup{
					ResourceGroupId: tioneBillingResourceGroupsStr(fmt.Sprintf("trsg-page1-%d", i)),
				})
			}

			return &tionev20211111.DescribeBillingResourceGroupsResponse{Response: &tionev20211111.DescribeBillingResourceGroupsResponseParams{
				TotalCount:       tioneBillingResourceGroupsUint64(150),
				ResourceGroupSet: resourceGroups,
				RequestId:        tioneBillingResourceGroupsStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}
			resourceGroups := make([]*tionev20211111.ResourceGroup, 0, 50)
			for i := 0; i < 50; i++ {
				resourceGroups = append(resourceGroups, &tionev20211111.ResourceGroup{
					ResourceGroupId: tioneBillingResourceGroupsStr(fmt.Sprintf("trsg-page2-%d", i)),
				})
			}

			return &tionev20211111.DescribeBillingResourceGroupsResponse{Response: &tionev20211111.DescribeBillingResourceGroupsResponseParams{
				TotalCount:       tioneBillingResourceGroupsUint64(150),
				ResourceGroupSet: resourceGroups,
				RequestId:        tioneBillingResourceGroupsStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &tionev20211111.DescribeBillingResourceGroupsResponse{}, nil
		}
	})

	service := svtione.NewTioneService(client)
	describeBillingResourceGroupsRequest := tionev20211111.NewDescribeBillingResourceGroupsRequest()
	describeBillingResourceGroupsRequest.TiProjectId = tioneBillingResourceGroupsStr("0")

	resourceGroups, err := service.DescribeBillingResourceGroups(context.Background(), describeBillingResourceGroupsRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(resourceGroups) != 150 {
		t.Fatalf("expected 150 resource groups across pages, got %d", len(resourceGroups))
	}
	if resourceGroups[0].ResourceGroupId == nil || *resourceGroups[0].ResourceGroupId != "trsg-page1-0" {
		t.Errorf("unexpected first resource group id: %v", resourceGroups[0].ResourceGroupId)
	}
	if resourceGroups[149].ResourceGroupId == nil || *resourceGroups[149].ResourceGroupId != "trsg-page2-49" {
		t.Errorf("unexpected last resource group id: %v", resourceGroups[149].ResourceGroupId)
	}
}
