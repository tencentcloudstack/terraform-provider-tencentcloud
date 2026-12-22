package tione_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

func tioneTrainingTasksStr(s string) *string    { return &s }
func tioneTrainingTasksBool(v bool) *bool       { return &v }
func tioneTrainingTasksUint64(v uint64) *uint64 { return &v }

// tioneTrainingTasksSchema returns the framework data source schema used to
// build the raw config/state value.
func tioneTrainingTasksSchema(t *testing.T) schema.Schema {
	d := svtione.NewTioneTrainingTasksDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// tioneTrainingTasksFilterType builds the tftypes.Object type for a filters
// element.
func tioneTrainingTasksFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":     tftypes.String,
			"values":   tftypes.List{ElementType: tftypes.String},
			"negative": tftypes.Bool,
			"fuzzy":    tftypes.Bool,
		},
	}
}

// tioneTrainingTasksTagFilterType builds the tftypes.Object type for a
// tag_filters element.
func tioneTrainingTasksTagFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":    tftypes.String,
			"tag_values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// tioneTrainingTasksRDMAConfigType builds the tftypes.Object type for a
// rdma_config element.
func tioneTrainingTasksRDMAConfigType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"enable": tftypes.Bool,
		},
	}
}

// tioneTrainingTasksResourceConfigInfoType builds the tftypes.Object type for
// a resource_config_infos element.
func tioneTrainingTasksResourceConfigInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"role":                tftypes.String,
			"cpu":                 tftypes.Number,
			"memory":              tftypes.Number,
			"gpu_type":            tftypes.String,
			"gpu":                 tftypes.Number,
			"instance_type":       tftypes.String,
			"instance_num":        tftypes.Number,
			"instance_type_alias": tftypes.String,
			"rdma_config":         tioneTrainingTasksRDMAConfigType(),
		},
	}
}

// tioneTrainingTasksOutputType builds the tftypes.Object type for an output
// element.
func tioneTrainingTasksOutputType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"bucket":       tftypes.String,
			"region":       tftypes.String,
			"paths":        tftypes.List{ElementType: tftypes.String},
			"mount_params": tftypes.String,
		},
	}
}

// tioneTrainingTasksImageSecretType builds the tftypes.Object type for an
// image_secret element.
func tioneTrainingTasksImageSecretType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"key_id":    tftypes.String,
			"username":  tftypes.String,
			"password":  tftypes.String,
			"secret_id": tftypes.String,
		},
	}
}

// tioneTrainingTasksImageInfoType builds the tftypes.Object type for an
// image_info element.
func tioneTrainingTasksImageInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"image_type":             tftypes.String,
			"image_url":              tftypes.String,
			"registry_region":        tftypes.String,
			"registry_id":            tftypes.String,
			"allow_save_all_content": tftypes.Bool,
			"image_name":             tftypes.String,
			"support_data_pipeline":  tftypes.Bool,
			"image_secret":           tioneTrainingTasksImageSecretType(),
		},
	}
}

// tioneTrainingTasksTagType builds the tftypes.Object type for a tags
// element.
func tioneTrainingTasksTagType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":   tftypes.String,
			"tag_value": tftypes.String,
		},
	}
}

// tioneTrainingTasksEnvType builds the tftypes.Object type for an envs
// element.
func tioneTrainingTasksEnvType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":       tftypes.String,
			"value":      tftypes.String,
			"is_private": tftypes.Bool,
		},
	}
}

// tioneTrainingTasksOperatorInfoType builds the tftypes.Object type for a
// latest_operator_info element.
func tioneTrainingTasksOperatorInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"sub_uin":              tftypes.String,
			"sub_uin_name":         tftypes.String,
			"is_platform_operator": tftypes.Bool,
			"operation_type":       tftypes.String,
		},
	}
}

