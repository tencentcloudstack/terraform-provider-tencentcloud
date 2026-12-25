package cbs_test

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

	cbsv20170312 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cbs/v20170312"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svcbs "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cbs"
)

func cbsRemoteDisksStr(s string) *string    { return &s }
func cbsRemoteDisksUint64(v uint64) *uint64 { return &v }

// cbsRemoteDisksSchema returns the framework data source schema used to build
// the raw config/state value.
func cbsRemoteDisksSchema(t *testing.T) schema.Schema {
	d := svcbs.NewCbsRemoteDisksDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// cbsRemoteDisksFilterType builds the tftypes.Object type for a filters element.
func cbsRemoteDisksFilterType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"name":   tftypes.String,
			"values": tftypes.List{ElementType: tftypes.String},
		},
	}
}

// cbsRemoteDisksPlacementType builds the tftypes.Object type for a placement
// object.
func cbsRemoteDisksPlacementType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"zone":                 tftypes.String,
			"cage_id":              tftypes.String,
			"cdc_id":               tftypes.String,
			"cdc_name":             tftypes.String,
			"dedicated_cluster_id": tftypes.String,
			"project_id":           tftypes.Number,
			"project_name":         tftypes.String,
		},
	}
}

// cbsRemoteDisksItemType builds the tftypes.Object type for a remote_disk_set
// element.
func cbsRemoteDisksItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"create_time":       tftypes.String,
			"deadline_time":     tftypes.String,
			"disk_charge_type":  tftypes.String,
			"disk_size":         tftypes.Number,
			"instance_id":       tftypes.String,
			"placement":         cbsRemoteDisksPlacementType(),
			"remote_disk_id":    tftypes.String,
			"remote_disk_name":  tftypes.String,
			"remote_disk_state": tftypes.String,
			"remote_disk_type":  tftypes.String,
			"renew_flag":        tftypes.String,
		},
	}
}

// cbsRemoteDisksRootType builds the tftypes.Object type for the data source
// root, mirroring every schema attribute.
func cbsRemoteDisksRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":              tftypes.String,
			"filters":         tftypes.List{ElementType: cbsRemoteDisksFilterType()},
			"remote_disk_set": tftypes.List{ElementType: cbsRemoteDisksItemType()},
		},
	}
}

// buildCbsRemoteDisksRawValue builds the raw config value with the given
// filters; every other attribute is unset (nil).
func buildCbsRemoteDisksRawValue(filterName string, filterValues []string) tftypes.Value {
	values := make([]tftypes.Value, 0, len(filterValues))
	for _, v := range filterValues {
		values = append(values, tftypes.NewValue(tftypes.String, v))
	}

	attrs := map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, nil),
		"filters": tftypes.NewValue(tftypes.List{ElementType: cbsRemoteDisksFilterType()}, []tftypes.Value{
			tftypes.NewValue(cbsRemoteDisksFilterType(), map[string]tftypes.Value{
				"name":   tftypes.NewValue(tftypes.String, filterName),
				"values": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, values),
			}),
		}),
		"remote_disk_set": tftypes.NewValue(tftypes.List{ElementType: cbsRemoteDisksItemType()}, nil),
	}

	return tftypes.NewValue(cbsRemoteDisksRootType(), attrs)
}

// buildCbsRemoteDisksRawValueNoFilters builds the raw config value with no
// query input at all.
func buildCbsRemoteDisksRawValueNoFilters() tftypes.Value {
	attrs := map[string]tftypes.Value{
		"id":              tftypes.NewValue(tftypes.String, nil),
		"filters":         tftypes.NewValue(tftypes.List{ElementType: cbsRemoteDisksFilterType()}, nil),
		"remote_disk_set": tftypes.NewValue(tftypes.List{ElementType: cbsRemoteDisksItemType()}, nil),
	}

	return tftypes.NewValue(cbsRemoteDisksRootType(), attrs)
}

