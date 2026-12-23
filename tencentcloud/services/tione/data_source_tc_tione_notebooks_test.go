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

func tioneNotebooksStr(s string) *string    { return &s }
func tioneNotebooksBool(v bool) *bool       { return &v }
func tioneNotebooksInt64(v int64) *int64    { return &v }
func tioneNotebooksUint64(v uint64) *uint64 { return &v }

// tioneNotebooksSchema returns the framework data source schema used to build
// the raw config/state value.
func tioneNotebooksSchema(t *testing.T) schema.Schema {
	d := svtione.NewTioneNotebooksDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// tioneNotebooksFilterType builds the tftypes.Object type for a filters element.
func tioneNotebooksFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":     tftypes.String,
			"values":   tftypes.List{ElementType: tftypes.String},
			"negative": tftypes.Bool,
			"fuzzy":    tftypes.Bool,
		},
	}
}

// tioneNotebooksTagFilterType builds the tftypes.Object type for a tag_filters
// element.
func tioneNotebooksTagFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":    tftypes.String,
			"tag_values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// tioneNotebooksResourceConfType builds the tftypes.Object type for a
// resource_conf element.
func tioneNotebooksResourceConfType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"cpu":           tftypes.Number,
			"memory":        tftypes.Number,
			"gpu":           tftypes.Number,
			"gpu_type":      tftypes.String,
			"instance_type": tftypes.String,
		},
	}
}

// tioneNotebooksTagType builds the tftypes.Object type for a tags element.
func tioneNotebooksTagType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"tag_key":   tftypes.String,
			"tag_value": tftypes.String,
		},
	}
}

// tioneNotebooksVolumeSourceCFSType builds the tftypes.Object type for a
// volume_source_cfs element.
func tioneNotebooksVolumeSourceCFSType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                tftypes.String,
			"path":              tftypes.String,
			"mount_type":        tftypes.String,
			"protocol":          tftypes.String,
			"is_preset_storage": tftypes.Bool,
		},
	}
}

// tioneNotebooksPodSSHInfoType builds the tftypes.Object type for a
// pod_ssh_info element.
func tioneNotebooksPodSSHInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"host":          tftypes.String,
			"port":          tftypes.Number,
			"login_command": tftypes.String,
		},
	}
}

// tioneNotebooksSSHConfigType builds the tftypes.Object type for an ssh_config
// element.
func tioneNotebooksSSHConfigType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"enable":                       tftypes.Bool,
			"public_key":                   tftypes.String,
			"port":                         tftypes.Number,
			"login_command":                tftypes.String,
			"is_address_changed":           tftypes.Bool,
			"disable_shared_public_access": tftypes.Bool,
			"pod_ssh_info":                 tioneNotebooksPodSSHInfoType(),
		},
	}
}

// tioneNotebooksVolumeSourceGooseFSType builds the tftypes.Object type for a
// volume_source_goose_fs element.
func tioneNotebooksVolumeSourceGooseFSType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":            tftypes.String,
			"type":          tftypes.String,
			"path":          tftypes.String,
			"name_space":    tftypes.String,
			"mount_options": tftypes.String,
			"fuse_options":  tftypes.String,
		},
	}
}

// tioneNotebooksExposePortConfigType builds the tftypes.Object type for an
// expose_port_config element.
func tioneNotebooksExposePortConfigType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"enable":   tftypes.Bool,
			"vpc_id":   tftypes.String,
			"clb_id":   tftypes.String,
			"clb_host": tftypes.String,
		},
	}
}

// tioneNotebooksLatestOperatorInfoType builds the tftypes.Object type for a
// latest_operator_info element.
func tioneNotebooksLatestOperatorInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"sub_uin":              tftypes.String,
			"sub_uin_name":         tftypes.String,
			"is_platform_operator": tftypes.Bool,
			"operation_type":       tftypes.String,
		},
	}
}