// tioneTrainingTasksItemType builds the tftypes.Object type for a
// training_task_set element.
func tioneTrainingTasksItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                    tftypes.String,
			"name":                  tftypes.String,
			"framework_name":        tftypes.String,
			"framework_version":     tftypes.String,
			"framework_environment": tftypes.String,
			"charge_type":           tftypes.String,
			"charge_status":         tftypes.String,
			"resource_group_id":     tftypes.String,
			"resource_config_infos": tftypes.List{ElementType: tioneTrainingTasksResourceConfigInfoType()},
			"training_mode":         tftypes.String,
			"status":                tftypes.String,
			"runtime_in_seconds":    tftypes.Number,
			"create_time":           tftypes.String,
			"start_time":            tftypes.String,
			"end_time":              tftypes.String,
			"output":                tioneTrainingTasksOutputType(),
			"failure_reason":        tftypes.String,
			"update_time":           tftypes.String,
			"billing_info":          tftypes.String,
			"resource_group_name":   tftypes.String,
			"image_info":            tioneTrainingTasksImageInfoType(),
			"message":               tftypes.String,
			"tags":                  tftypes.List{ElementType: tioneTrainingTasksTagType()},
			"callback_url":          tftypes.String,
			"sub_uin":               tftypes.String,
			"sub_uin_name":          tftypes.String,
			"app_id":                tftypes.String,
			"envs":                  tftypes.List{ElementType: tioneTrainingTasksEnvType()},
			"latest_operator_info":  tioneTrainingTasksOperatorInfoType(),
		},
	}
}

// tioneTrainingTasksRootType builds the tftypes.Object type for the data
// source root, mirroring every schema attribute.
func tioneTrainingTasksRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                tftypes.String,
			"ti_project_id":     tftypes.String,
			"filters":           tftypes.List{ElementType: tioneTrainingTasksFilterType()},
			"tag_filters":       tftypes.List{ElementType: tioneTrainingTasksTagFilterType()},
			"order":             tftypes.String,
			"order_field":       tftypes.String,
			"training_task_set": tftypes.List{ElementType: tioneTrainingTasksItemType()},
		},
	}
}

// buildTioneTrainingTasksRawValue builds the raw config value with the given
// query inputs; every output attribute is unset (nil).
func buildTioneTrainingTasksRawValue(tiProjectId string, withFilter bool) tftypes.Value {
	var filtersVal tftypes.Value
	if withFilter {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneTrainingTasksFilterType()}, []tftypes.Value{
			tftypes.NewValue(tioneTrainingTasksFilterType(), map[string]tftypes.Value{
				"name":     tftypes.NewValue(tftypes.String, "Name"),
				"values":   tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "tf-test-task")}),
				"negative": tftypes.NewValue(tftypes.Bool, false),
				"fuzzy":    tftypes.NewValue(tftypes.Bool, true),
			}),
		})
	} else {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneTrainingTasksFilterType()}, nil)
	}

	var tagFiltersVal tftypes.Value
	if withFilter {
		tagFiltersVal = tftypes.NewValue(tftypes.List{ElementType: tioneTrainingTasksTagFilterType()}, []tftypes.Value{
			tftypes.NewValue(tioneTrainingTasksTagFilterType(), map[string]tftypes.Value{
				"tag_key":    tftypes.NewValue(tftypes.String, "env"),
				"tag_values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "tf-test")}),
			}),
		})
	} else {
		tagFiltersVal = tftypes.NewValue(tftypes.List{ElementType: tioneTrainingTasksTagFilterType()}, nil)
	}

	attrs := map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, nil),
		"ti_project_id":     tftypes.NewValue(tftypes.String, tiProjectId),
		"filters":           filtersVal,
		"tag_filters":       tagFiltersVal,
		"order":             tftypes.NewValue(tftypes.String, "DESC"),
		"order_field":       tftypes.NewValue(tftypes.String, "CreateTime"),
		"training_task_set": tftypes.NewValue(tftypes.List{ElementType: tioneTrainingTasksItemType()}, nil),
	}

	return tftypes.NewValue(tioneTrainingTasksRootType(), attrs)
}

// setTioneTrainingTasksClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setTioneTrainingTasksClient(d *svtione.TioneTrainingTasksDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTioneTrainingTasksReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTioneTrainingTasksReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTioneTrainingTasks_MetadataAndSchema validates metadata and schema
// definition.
func TestTioneTrainingTasks_MetadataAndSchema(t *testing.T) {
	d := svtione.NewTioneTrainingTasksDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_tione_training_tasks", metaResp.TypeName)

	sch := tioneTrainingTasksSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["ti_project_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["tag_filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["order"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["order_field"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["training_task_set"].(schema.ListNestedAttribute).Computed)

	filterNested := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filterNested["name"].(schema.StringAttribute).Optional)
	assert.True(t, filterNested["values"].(schema.ListAttribute).Optional)
	assert.True(t, filterNested["negative"].(schema.BoolAttribute).Optional)
	assert.True(t, filterNested["fuzzy"].(schema.BoolAttribute).Optional)

	tagFilterNested := attrs["tag_filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, tagFilterNested["tag_key"].(schema.StringAttribute).Optional)
	assert.True(t, tagFilterNested["tag_values"].(schema.ListAttribute).Optional)

	itemNested := attrs["training_task_set"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, itemNested["id"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["name"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["resource_config_infos"].(schema.ListNestedAttribute).Computed)
	assert.True(t, itemNested["output"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, itemNested["image_info"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, itemNested["tags"].(schema.ListNestedAttribute).Computed)
	assert.True(t, itemNested["envs"].(schema.ListNestedAttribute).Computed)
	assert.True(t, itemNested["latest_operator_info"].(schema.SingleNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTioneTrainingTasks_ReadBasic tests a successful read with query inputs
// and asserts every leaf field is read back.
func TestTioneTrainingTasks_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	sdkClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", sdkClient)
	patches.ApplyMethodFunc(sdkClient, "DescribeTrainingTasks", func(request *tionev20211111.DescribeTrainingTasksRequest) (*tionev20211111.DescribeTrainingTasksResponse, error) {
		if request.TiProjectId == nil || *request.TiProjectId != "project-12345" {
			t.Errorf("expected ti_project_id to be passed to the API request, got %v", request.TiProjectId)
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
		if request.Filters[0].Name == nil || *request.Filters[0].Name != "Name" {
			t.Errorf("expected filter name Name, got %v", request.Filters[0].Name)
		}
		if len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "tf-test-task" {
			t.Errorf("expected filter values [tf-test-task], got %v", request.Filters[0].Values)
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
			t.Errorf("expected tag filter key env, got %v", request.TagFilters[0].TagKey)
		}
		if len(request.TagFilters[0].TagValues) != 1 || *request.TagFilters[0].TagValues[0] != "tf-test" {
			t.Errorf("expected tag filter values [tf-test], got %v", request.TagFilters[0].TagValues)
		}

		return &tionev20211111.DescribeTrainingTasksResponse{Response: &tionev20211111.DescribeTrainingTasksResponseParams{
			TotalCount: tioneTrainingTasksUint64(1),
			TrainingTaskSet: []*tionev20211111.TrainingTaskSetItem{
				{
					Id:                   tioneTrainingTasksStr("train-12345678"),
					Name:                 tioneTrainingTasksStr("tf-test-task"),
					FrameworkName:        tioneTrainingTasksStr("TACO"),
					FrameworkVersion:     tioneTrainingTasksStr("5.0.20.1"),
					FrameworkEnvironment: tioneTrainingTasksStr("tf-test-env"),
					ChargeType:           tioneTrainingTasksStr("POSTPAID_BY_HOUR"),
					ChargeStatus:         tioneTrainingTasksStr("BILLING"),
					ResourceGroupId:      tioneTrainingTasksStr("trsg-kvvfrwl7"),
					ResourceConfigInfos: []*tionev20211111.ResourceConfigInfo{
						{
							Role:              tioneTrainingTasksStr("WORKER"),
							Cpu:               tioneTrainingTasksUint64(4000),
							Memory:            tioneTrainingTasksUint64(8192),
							GpuType:           tioneTrainingTasksStr("T4"),
							Gpu:               tioneTrainingTasksUint64(100),
							InstanceType:      tioneTrainingTasksStr("TI.S.LARGE.POST"),
							InstanceNum:       tioneTrainingTasksUint64(2),
							InstanceTypeAlias: tioneTrainingTasksStr("4C8G"),
							RDMAConfig: &tionev20211111.RDMAConfig{
								Enable: tioneTrainingTasksBool(true),
							},
						},
					},
					TrainingMode:     tioneTrainingTasksStr("DDP"),
					Status:           tioneTrainingTasksStr("RUNNING"),
					RuntimeInSeconds: tioneTrainingTasksUint64(3600),
					CreateTime:       tioneTrainingTasksStr("2024-01-01 00:00:00"),
					StartTime:        tioneTrainingTasksStr("2024-01-01 00:01:00"),
					EndTime:          tioneTrainingTasksStr("2024-01-01 01:01:00"),
					Output: &tionev20211111.CosPathInfo{
						Bucket:      tioneTrainingTasksStr("tf-test-bucket-1250000000"),
						Region:      tioneTrainingTasksStr("ap-guangzhou"),
						Paths:       []*string{tioneTrainingTasksStr("/output")},
						MountParams: tioneTrainingTasksStr("-o allow_other"),
					},
					FailureReason:     tioneTrainingTasksStr("none"),
					UpdateTime:        tioneTrainingTasksStr("2024-01-01 01:02:00"),
					BillingInfo:       tioneTrainingTasksStr("2.00 CNY/hour"),
					ResourceGroupName: tioneTrainingTasksStr("tf-test-group"),
					ImageInfo: &tionev20211111.ImageInfo{
						ImageType:           tioneTrainingTasksStr("CUSTOM"),
						ImageUrl:            tioneTrainingTasksStr("ccr.ccs.tencentyun.com/tf-test/image:v1"),
						RegistryRegion:      tioneTrainingTasksStr("ap-guangzhou"),
						RegistryId:          tioneTrainingTasksStr("tcr-12345678"),
						AllowSaveAllContent: tioneTrainingTasksBool(true),
						ImageName:           tioneTrainingTasksStr("tf-test-image"),
						SupportDataPipeline: tioneTrainingTasksBool(false),
						ImageSecret: &tionev20211111.ImageSecret{
							KeyId:    tioneTrainingTasksStr("key-12345678"),
							Username: tioneTrainingTasksStr("tf-test-user"),
							Password: tioneTrainingTasksStr("tf-test-password"),
							SecretId: tioneTrainingTasksStr("secret-12345678"),
						},
					},
					Message: tioneTrainingTasksStr("tf-test-message"),
					Tags: []*tionev20211111.Tag{
						{
							TagKey:   tioneTrainingTasksStr("env"),
							TagValue: tioneTrainingTasksStr("tf-test"),
						},
					},
					CallbackUrl: tioneTrainingTasksStr("https://example.com/callback"),
					SubUin:      tioneTrainingTasksStr("100014761913"),
					SubUinName:  tioneTrainingTasksStr("tf-test-sub-account"),
					AppId:       tioneTrainingTasksStr("1250000000"),
					Envs: []*tionev20211111.EnvVar{
						{
							Name:      tioneTrainingTasksStr("ENV_KEY"),
							Value:     tioneTrainingTasksStr("env-value"),
							IsPrivate: tioneTrainingTasksBool(true),
						},
					},
					LatestOperatorInfo: &tionev20211111.OperatorInfo{
						SubUin:             tioneTrainingTasksStr("100014761914"),
						SubUinName:         tioneTrainingTasksStr("tf-test-operator"),
						IsPlatformOperator: tioneTrainingTasksBool(false),
						OperationType:      tioneTrainingTasksStr("CREATE"),
					},
				},
			},
			RequestId: tioneTrainingTasksStr("fake-request-id"),
		}}, nil
	})

	ds := svtione.NewTioneTrainingTasksDataSource().(*svtione.TioneTrainingTasksDataSource)
	setTioneTrainingTasksClient(ds, client)

	sch := tioneTrainingTasksSchema(t)
	raw := buildTioneTrainingTasksRawValue("project-12345", true)
	req := newTioneTrainingTasksReadRequest(sch, raw)
	resp := newTioneTrainingTasksReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneTrainingTasksDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.Equal(t, "project-12345", result.TiProjectId.ValueString())
	assert.False(t, result.TrainingTasks.IsNull())

	var items []svtione.TioneTrainingTasksItemModel
	resp.Diagnostics.Append(result.TrainingTasks.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	item := items[0]
	assert.Equal(t, "train-12345678", item.Id.ValueString())
	assert.Equal(t, "tf-test-task", item.Name.ValueString())
	assert.Equal(t, "TACO", item.FrameworkName.ValueString())
	assert.Equal(t, "5.0.20.1", item.FrameworkVersion.ValueString())
	assert.Equal(t, "tf-test-env", item.FrameworkEnvironment.ValueString())
	assert.Equal(t, "POSTPAID_BY_HOUR", item.ChargeType.ValueString())
	assert.Equal(t, "BILLING", item.ChargeStatus.ValueString())
	assert.Equal(t, "trsg-kvvfrwl7", item.ResourceGroupId.ValueString())
	assert.Equal(t, "DDP", item.TrainingMode.ValueString())
	assert.Equal(t, "RUNNING", item.Status.ValueString())
	assert.Equal(t, int64(3600), item.RuntimeInSeconds.ValueInt64())
	assert.Equal(t, "2024-01-01 00:00:00", item.CreateTime.ValueString())
	assert.Equal(t, "2024-01-01 00:01:00", item.StartTime.ValueString())
	assert.Equal(t, "2024-01-01 01:01:00", item.EndTime.ValueString())
	assert.Equal(t, "none", item.FailureReason.ValueString())
	assert.Equal(t, "2024-01-01 01:02:00", item.UpdateTime.ValueString())
	assert.Equal(t, "2.00 CNY/hour", item.BillingInfo.ValueString())
	assert.Equal(t, "tf-test-group", item.ResourceGroupName.ValueString())
	assert.Equal(t, "tf-test-message", item.Message.ValueString())
	assert.Equal(t, "https://example.com/callback", item.CallbackUrl.ValueString())
	assert.Equal(t, "100014761913", item.SubUin.ValueString())
	assert.Equal(t, "tf-test-sub-account", item.SubUinName.ValueString())
	assert.Equal(t, "1250000000", item.AppId.ValueString())

	var configs []svtione.TioneTrainingTasksResourceConfigInfoModel
	resp.Diagnostics.Append(item.ResourceConfigInfos.ElementsAs(context.Background(), &configs, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, configs, 1)
	assert.Equal(t, "WORKER", configs[0].Role.ValueString())
	assert.Equal(t, int64(4000), configs[0].Cpu.ValueInt64())
	assert.Equal(t, int64(8192), configs[0].Memory.ValueInt64())
	assert.Equal(t, "T4", configs[0].GpuType.ValueString())
	assert.Equal(t, int64(100), configs[0].Gpu.ValueInt64())
	assert.Equal(t, "TI.S.LARGE.POST", configs[0].InstanceType.ValueString())
	assert.Equal(t, int64(2), configs[0].InstanceNum.ValueInt64())
	assert.Equal(t, "4C8G", configs[0].InstanceTypeAlias.ValueString())

	var rdmaConfig svtione.TioneTrainingTasksRDMAConfigModel
	resp.Diagnostics.Append(configs[0].RDMAConfig.As(context.Background(), &rdmaConfig, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.True(t, rdmaConfig.Enable.ValueBool())

	var output svtione.TioneTrainingTasksOutputModel
	resp.Diagnostics.Append(item.Output.As(context.Background(), &output, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "tf-test-bucket-1250000000", output.Bucket.ValueString())
	assert.Equal(t, "ap-guangzhou", output.Region.ValueString())
	assert.Equal(t, "-o allow_other", output.MountParams.ValueString())

	var outputPaths []string
	resp.Diagnostics.Append(output.Paths.ElementsAs(context.Background(), &outputPaths, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"/output"}, outputPaths)

	var imageInfo svtione.TioneTrainingTasksImageInfoModel
	resp.Diagnostics.Append(item.ImageInfo.As(context.Background(), &imageInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "CUSTOM", imageInfo.ImageType.ValueString())
	assert.Equal(t, "ccr.ccs.tencentyun.com/tf-test/image:v1", imageInfo.ImageUrl.ValueString())
	assert.Equal(t, "ap-guangzhou", imageInfo.RegistryRegion.ValueString())
	assert.Equal(t, "tcr-12345678", imageInfo.RegistryId.ValueString())
	assert.True(t, imageInfo.AllowSaveAllContent.ValueBool())
	assert.Equal(t, "tf-test-image", imageInfo.ImageName.ValueString())
	assert.False(t, imageInfo.SupportDataPipeline.ValueBool())

	var imageSecret svtione.TioneTrainingTasksImageSecretModel
	resp.Diagnostics.Append(imageInfo.ImageSecret.As(context.Background(), &imageSecret, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "key-12345678", imageSecret.KeyId.ValueString())
	assert.Equal(t, "tf-test-user", imageSecret.Username.ValueString())
	assert.Equal(t, "tf-test-password", imageSecret.Password.ValueString())
	assert.Equal(t, "secret-12345678", imageSecret.SecretId.ValueString())

	var tags []svtione.TioneTrainingTasksTagModel
	resp.Diagnostics.Append(item.Tags.ElementsAs(context.Background(), &tags, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, tags, 1)
	assert.Equal(t, "env", tags[0].TagKey.ValueString())
	assert.Equal(t, "tf-test", tags[0].TagValue.ValueString())

	var envs []svtione.TioneTrainingTasksEnvModel
	resp.Diagnostics.Append(item.Envs.ElementsAs(context.Background(), &envs, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, envs, 1)
	assert.Equal(t, "ENV_KEY", envs[0].Name.ValueString())
	assert.Equal(t, "env-value", envs[0].Value.ValueString())
	assert.True(t, envs[0].IsPrivate.ValueBool())

	var operatorInfo svtione.TioneTrainingTasksOperatorInfoModel
	resp.Diagnostics.Append(item.LatestOperatorInfo.As(context.Background(), &operatorInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "100014761914", operatorInfo.SubUin.ValueString())
	assert.Equal(t, "tf-test-operator", operatorInfo.SubUinName.ValueString())
	assert.False(t, operatorInfo.IsPlatformOperator.ValueBool())
	assert.Equal(t, "CREATE", operatorInfo.OperationType.ValueString())
}

// TestTioneTrainingTasks_ReadEmpty covers an empty result: a legitimate answer,
// not a failure — the data source must succeed with an empty list.
func TestTioneTrainingTasks_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	sdkClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", sdkClient)
	patches.ApplyMethodFunc(sdkClient, "DescribeTrainingTasks", func(request *tionev20211111.DescribeTrainingTasksRequest) (*tionev20211111.DescribeTrainingTasksResponse, error) {
		return &tionev20211111.DescribeTrainingTasksResponse{Response: &tionev20211111.DescribeTrainingTasksResponseParams{}}, nil
	})

	ds := svtione.NewTioneTrainingTasksDataSource().(*svtione.TioneTrainingTasksDataSource)
	setTioneTrainingTasksClient(ds, client)

	sch := tioneTrainingTasksSchema(t)
	raw := buildTioneTrainingTasksRawValue("project-empty", false)
	req := newTioneTrainingTasksReadRequest(sch, raw)
	resp := newTioneTrainingTasksReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneTrainingTasksDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.TrainingTasks.IsNull())

	var items []svtione.TioneTrainingTasksItemModel
	resp.Diagnostics.Append(result.TrainingTasks.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTioneTrainingTasks_ReadApiError covers an API-level failure: the error
// must surface through diagnostics instead of silently persisting empty state.
func TestTioneTrainingTasks_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	sdkClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", sdkClient)
	patches.ApplyMethodFunc(sdkClient, "DescribeTrainingTasks", func(request *tionev20211111.DescribeTrainingTasksRequest) (*tionev20211111.DescribeTrainingTasksResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svtione.NewTioneTrainingTasksDataSource().(*svtione.TioneTrainingTasksDataSource)
	setTioneTrainingTasksClient(ds, client)

	sch := tioneTrainingTasksSchema(t)
	raw := buildTioneTrainingTasksRawValue("project-12345", false)
	req := newTioneTrainingTasksReadRequest(sch, raw)
	resp := newTioneTrainingTasksReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTioneTrainingTasksService_ReadAllPages verifies that the service layer
// loops through every page with the documented maximum page size and returns
// the complete set (the total count stays internal).
func TestTioneTrainingTasksService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	sdkClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", sdkClient)

	callCount := 0
	patches.ApplyMethodFunc(sdkClient, "DescribeTrainingTasks", func(request *tionev20211111.DescribeTrainingTasksRequest) (*tionev20211111.DescribeTrainingTasksResponse, error) {
		callCount++
		if request.Limit == nil || *request.Limit != 50 {
			t.Errorf("expected Limit 50 on call %d, got %v", callCount, request.Limit)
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
			tasks := make([]*tionev20211111.TrainingTaskSetItem, 0, 50)
			for i := 0; i < 50; i++ {
				tasks = append(tasks, &tionev20211111.TrainingTaskSetItem{
					Id:   tioneTrainingTasksStr(fmt.Sprintf("train-page1-%d", i)),
					Name: tioneTrainingTasksStr("tf-test-task"),
				})
			}

			return &tionev20211111.DescribeTrainingTasksResponse{Response: &tionev20211111.DescribeTrainingTasksResponseParams{
				TotalCount:      tioneTrainingTasksUint64(51),
				TrainingTaskSet: tasks,
				RequestId:       tioneTrainingTasksStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 50 {
				t.Errorf("expected offset 50 on second call, got %d", offset)
			}

			return &tionev20211111.DescribeTrainingTasksResponse{Response: &tionev20211111.DescribeTrainingTasksResponseParams{
				TotalCount: tioneTrainingTasksUint64(51),
				TrainingTaskSet: []*tionev20211111.TrainingTaskSetItem{
					{Id: tioneTrainingTasksStr("train-page2-0"), Name: tioneTrainingTasksStr("tf-test-task")},
				},
				RequestId: tioneTrainingTasksStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &tionev20211111.DescribeTrainingTasksResponse{}, nil
		}
	})

	service := svtione.NewTioneService(client)
	describeTrainingTasksRequest := tionev20211111.NewDescribeTrainingTasksRequest()
	describeTrainingTasksRequest.TiProjectId = tioneTrainingTasksStr("project-12345")

	tasks, err := service.DescribeTrainingTasks(context.Background(), describeTrainingTasksRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(tasks) != 51 {
		t.Fatalf("expected 51 training tasks across pages, got %d", len(tasks))
	}
	if tasks[0].Id == nil || *tasks[0].Id != "train-page1-0" {
		t.Errorf("unexpected first task id: %v", tasks[0].Id)
	}
	if tasks[50].Id == nil || *tasks[50].Id != "train-page2-0" {
		t.Errorf("unexpected last task id: %v", tasks[50].Id)
	}
}