// setCbsRemoteDisksClient injects a mock connectivity client into the data
// source instance via the Configure method.
func setCbsRemoteDisksClient(d *svcbs.CbsRemoteDisksDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

// newCbsRemoteDisksReadRequest builds a ReadRequest with the given config
// value and schema.
func newCbsRemoteDisksReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

// newCbsRemoteDisksReadResponse builds a ReadResponse whose State carries the
// schema, so resp.State.Set can reflect the model into a raw value.
func newCbsRemoteDisksReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// TestCbsRemoteDisks_MetadataAndSchema validates metadata and schema
// definition.
func TestCbsRemoteDisks_MetadataAndSchema(t *testing.T) {
	d := svcbs.NewCbsRemoteDisksDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_cbs_remote_disks", metaResp.TypeName)

	sch := cbsRemoteDisksSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["filters"].(schema.ListNestedAttribute).Optional)
	assert.True(t, attrs["remote_disk_set"].(schema.ListNestedAttribute).Computed)

	filterNested := attrs["filters"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, filterNested["name"].(schema.StringAttribute).Required)
	assert.True(t, filterNested["values"].(schema.ListAttribute).Required)

	itemNested := attrs["remote_disk_set"].(schema.ListNestedAttribute).NestedObject.Attributes
	for _, leaf := range []string{"create_time", "deadline_time", "disk_charge_type", "instance_id", "remote_disk_id", "remote_disk_name", "remote_disk_state", "remote_disk_type", "renew_flag"} {
		nestedAttr, ok := itemNested[leaf].(schema.StringAttribute)
		assert.True(t, ok, "nested attribute %s should be StringAttribute", leaf)
		assert.True(t, nestedAttr.Computed, "nested attribute %s should be Computed", leaf)
	}
	assert.True(t, itemNested["disk_size"].(schema.Int64Attribute).Computed)
	placement := itemNested["placement"].(schema.SingleNestedAttribute)
	assert.True(t, placement.Computed)
	assert.True(t, placement.Attributes["zone"].(schema.StringAttribute).Computed)
	assert.True(t, placement.Attributes["cage_id"].(schema.StringAttribute).Computed)
	assert.True(t, placement.Attributes["cdc_id"].(schema.StringAttribute).Computed)
	assert.True(t, placement.Attributes["cdc_name"].(schema.StringAttribute).Computed)
	assert.True(t, placement.Attributes["dedicated_cluster_id"].(schema.StringAttribute).Computed)
	assert.True(t, placement.Attributes["project_id"].(schema.Int64Attribute).Computed)
	assert.True(t, placement.Attributes["project_name"].(schema.StringAttribute).Computed)

	// Paging knobs and total-count aggregates are NEVER exposed.
	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestCbsRemoteDisks_ReadBasic tests a successful read with query inputs and
// asserts every leaf field is read back.
func TestCbsRemoteDisks_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	sdkClient := &cbsv20170312.Client{}
	patches.ApplyMethodReturn(client, "UseCbsV20170312Client", sdkClient)
	patches.ApplyMethodFunc(sdkClient, "DescribeRemoteDisks", func(request *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		if len(request.Filters) != 1 {
			t.Fatalf("expected 1 filter, got %d", len(request.Filters))
		}
		if request.Filters[0].Name == nil || *request.Filters[0].Name != "remote-disk-state" {
			t.Errorf("expected filter name remote-disk-state, got %v", request.Filters[0].Name)
		}
		if len(request.Filters[0].Values) != 1 || *request.Filters[0].Values[0] != "ATTACHED" {
			t.Errorf("expected filter values [ATTACHED], got %v", request.Filters[0].Values)
		}

		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			TotalCount: cbsRemoteDisksUint64(1),
			RemoteDiskSet: []*cbsv20170312.RemoteDiskDetail{
				{
					CreateTime:     cbsRemoteDisksStr("2026-08-17T09:57:06+08:00"),
					DeadlineTime:   cbsRemoteDisksStr("2026-10-17T18:11:09+08:00"),
					DiskChargeType: cbsRemoteDisksStr("POSTPAID_BY_HOUR"),
					DiskSize:       cbsRemoteDisksUint64(5000),
					InstanceId:     cbsRemoteDisksStr("ins-12345678"),
					Placement: &cbsv20170312.Placement{
						Zone:               cbsRemoteDisksStr("ap-shanghai-2"),
						CageId:             cbsRemoteDisksStr("cage-d0eqwu84"),
						CdcId:              cbsRemoteDisksStr("cdc-8pz1i7hg"),
						CdcName:            cbsRemoteDisksStr("tf-test-cdc"),
						DedicatedClusterId: cbsRemoteDisksStr("cluster-es1mfycs"),
						ProjectId:          cbsRemoteDisksUint64(0),
						ProjectName:        cbsRemoteDisksStr("default"),
					},
					RemoteDiskId:    cbsRemoteDisksStr("rdisk-fluj9shv"),
					RemoteDiskName:  cbsRemoteDisksStr("tf-test-remote-disk"),
					RemoteDiskState: cbsRemoteDisksStr("ATTACHED"),
					RemoteDiskType:  cbsRemoteDisksStr("REMOTE_SSD"),
					RenewFlag:       cbsRemoteDisksStr("NOTIFY_AND_AUTO_RENEW"),
				},
			},
			RequestId: cbsRemoteDisksStr("fake-request-id"),
		}}, nil
	})

	ds := svcbs.NewCbsRemoteDisksDataSource().(*svcbs.CbsRemoteDisksDataSource)
	setCbsRemoteDisksClient(ds, client)

	sch := cbsRemoteDisksSchema(t)
	raw := buildCbsRemoteDisksRawValue("remote-disk-state", []string{"ATTACHED"})
	req := newCbsRemoteDisksReadRequest(sch, raw)
	resp := newCbsRemoteDisksReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcbs.CbsRemoteDisksDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	// The state id is a random token.
	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.RemoteDiskSet.IsNull())

	var items []svcbs.CbsRemoteDisksItemModel
	resp.Diagnostics.Append(result.RemoteDiskSet.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 1)

	item := items[0]
	assert.Equal(t, "2026-08-17T09:57:06+08:00", item.CreateTime.ValueString())
	assert.Equal(t, "2026-10-17T18:11:09+08:00", item.DeadlineTime.ValueString())
	assert.Equal(t, "POSTPAID_BY_HOUR", item.DiskChargeType.ValueString())
	assert.Equal(t, int64(5000), item.DiskSize.ValueInt64())
	assert.Equal(t, "ins-12345678", item.InstanceId.ValueString())
	assert.Equal(t, "rdisk-fluj9shv", item.RemoteDiskId.ValueString())
	assert.Equal(t, "tf-test-remote-disk", item.RemoteDiskName.ValueString())
	assert.Equal(t, "ATTACHED", item.RemoteDiskState.ValueString())
	assert.Equal(t, "REMOTE_SSD", item.RemoteDiskType.ValueString())
	assert.Equal(t, "NOTIFY_AND_AUTO_RENEW", item.RenewFlag.ValueString())

	var placement svcbs.CbsRemoteDisksPlacementModel
	resp.Diagnostics.Append(item.Placement.As(context.Background(), &placement, basetypes.ObjectAsOptions{})...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, "ap-shanghai-2", placement.Zone.ValueString())
	assert.Equal(t, "cage-d0eqwu84", placement.CageId.ValueString())
	assert.Equal(t, "cdc-8pz1i7hg", placement.CdcId.ValueString())
	assert.Equal(t, "tf-test-cdc", placement.CdcName.ValueString())
	assert.Equal(t, "cluster-es1mfycs", placement.DedicatedClusterId.ValueString())
	assert.Equal(t, int64(0), placement.ProjectId.ValueInt64())
	assert.Equal(t, "default", placement.ProjectName.ValueString())
}