// tioneNotebooksItemType builds the tftypes.Object type for a notebook_set
// element.
func tioneNotebooksItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                         tftypes.String,
			"name":                       tftypes.String,
			"charge_type":                tftypes.String,
			"resource_conf":              tioneNotebooksResourceConfType(),
			"resource_group_id":          tftypes.String,
			"volume_size_in_gb":          tftypes.Number,
			"billing_infos":              tftypes.List{ElementType: tftypes.String},
			"tags":                       tftypes.List{ElementType: tioneNotebooksTagType()},
			"create_time":                tftypes.String,
			"start_time":                 tftypes.String,
			"update_time":                tftypes.String,
			"runtime_in_seconds":         tftypes.Number,
			"charge_status":              tftypes.String,
			"status":                     tftypes.String,
			"failure_reason":             tftypes.String,
			"end_time":                   tftypes.String,
			"pod_name":                   tftypes.String,
			"instance_type_alias":        tftypes.String,
			"resource_group_name":        tftypes.String,
			"auto_stopping":              tftypes.Bool,
			"automatic_stop_time":        tftypes.Number,
			"volume_source_type":         tftypes.String,
			"volume_source_cfs":          tioneNotebooksVolumeSourceCFSType(),
			"message":                    tftypes.String,
			"user_types":                 tftypes.List{ElementType: tftypes.String},
			"ssh_config":                 tioneNotebooksSSHConfigType(),
			"volume_source_goose_fs":     tioneNotebooksVolumeSourceGooseFSType(),
			"sub_uin":                    tftypes.String,
			"sub_uin_name":               tftypes.String,
			"app_id":                     tftypes.String,
			"expose_port_config":         tioneNotebooksExposePortConfigType(),
			"description":                tftypes.String,
			"latest_operator_info":       tioneNotebooksLatestOperatorInfoType(),
			"resource_group_instance_id": tftypes.String,
		},
	}
}

// tioneNotebooksRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func tioneNotebooksRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":            tftypes.String,
			"ti_project_id": tftypes.String,
			"order":         tftypes.String,
			"order_field":   tftypes.String,
			"filters":       tftypes.List{ElementType: tioneNotebooksFilterType()},
			"tag_filters":   tftypes.List{ElementType: tioneNotebooksTagFilterType()},
			"notebook_set":  tftypes.List{ElementType: tioneNotebooksItemType()},
		},
	}
}

// buildTioneNotebooksRawValue builds the raw config value with the given query
// inputs; every other attribute is unset (nil).
func buildTioneNotebooksRawValue(withFilters bool) tftypes.Value {
	var filtersVal tftypes.Value
	if withFilters {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneNotebooksFilterType()}, []tftypes.Value{
			tftypes.NewValue(tioneNotebooksFilterType(), map[string]tftypes.Value{
				"name":     tftypes.NewValue(tftypes.String, "Status"),
				"values":   tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "Running")}),
				"negative": tftypes.NewValue(tftypes.Bool, false),
				"fuzzy":    tftypes.NewValue(tftypes.Bool, true),
			}),
		})
	} else {
		filtersVal = tftypes.NewValue(tftypes.List{ElementType: tioneNotebooksFilterType()}, nil)
	}

	var tagFiltersVal tftypes.Value
	if withFilters {
		tagFiltersVal = tftypes.NewValue(tftypes.List{ElementType: tioneNotebooksTagFilterType()}, []tftypes.Value{
			tftypes.NewValue(tioneNotebooksTagFilterType(), map[string]tftypes.Value{
				"tag_key":    tftypes.NewValue(tftypes.String, "env"),
				"tag_values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "tf-test")}),
			}),
		})
	} else {
		tagFiltersVal = tftypes.NewValue(tftypes.List{ElementType: tioneNotebooksTagFilterType()}, nil)
	}

	attrs := map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, nil),
		"ti_project_id": tftypes.NewValue(tftypes.String, "0"),
		"order":         tftypes.NewValue(tftypes.String, "DESC"),
		"order_field":   tftypes.NewValue(tftypes.String, "UpdateTime"),
		"filters":       filtersVal,
		"tag_filters":   tagFiltersVal,
		"notebook_set":  tftypes.NewValue(tftypes.List{ElementType: tioneNotebooksItemType()}, nil),
	}

	return tftypes.NewValue(tioneNotebooksRootType(), attrs)
}

// setTioneNotebooksClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setTioneNotebooksClient(d *svtione.TioneNotebooksDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTioneNotebooksReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTioneNotebooksReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestTioneNotebooks_MetadataAndSchema validates metadata and schema definition.
func TestTioneNotebooks_MetadataAndSchema(t *testing.T) {
	d := svtione.NewTioneNotebooksDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_tione_notebooks", metaResp.TypeName)

	sch := tioneNotebooksSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["ti_project_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["order"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["order_field"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["tag_filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["notebook_set"].(schema.ListNestedAttribute).Computed)

	filterNested := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filterNested["name"].(schema.StringAttribute).Optional)
	assert.True(t, filterNested["values"].(schema.ListAttribute).Optional)
	assert.True(t, filterNested["negative"].(schema.BoolAttribute).Optional)
	assert.True(t, filterNested["fuzzy"].(schema.BoolAttribute).Optional)

	tagFilterNested := attrs["tag_filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, tagFilterNested["tag_key"].(schema.StringAttribute).Optional)
	assert.True(t, tagFilterNested["tag_values"].(schema.ListAttribute).Optional)

	itemNested := attrs["notebook_set"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, itemNested["id"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["name"].(schema.StringAttribute).Computed)
	assert.True(t, itemNested["resource_conf"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, itemNested["volume_source_cfs"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, itemNested["ssh_config"].(schema.SingleNestedAttribute).Computed)
	sshConfigNested := itemNested["ssh_config"].(schema.SingleNestedAttribute).Attributes
	assert.True(t, sshConfigNested["disable_shared_public_access"].(schema.BoolAttribute).Computed)
	assert.True(t, itemNested["volume_source_goose_fs"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, itemNested["expose_port_config"].(schema.SingleNestedAttribute).Computed)
	assert.True(t, itemNested["latest_operator_info"].(schema.SingleNestedAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTioneNotebooks_ReadBasic tests a successful read with query inputs and
// asserts every leaf field is read back.
func TestTioneNotebooks_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebooks", func(request *tionev20211111.DescribeNotebooksRequest) (*tionev20211111.DescribeNotebooksResponse, error) {
		if request.TiProjectId == nil || *request.TiProjectId != "0" {
			t.Errorf("expected ti_project_id to be passed to the API request, got %v", request.TiProjectId)
		}
		if request.Order == nil || *request.Order != "DESC" {
			t.Errorf("expected order DESC, got %v", request.Order)
		}
		if request.OrderField == nil || *request.OrderField != "UpdateTime" {
			t.Errorf("expected order_field UpdateTime, got %v", request.OrderField)
		}
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter, got %d", len(request.Filters))
		}
		if request.Filters[0].Name == nil || *request.Filters[0].Name != "Status" {
			t.Errorf("expected filter name Status, got %v", request.Filters[0].Name)
		}
		if len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "Running" {
			t.Errorf("expected filter values [Running], got %v", request.Filters[0].Values)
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

		return &tionev20211111.DescribeNotebooksResponse{Response: &tionev20211111.DescribeNotebooksResponseParams{
			TotalCount: tioneNotebooksUint64(1),
			NotebookSet: []*tionev20211111.NotebookSetItem{
				{
					Id:                      tioneNotebooksStr("nb-123456789"),
					Name:                    tioneNotebooksStr("tf-test-notebook"),
					ChargeType:              tioneNotebooksStr("PREPAID"),
					ResourceGroupId:         tioneNotebooksStr("trsg-dwpqnjmk"),
					VolumeSizeInGB:          tioneNotebooksUint64(100),
					BillingInfos:            []*string{tioneNotebooksStr("billing info")},
					CreateTime:              tioneNotebooksStr("2024-11-14T16:58:00+08"),
					StartTime:               tioneNotebooksStr("2024-11-14T16:58:00+08"),
					UpdateTime:              tioneNotebooksStr("2024-11-14T16:58:00+08"),
					RuntimeInSeconds:        tioneNotebooksUint64(100),
					ChargeStatus:            tioneNotebooksStr("BILLING"),
					Status:                  tioneNotebooksStr("Running"),
					FailureReason:           tioneNotebooksStr("errMsg"),
					EndTime:                 tioneNotebooksStr("2024-11-14T16:58:00+08"),
					PodName:                 tioneNotebooksStr("nb-pod"),
					InstanceTypeAlias:       tioneNotebooksStr("2C4G"),
					ResourceGroupName:       tioneNotebooksStr("resource group"),
					AutoStopping:            tioneNotebooksBool(true),
					AutomaticStopTime:       tioneNotebooksUint64(10),
					VolumeSourceType:        tioneNotebooksStr("CFS"),
					Message:                 tioneNotebooksStr("message1"),
					UserTypes:               []*string{tioneNotebooksStr("AIMarket")},
					SubUin:                  tioneNotebooksStr("100032979603"),
					SubUinName:              tioneNotebooksStr("tf-test-user"),
					AppId:                   tioneNotebooksStr("1256704107"),
					Description:             tioneNotebooksStr("tf-test description"),
					ResourceGroupInstanceId: tioneNotebooksStr("trsg-dwpqnjmk"),
					ResourceConf: &tionev20211111.ResourceConf{
						Cpu:          tioneNotebooksUint64(4000),
						Memory:       tioneNotebooksUint64(8000),
						Gpu:          tioneNotebooksUint64(100),
						GpuType:      tioneNotebooksStr("T4"),
						InstanceType: tioneNotebooksStr("TI.S.LARGE.POST"),
					},
					Tags: []*tionev20211111.Tag{
						{TagKey: tioneNotebooksStr("env"), TagValue: tioneNotebooksStr("tf-test")},
					},
					VolumeSourceCFS: &tionev20211111.CFSConfig{
						Id:              tioneNotebooksStr("cfs-myCfsId"),
						Path:            tioneNotebooksStr("/my/path"),
						MountType:       tioneNotebooksStr("STORAGE"),
						Protocol:        tioneNotebooksStr("NFS"),
						IsPresetStorage: tioneNotebooksBool(false),
					},
					SSHConfig: &tionev20211111.SSHConfig{
						Enable:                    tioneNotebooksBool(true),
						PublicKey:                 tioneNotebooksStr("ssh-rsa AAAA"),
						Port:                      tioneNotebooksInt64(80),
						LoginCommand:              tioneNotebooksStr("ssh root@127.0.0.1"),
						IsAddressChanged:          tioneNotebooksBool(false),
						DisableSharedPublicAccess: tioneNotebooksBool(true),
						PodSSHInfo: &tionev20211111.PodSSHInfo{
							Host:         tioneNotebooksStr("1.2.3.4"),
							Port:         tioneNotebooksInt64(22),
							LoginCommand: tioneNotebooksStr("ssh -p 22 root@1.2.3.4"),
						},
					},
					VolumeSourceGooseFS: &tionev20211111.GooseFS{
						Id:           tioneNotebooksStr("goosefs-instance-id"),
						Type:         tioneNotebooksStr("GooseFSx"),
						Path:         tioneNotebooksStr("/test"),
						NameSpace:    tioneNotebooksStr("test-1318247806"),
						MountOptions: tioneNotebooksStr("allow_other,direct_io"),
						FuseOptions:  tioneNotebooksStr("-Xms4g -Xmx8g"),
					},
					ExposePortConfig: &tionev20211111.ExposePortConfig{
						Enable:  tioneNotebooksBool(true),
						VpcId:   tioneNotebooksStr("vpc-xxxxxxxx"),
						ClbId:   tioneNotebooksStr("lb-xxx"),
						ClbHost: tioneNotebooksStr("lb-xxx.example.com"),
					},
					LatestOperatorInfo: &tionev20211111.OperatorInfo{
						SubUin:             tioneNotebooksStr("100033176827"),
						SubUinName:         tioneNotebooksStr("tf-test-operator"),
						IsPlatformOperator: tioneNotebooksBool(true),
						OperationType:      tioneNotebooksStr("STOP"),
					},
				},
			},
			RequestId: tioneNotebooksStr("fake-request-id"),
		}}, nil
	})

	ds := svtione.NewTioneNotebooksDataSource().(*svtione.TioneNotebooksDataSource)
	setTioneNotebooksClient(ds, client)

	sch := tioneNotebooksSchema(t)
	raw := buildTioneNotebooksRawValue(true)
	req := newTioneNotebooksReadRequest(sch, raw)
	resp := newTioneNotebooksReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneNotebooksDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.NotebookSet.IsNull())

	var items []svtione.TioneNotebooksItemModel
	resp.Diagnostics.Append(result.NotebookSet.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	item := items[0]
	assert.Equal(t, "nb-123456789", item.Id.ValueString())
	assert.Equal(t, "tf-test-notebook", item.Name.ValueString())
	assert.Equal(t, "PREPAID", item.ChargeType.ValueString())
	assert.Equal(t, "trsg-dwpqnjmk", item.ResourceGroupId.ValueString())
	assert.Equal(t, int64(100), item.VolumeSizeInGB.ValueInt64())
	assert.Equal(t, "2024-11-14T16:58:00+08", item.CreateTime.ValueString())
	assert.Equal(t, "2024-11-14T16:58:00+08", item.StartTime.ValueString())
	assert.Equal(t, "2024-11-14T16:58:00+08", item.UpdateTime.ValueString())
	assert.Equal(t, int64(100), item.RuntimeInSeconds.ValueInt64())
	assert.Equal(t, "BILLING", item.ChargeStatus.ValueString())
	assert.Equal(t, "Running", item.Status.ValueString())
	assert.Equal(t, "errMsg", item.FailureReason.ValueString())
	assert.Equal(t, "2024-11-14T16:58:00+08", item.EndTime.ValueString())
	assert.Equal(t, "nb-pod", item.PodName.ValueString())
	assert.Equal(t, "2C4G", item.InstanceTypeAlias.ValueString())
	assert.Equal(t, "resource group", item.ResourceGroupName.ValueString())
	assert.True(t, item.AutoStopping.ValueBool())
	assert.Equal(t, int64(10), item.AutomaticStopTime.ValueInt64())
	assert.Equal(t, "CFS", item.VolumeSourceType.ValueString())
	assert.Equal(t, "message1", item.Message.ValueString())
	assert.Equal(t, "100032979603", item.SubUin.ValueString())
	assert.Equal(t, "tf-test-user", item.SubUinName.ValueString())
	assert.Equal(t, "1256704107", item.AppId.ValueString())
	assert.Equal(t, "tf-test description", item.Description.ValueString())
	assert.Equal(t, "trsg-dwpqnjmk", item.ResourceGroupInstanceId.ValueString())

	var billingInfos []types.String
	resp.Diagnostics.Append(item.BillingInfos.ElementsAs(context.Background(), &billingInfos, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, billingInfos, 1)
	assert.Equal(t, "billing info", billingInfos[0].ValueString())

	var userTypes []types.String
	resp.Diagnostics.Append(item.UserTypes.ElementsAs(context.Background(), &userTypes, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, userTypes, 1)
	assert.Equal(t, "AIMarket", userTypes[0].ValueString())

	var tags []svtione.TioneNotebooksTagModel
	resp.Diagnostics.Append(item.Tags.ElementsAs(context.Background(), &tags, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, tags, 1)
	assert.Equal(t, "env", tags[0].TagKey.ValueString())
	assert.Equal(t, "tf-test", tags[0].TagValue.ValueString())

	var resourceConf svtione.TioneNotebooksResourceConfModel
	resp.Diagnostics.Append(item.ResourceConf.As(context.Background(), &resourceConf, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, int64(4000), resourceConf.Cpu.ValueInt64())
	assert.Equal(t, int64(8000), resourceConf.Memory.ValueInt64())
	assert.Equal(t, int64(100), resourceConf.Gpu.ValueInt64())
	assert.Equal(t, "T4", resourceConf.GpuType.ValueString())
	assert.Equal(t, "TI.S.LARGE.POST", resourceConf.InstanceType.ValueString())

	var cfs svtione.TioneNotebooksVolumeSourceCFSModel
	resp.Diagnostics.Append(item.VolumeSourceCFS.As(context.Background(), &cfs, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "cfs-myCfsId", cfs.Id.ValueString())
	assert.Equal(t, "/my/path", cfs.Path.ValueString())
	assert.Equal(t, "STORAGE", cfs.MountType.ValueString())
	assert.Equal(t, "NFS", cfs.Protocol.ValueString())
	assert.False(t, cfs.IsPresetStorage.ValueBool())

	var sshConfig svtione.TioneNotebooksSSHConfigModel
	resp.Diagnostics.Append(item.SSHConfig.As(context.Background(), &sshConfig, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.True(t, sshConfig.Enable.ValueBool())
	assert.Equal(t, "ssh-rsa AAAA", sshConfig.PublicKey.ValueString())
	assert.Equal(t, int64(80), sshConfig.Port.ValueInt64())
	assert.Equal(t, "ssh root@127.0.0.1", sshConfig.LoginCommand.ValueString())
	assert.False(t, sshConfig.IsAddressChanged.ValueBool())
	assert.True(t, sshConfig.DisableSharedPublicAccess.ValueBool())

	var podSSHInfo svtione.TioneNotebooksPodSSHInfoModel
	resp.Diagnostics.Append(sshConfig.PodSSHInfo.As(context.Background(), &podSSHInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "1.2.3.4", podSSHInfo.Host.ValueString())
	assert.Equal(t, int64(22), podSSHInfo.Port.ValueInt64())
	assert.Equal(t, "ssh -p 22 root@1.2.3.4", podSSHInfo.LoginCommand.ValueString())

	var gooseFS svtione.TioneNotebooksVolumeSourceGooseFSModel
	resp.Diagnostics.Append(item.VolumeSourceGooseFS.As(context.Background(), &gooseFS, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "goosefs-instance-id", gooseFS.Id.ValueString())
	assert.Equal(t, "GooseFSx", gooseFS.Type.ValueString())
	assert.Equal(t, "/test", gooseFS.Path.ValueString())
	assert.Equal(t, "test-1318247806", gooseFS.NameSpace.ValueString())
	assert.Equal(t, "allow_other,direct_io", gooseFS.MountOptions.ValueString())
	assert.Equal(t, "-Xms4g -Xmx8g", gooseFS.FuseOptions.ValueString())

	var exposePortConfig svtione.TioneNotebooksExposePortConfigModel
	resp.Diagnostics.Append(item.ExposePortConfig.As(context.Background(), &exposePortConfig, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.True(t, exposePortConfig.Enable.ValueBool())
	assert.Equal(t, "vpc-xxxxxxxx", exposePortConfig.VpcId.ValueString())
	assert.Equal(t, "lb-xxx", exposePortConfig.ClbId.ValueString())
	assert.Equal(t, "lb-xxx.example.com", exposePortConfig.ClbHost.ValueString())

	var operatorInfo svtione.TioneNotebooksLatestOperatorInfoModel
	resp.Diagnostics.Append(item.LatestOperatorInfo.As(context.Background(), &operatorInfo, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "100033176827", operatorInfo.SubUin.ValueString())
	assert.Equal(t, "tf-test-operator", operatorInfo.SubUinName.ValueString())
	assert.True(t, operatorInfo.IsPlatformOperator.ValueBool())
	assert.Equal(t, "STOP", operatorInfo.OperationType.ValueString())
}

// TestTioneNotebooks_ReadEmpty covers an empty result: a legitimate answer, not
// a failure — the data source must succeed with an empty list.
func TestTioneNotebooks_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebooks", func(request *tionev20211111.DescribeNotebooksRequest) (*tionev20211111.DescribeNotebooksResponse, error) {
		return &tionev20211111.DescribeNotebooksResponse{Response: &tionev20211111.DescribeNotebooksResponseParams{}}, nil
	})

	ds := svtione.NewTioneNotebooksDataSource().(*svtione.TioneNotebooksDataSource)
	setTioneNotebooksClient(ds, client)

	sch := tioneNotebooksSchema(t)
	raw := buildTioneNotebooksRawValue(false)
	req := newTioneNotebooksReadRequest(sch, raw)
	resp := newTioneNotebooksReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneNotebooksDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.NotebookSet.IsNull())

	var items []svtione.TioneNotebooksItemModel
	resp.Diagnostics.Append(result.NotebookSet.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestTioneNotebooks_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestTioneNotebooks_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebooks", func(request *tionev20211111.DescribeNotebooksRequest) (*tionev20211111.DescribeNotebooksResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svtione.NewTioneNotebooksDataSource().(*svtione.TioneNotebooksDataSource)
	setTioneNotebooksClient(ds, client)

	sch := tioneNotebooksSchema(t)
	raw := buildTioneNotebooksRawValue(false)
	req := newTioneNotebooksReadRequest(sch, raw)
	resp := newTioneNotebooksReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}

// TestTioneNotebooksService_ReadAllPages verifies that the service layer loops
// through every page with the fixed page size and returns the complete set
// (the total count stays internal).
func TestTioneNotebooksService_ReadAllPages(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)

	callCount := 0
	patches.ApplyMethodFunc(tioneClient, "DescribeNotebooks", func(request *tionev20211111.DescribeNotebooksRequest) (*tionev20211111.DescribeNotebooksResponse, error) {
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
			notebooks := make([]*tionev20211111.NotebookSetItem, 0, 100)
			for i := 0; i < 100; i++ {
				notebooks = append(notebooks, &tionev20211111.NotebookSetItem{
					Id: tioneNotebooksStr(fmt.Sprintf("nb-page1-%d", i)),
				})
			}

			return &tionev20211111.DescribeNotebooksResponse{Response: &tionev20211111.DescribeNotebooksResponseParams{
				TotalCount:  tioneNotebooksUint64(150),
				NotebookSet: notebooks,
				RequestId:   tioneNotebooksStr("fake-request-id"),
			}}, nil
		case 2:
			if offset != 100 {
				t.Errorf("expected offset 100 on second call, got %d", offset)
			}
			notebooks := make([]*tionev20211111.NotebookSetItem, 0, 50)
			for i := 0; i < 50; i++ {
				notebooks = append(notebooks, &tionev20211111.NotebookSetItem{
					Id: tioneNotebooksStr(fmt.Sprintf("nb-page2-%d", i)),
				})
			}

			return &tionev20211111.DescribeNotebooksResponse{Response: &tionev20211111.DescribeNotebooksResponseParams{
				TotalCount:  tioneNotebooksUint64(150),
				NotebookSet: notebooks,
				RequestId:   tioneNotebooksStr("fake-request-id"),
			}}, nil
		default:
			t.Errorf("unexpected extra API call %d", callCount)

			return &tionev20211111.DescribeNotebooksResponse{}, nil
		}
	})

	service := svtione.NewTioneService(client)
	describeNotebooksRequest := tionev20211111.NewDescribeNotebooksRequest()
	describeNotebooksRequest.TiProjectId = tioneNotebooksStr("0")

	notebooks, err := service.DescribeNotebooks(context.Background(), describeNotebooksRequest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 API calls, got %d", callCount)
	}
	if len(notebooks) != 150 {
		t.Fatalf("expected 150 notebooks across pages, got %d", len(notebooks))
	}
	if notebooks[0].Id == nil || *notebooks[0].Id != "nb-page1-0" {
		t.Errorf("unexpected first notebook id: %v", notebooks[0].Id)
	}
	if notebooks[149].Id == nil || *notebooks[149].Id != "nb-page2-49" {
		t.Errorf("unexpected last notebook id: %v", notebooks[149].Id)
	}
}
