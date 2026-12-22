package tione_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

func tioneImagesStr(s string) *string    { return &s }
func tioneImagesBool(v bool) *bool       { return &v }
func tioneImagesInt64(v int64) *int64    { return &v }
func tioneImagesUint64(v uint64) *uint64 { return &v }

// tioneImagesSchema returns the framework data source schema used to build
// the raw config/state value.
func tioneImagesSchema(t *testing.T) schema.Schema {
	d := svtione.NewTioneImagesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// tioneImagesFilterType builds the tftypes.Object type for a filters element.
func tioneImagesFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":     tftypes.String,
			"values":   tftypes.List{ElementType: tftypes.String},
			"negative": tftypes.Bool,
			"fuzzy":    tftypes.Bool,
		},
	}
}

// tioneImagesRuntimeLibType builds the tftypes.Object type for a
// runtime_lib_list element.
func tioneImagesRuntimeLibType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":    tftypes.String,
			"version": tftypes.String,
		},
	}
}

// tioneImagesExtraAttributeType builds the tftypes.Object type for an
// extra_attribute_list element.
func tioneImagesExtraAttributeType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"type":   tftypes.String,
			"key":    tftypes.String,
			"value":  tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// tioneImagesPresetImageType builds the tftypes.Object type for a
// preset_image_list element.
func tioneImagesPresetImageType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"image_id":                   tftypes.String,
			"image_repo":                 tftypes.String,
			"image_tag":                  tftypes.String,
			"image_url":                  tftypes.String,
			"image_size":                 tftypes.String,
			"description":                tftypes.String,
			"applicable_module_list":     tftypes.List{ElementType: tftypes.String},
			"scenario":                   tftypes.String,
			"framework":                  tftypes.String,
			"framework_version":          tftypes.String,
			"chip_type_list":             tftypes.List{ElementType: tftypes.String},
			"compute_lib_version":        tftypes.String,
			"python_version":             tftypes.String,
			"os":                         tftypes.String,
			"runtime_lib_list":           tftypes.List{ElementType: tioneImagesRuntimeLibType()},
			"support_gpu_list":           tftypes.List{ElementType: tftypes.String},
			"extra_attribute_list":       tftypes.List{ElementType: tioneImagesExtraAttributeType()},
			"support_distributed_deploy": tftypes.Bool,
			"is_latest_stable":           tftypes.Bool,
			"image_name":                 tftypes.String,
			"version":                    tftypes.Number,
			"create_time":                tftypes.String,
			"update_time":                tftypes.String,
			"image_type":                 tftypes.String,
		},
	}
}

// tioneImagesRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func tioneImagesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                tftypes.String,
			"ti_project_id":     tftypes.String,
			"filters":           tftypes.List{ElementType: tioneImagesFilterType()},
			"order_field":       tftypes.List{ElementType: tftypes.String},
			"order":             tftypes.List{ElementType: tftypes.String},
			"preset_image_list": tftypes.List{ElementType: tioneImagesPresetImageType()},
		},
	}
}

// buildTioneImagesRawValue builds the raw config value with the given query
// inputs; every other attribute is unset (nil).
func buildTioneImagesRawValue(tiProjectId string, withFilter bool) tftypes.Value {
	var filtersVal tftypes.Value
	if withFilter {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneImagesFilterType()}, []tftypes.Value{
			tftypes.NewValue(tioneImagesFilterType(), map[string]tftypes.Value{
				"name":     tftypes.NewValue(tftypes.String, "ImageName"),
				"values":   tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "tf-test-image")}),
				"negative": tftypes.NewValue(tftypes.Bool, false),
				"fuzzy":    tftypes.NewValue(tftypes.Bool, true),
			}),
		})
	} else {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneImagesFilterType()}, nil)
	}

	attrs := map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, nil),
		"ti_project_id":     tftypes.NewValue(tftypes.String, tiProjectId),
		"filters":           filtersVal,
		"order_field":       tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		"order":             tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		"preset_image_list": tftypes.NewValue(tftypes.List{ElementType: tioneImagesPresetImageType()}, nil),
	}

	return tftypes.NewValue(tioneImagesRootType(), attrs)
}

// setTioneImagesClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setTioneImagesClient(d *svtione.TioneImagesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTioneImagesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTioneImagesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTioneImages_MetadataAndSchema validates metadata and schema definition.
func TestTioneImages_MetadataAndSchema(t *testing.T) {
	d := svtione.NewTioneImagesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_tione_images", metaResp.TypeName)

	sch := tioneImagesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["ti_project_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["order_field"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["order"].(schema.ListAttribute).Optional)
	assert.True(t, attrs["preset_image_list"].(schema.ListNestedAttribute).Computed)

	filterNested := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filterNested["name"].(schema.StringAttribute).Optional)
	assert.True(t, filterNested["values"].(schema.ListAttribute).Optional)
	assert.True(t, filterNested["negative"].(schema.BoolAttribute).Optional)
	assert.True(t, filterNested["fuzzy"].(schema.BoolAttribute).Optional)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTioneImages_ReadBasic tests a successful read with query inputs and
// asserts every leaf field is read back.
func TestTioneImages_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribePresetImageList", func(request *tionev20211111.DescribePresetImageListRequest) (*tionev20211111.DescribePresetImageListResponse, error) {
		if request.TiProjectId == nil || *request.TiProjectId != "0" {
			t.Errorf("expected ti_project_id to be passed to the API request, got %v", request.TiProjectId)
		}
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter, got %d", len(request.Filters))
		}
		if request.Filters[0].Name == nil || *request.Filters[0].Name != "ImageName" {
			t.Errorf("expected filter name ImageName, got %v", request.Filters[0].Name)
		}
		if len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "tf-test-image" {
			t.Errorf("expected filter values [tf-test-image], got %v", request.Filters[0].Values)
		}
		if request.Filters[0].Negative == nil || *request.Filters[0].Negative != false {
			t.Errorf("expected filter negative false, got %v", request.Filters[0].Negative)
		}
		if request.Filters[0].Fuzzy == nil || *request.Filters[0].Fuzzy != true {
			t.Errorf("expected filter fuzzy true, got %v", request.Filters[0].Fuzzy)
		}

		return &tionev20211111.DescribePresetImageListResponse{Response: &tionev20211111.DescribePresetImageListResponseParams{
			TotalCount: tioneImagesInt64(1),
			PresetImageList: []*tionev20211111.PresetImageInfo{
				{
					ImageId:              tioneImagesStr("vllm(0.20.1)"),
					ImageRepo:            tioneImagesStr("taco-x"),
					ImageTag:             tioneImagesStr("1.0.0"),
					ImageUrl:             tioneImagesStr("tione.tencentcloudcr.com/qcloud-ti-platform/llm-infer:tf-test"),
					ImageSize:            tioneImagesStr("10847511513"),
					Description:          tioneImagesStr("LLM inference framework vLLM"),
					ApplicableModuleList: []*string{tioneImagesStr("Train")},
					Scenario:             tioneImagesStr("autonomous"),
					Framework:            tioneImagesStr("TACO"),
					FrameworkVersion:     tioneImagesStr("5.0.20.1"),
					ChipTypeList:         []*string{tioneImagesStr("NPU")},
					ComputeLibVersion:    tioneImagesStr("11.7"),
					PythonVersion:        tioneImagesStr("3.12"),
					OS:                   tioneImagesStr("Ubuntu 22.04"),
					RuntimeLibList: []*tionev20211111.RuntimeLib{
						{Name: tioneImagesStr("vLLM"), Version: tioneImagesStr("v3.5")},
					},
					SupportGpuList: []*string{tioneImagesStr("HCC-P800")},
					ExtraAttributeList: []*tionev20211111.Attribute{
						{Type: tioneImagesStr("List"), Key: tioneImagesStr("tf-key"), Values: []*string{tioneImagesStr("tf-value")}},
					},
					SupportDistributedDeploy: tioneImagesBool(true),
					IsLatestStable:           tioneImagesBool(true),
					ImageName:                tioneImagesStr("vllm(0.20.1)"),
					Version:                  tioneImagesUint64(3),
					CreateTime:               tioneImagesStr("2026-06-11T12:27:41Z"),
					UpdateTime:               tioneImagesStr("2026-06-11T12:27:41Z"),
					ImageType:                tioneImagesStr("TCR"),
				},
			},
			RequestId: tioneImagesStr("fake-request-id"),
		}}, nil
	})

	ds := svtione.NewTioneImagesDataSource().(*svtione.TioneImagesDataSource)
	setTioneImagesClient(ds, client)

	sch := tioneImagesSchema(t)
	raw := buildTioneImagesRawValue("0", true)
	req := newTioneImagesReadRequest(sch, raw)
	resp := newTioneImagesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneImagesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.PresetImageList.IsNull())

	var items []svtione.PresetImageItemModel
	resp.Diagnostics.Append(result.PresetImageList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	item := items[0]
	assert.Equal(t, "vllm(0.20.1)", item.ImageId.ValueString())
	assert.Equal(t, "taco-x", item.ImageRepo.ValueString())
	assert.Equal(t, "1.0.0", item.ImageTag.ValueString())
	assert.Equal(t, "tione.tencentcloudcr.com/qcloud-ti-platform/llm-infer:tf-test", item.ImageUrl.ValueString())
	assert.Equal(t, "10847511513", item.ImageSize.ValueString())
	assert.Equal(t, "LLM inference framework vLLM", item.Description.ValueString())

	var applicableModules []types.String
	resp.Diagnostics.Append(item.ApplicableModuleList.ElementsAs(context.Background(), &applicableModules, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, applicableModules, 1)
	assert.Equal(t, "Train", applicableModules[0].ValueString())

	assert.Equal(t, "autonomous", item.Scenario.ValueString())
	assert.Equal(t, "TACO", item.Framework.ValueString())
	assert.Equal(t, "5.0.20.1", item.FrameworkVersion.ValueString())

	var chipTypes []types.String
	resp.Diagnostics.Append(item.ChipTypeList.ElementsAs(context.Background(), &chipTypes, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "NPU", chipTypes[0].ValueString())

	assert.Equal(t, "11.7", item.ComputeLibVersion.ValueString())
	assert.Equal(t, "3.12", item.PythonVersion.ValueString())
	assert.Equal(t, "Ubuntu 22.04", item.Os.ValueString())

	var runtimeLibs []svtione.RuntimeLibItemModel
	resp.Diagnostics.Append(item.RuntimeLibList.ElementsAs(context.Background(), &runtimeLibs, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, runtimeLibs, 1)
	assert.Equal(t, "vLLM", runtimeLibs[0].Name.ValueString())
	assert.Equal(t, "v3.5", runtimeLibs[0].Version.ValueString())

	var supportGpus []types.String
	resp.Diagnostics.Append(item.SupportGpuList.ElementsAs(context.Background(), &supportGpus, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "HCC-P800", supportGpus[0].ValueString())

	var extraAttrs []svtione.ExtraAttributeItemModel
	resp.Diagnostics.Append(item.ExtraAttributeList.ElementsAs(context.Background(), &extraAttrs, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, extraAttrs, 1)
	assert.Equal(t, "List", extraAttrs[0].Type.ValueString())
	assert.Equal(t, "tf-key", extraAttrs[0].Key.ValueString())
	assert.Nil(t, extraAttrs[0].Value.ValueStringPointer())

	var extraValues []types.String
	resp.Diagnostics.Append(extraAttrs[0].Values.ElementsAs(context.Background(), &extraValues, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, extraValues, 1)
	assert.Equal(t, "tf-value", extraValues[0].ValueString())

	assert.True(t, item.SupportDistributedDeploy.ValueBool())
	assert.True(t, item.IsLatestStable.ValueBool())
	assert.Equal(t, "vllm(0.20.1)", item.ImageName.ValueString())
	assert.Equal(t, int64(3), item.Version.ValueInt64())
	assert.Equal(t, "2026-06-11T12:27:41Z", item.CreateTime.ValueString())
	assert.Equal(t, "2026-06-11T12:27:41Z", item.UpdateTime.ValueString())
	assert.Equal(t, "TCR", item.ImageType.ValueString())
}

// TestTioneImages_ReadEmpty covers an empty result: a legitimate answer, not
// a failure — the data source must succeed with an empty list.
func TestTioneImages_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribePresetImageList", func(request *tionev20211111.DescribePresetImageListRequest) (*tionev20211111.DescribePresetImageListResponse, error) {
		return &tionev20211111.DescribePresetImageListResponse{Response: &tionev20211111.DescribePresetImageListResponseParams{}}, nil
	})

	ds := svtione.NewTioneImagesDataSource().(*svtione.TioneImagesDataSource)
	setTioneImagesClient(ds, client)

	sch := tioneImagesSchema(t)
	raw := buildTioneImagesRawValue("", false)
	req := newTioneImagesReadRequest(sch, raw)
	resp := newTioneImagesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneImagesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.PresetImageList.IsNull())

	var items []svtione.PresetImageItemModel
	resp.Diagnostics.Append(result.PresetImageList.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTioneImages_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestTioneImages_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribePresetImageList", func(request *tionev20211111.DescribePresetImageListRequest) (*tionev20211111.DescribePresetImageListResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svtione.NewTioneImagesDataSource().(*svtione.TioneImagesDataSource)
	setTioneImagesClient(ds, client)

	sch := tioneImagesSchema(t)
	raw := buildTioneImagesRawValue("0", false)
	req := newTioneImagesReadRequest(sch, raw)
	resp := newTioneImagesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTioneImagesService_ReadAllPages verifies that the service layer loops
// through every page with the fixed page size and returns the complete set
// (the total count stays internal).
func TestTioneImagesService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	callCount := 0
	patches.ApplyMethodFunc(tioneClient, "DescribePresetImageList", func(request *tionev20211111.DescribePresetImageListRequest) (*tionev20211111.DescribePresetImageListResponse, error) {
		callCount++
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
			images := make([]*tionev20211111.PresetImageInfo, 0, 100)
			for i := 0; i < 100; i++ {
				images = append(images, &tionev20211111.PresetImageInfo{
					ImageId: tioneImagesStr(fmt.Sprintf("tf-image-page1-%d", i)),
				})
			}

			return &tionev20211111.DescribePresetImageListResponse{Response: &tionev20211111.DescribePresetImageListResponseParams{
				TotalCount:      tioneImagesInt64(150),
				PresetImageList: images,
				RequestId:       tioneImagesStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}
			images := make([]*tionev20211111.PresetImageInfo, 0, 50)
			for i := 0; i < 50; i++ {
				images = append(images, &tionev20211111.PresetImageInfo{
					ImageId: tioneImagesStr(fmt.Sprintf("tf-image-page2-%d", i)),
				})
			}

			return &tionev20211111.DescribePresetImageListResponse{Response: &tionev20211111.DescribePresetImageListResponseParams{
				TotalCount:      tioneImagesInt64(150),
				PresetImageList: images,
				RequestId:       tioneImagesStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &tionev20211111.DescribePresetImageListResponse{}, nil
		}
	})

	service := svtione.NewTioneService(client)
	describePresetImageListRequest := tionev20211111.NewDescribePresetImageListRequest()
	describePresetImageListRequest.TiProjectId = tioneImagesStr("0")

	images, err := service.DescribePresetImageList(context.Background(), describePresetImageListRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(images) != 150 {
		t.Fatalf("expected 150 images across pages, got %d", len(images))
	}
	if images[0].ImageId == nil || *images[0].ImageId != "tf-image-page1-0" {
		t.Errorf("unexpected first image id: %v", images[0].ImageId)
	}
	if images[149].ImageId == nil || *images[149].ImageId != "tf-image-page2-49" {
		t.Errorf("unexpected last image id: %v", images[149].ImageId)
	}
}