// TestCbsRemoteDisks_ReadEmpty covers an empty result: a legitimate answer,
// not a failure — the data source must succeed with an empty list.
func TestCbsRemoteDisks_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	sdkClient := &cbsv20170312.Client{}
	patches.ApplyMethodReturn(client, "UseCbsV20170312Client", sdkClient)
	patches.ApplyMethodFunc(sdkClient, "DescribeRemoteDisks", func(request *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		if len(request.Filters) != 0 {
			t.Errorf("expected no filter to be passed to the API request, got %d", len(request.Filters))
		}

		return &cbsv20170312.DescribeRemoteDisksResponse{Response: &cbsv20170312.DescribeRemoteDisksResponseParams{
			TotalCount: cbsRemoteDisksUint64(0),
		}}, nil
	})

	ds := svcbs.NewCbsRemoteDisksDataSource().(*svcbs.CbsRemoteDisksDataSource)
	setCbsRemoteDisksClient(ds, client)

	sch := cbsRemoteDisksSchema(t)
	raw := buildCbsRemoteDisksRawValueNoFilters()
	req := newCbsRemoteDisksReadRequest(sch, raw)
	resp := newCbsRemoteDisksReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svcbs.CbsRemoteDisksDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.RemoteDiskSet.IsNull())

	var items []svcbs.CbsRemoteDisksItemModel
	resp.Diagnostics.Append(result.RemoteDiskSet.ElementsAs(context.Background(), &items, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, items, 0)
}

// TestCbsRemoteDisks_ReadApiError covers an API-level failure: the error must
// surface through diagnostics instead of silently persisting empty state.
func TestCbsRemoteDisks_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	sdkClient := &cbsv20170312.Client{}
	patches.ApplyMethodReturn(client, "UseCbsV20170312Client", sdkClient)
	patches.ApplyMethodFunc(sdkClient, "DescribeRemoteDisks", func(request *cbsv20170312.DescribeRemoteDisksRequest) (*cbsv20170312.DescribeRemoteDisksResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svcbs.NewCbsRemoteDisksDataSource().(*svcbs.CbsRemoteDisksDataSource)
	setCbsRemoteDisksClient(ds, client)

	sch := cbsRemoteDisksSchema(t)
	raw := buildCbsRemoteDisksRawValueNoFilters()
	req := newCbsRemoteDisksReadRequest(sch, raw)
	resp := newCbsRemoteDisksReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}
