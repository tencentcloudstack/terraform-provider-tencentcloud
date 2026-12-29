package tione_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svtione "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/tione"
)

func tioneBillingResourceGroupAttachedWorkspacesStr(s string) *string { return &s }
func tioneBillingResourceGroupAttachedWorkspacesInt64(v int64) *int64 { return &v }
func tioneBillingResourceGroupAttachedWorkspacesBool(v bool) *bool    { return &v }

// tioneBillingResourceGroupAttachedWorkspacesSchema returns the framework data
// source schema used to build the raw config/state value.
func tioneBillingResourceGroupAttachedWorkspacesSchema(t *testing.T) schema.Schema {
	d := svtione.NewTioneBillingResourceGroupAttachedWorkspacesDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("failed to build data source schema: %v", resp.Diagnostics)
	}

	return resp.Schema
}

// tioneBillingResourceGroupAttachedWorkspacesTaskResourceInfoType builds the
// tftypes.Object type for a task_resource_infos element.
func tioneBillingResourceGroupAttachedWorkspacesTaskResourceInfoType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"cpu_num":        tftypes.Number,
			"memory":         tftypes.Number,
			"gpu_num":        tftypes.Number,
			"gpu_type":       tftypes.String,
			"instance_count": tftypes.Number,
			"enable_rdma":    tftypes.Bool,
		},
	}
}

// tioneBillingResourceGroupAttachedWorkspacesInstanceType builds the
// tftypes.Object type for an instance_set element.
func tioneBillingResourceGroupAttachedWorkspacesInstanceType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"instance_id":   tftypes.String,
			"instance_name": tftypes.String,
		},
	}
}

// tioneBillingResourceGroupAttachedWorkspacesRunningJobType builds the
// tftypes.Object type for a running_jobs element.
func tioneBillingResourceGroupAttachedWorkspacesRunningJobType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"task_id":             tftypes.String,
			"task_name":           tftypes.String,
			"task_type":           tftypes.String,
			"task_status":         tftypes.String,
			"sub_uin":             tftypes.String,
			"sub_uin_name":        tftypes.String,
			"start_time":          tftypes.String,
			"task_resource_infos": tftypes.List{ElementType: tioneBillingResourceGroupAttachedWorkspacesTaskResourceInfoType()},
			"instance_set":        tftypes.List{ElementType: tioneBillingResourceGroupAttachedWorkspacesInstanceType()},
			"pod_names":           tftypes.List{ElementType: tftypes.String},
		},
	}
}

// tioneBillingResourceGroupAttachedWorkspacesItemType builds the tftypes.Object
// type for a workspaces element.
func tioneBillingResourceGroupAttachedWorkspacesItemType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"ti_project_id":   tftypes.String,
			"ti_project_name": tftypes.String,
			"running_jobs":    tftypes.List{ElementType: tioneBillingResourceGroupAttachedWorkspacesRunningJobType()},
		},
	}
}

// tioneBillingResourceGroupAttachedWorkspacesRootType builds the tftypes.Object
// type for the data source root, mirroring every schema attribute.
func tioneBillingResourceGroupAttachedWorkspacesRootType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                tftypes.String,
			"resource_group_id": tftypes.String,
			"ti_project_id":     tftypes.String,
			"workspaces":        tftypes.List{ElementType: tioneBillingResourceGroupAttachedWorkspacesItemType()},
		},
	}
}

// buildTioneBillingResourceGroupAttachedWorkspacesRawValue builds the raw
// config value with the given query inputs; every other attribute is unset.
func buildTioneBillingResourceGroupAttachedWorkspacesRawValue(resourceGroupId, tiProjectId string) tftypes.Value {
	var tiProjectIdVal tftypes.Value
	if tiProjectId == "" {
		tiProjectIdVal = tftypes.NewValue(tftypes.String, nil)
	} else {
		tiProjectIdVal = tftypes.NewValue(tftypes.String, tiProjectId)
	}

	attrs := map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, nil),
		"resource_group_id": tftypes.NewValue(tftypes.String, resourceGroupId),
		"ti_project_id":     tiProjectIdVal,
		"workspaces":        tftypes.NewValue(tftypes.List{ElementType: tioneBillingResourceGroupAttachedWorkspacesItemType()}, nil),
	}

	return tftypes.NewValue(tioneBillingResourceGroupAttachedWorkspacesRootType(), attrs)
}

// setTioneBillingResourceGroupAttachedWorkspacesClient injects a mock
// connectivity client into the data source instance via Configure.
func setTioneBillingResourceGroupAttachedWorkspacesClient(d *svtione.TioneBillingResourceGroupAttachedWorkspacesDataSource, client *connectivity.TencentCloudClient) {
	meta := &sharedmeta.ProviderMeta{Client: client}
	configureReq := datasource.ConfigureRequest{ProviderData: meta}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), configureReq, configureResp)
}

func newTioneBillingResourceGroupAttachedWorkspacesReadRequest(sch schema.Schema, raw tftypes.Value) datasource.ReadRequest {
	req := datasource.ReadRequest{}
	req.Config.Raw = raw
	req.Config.Schema = sch

	return req
}

func newTioneBillingResourceGroupAttachedWorkspacesReadResponse(sch schema.Schema) *datasource.ReadResponse {
	resp := &datasource.ReadResponse{}
	resp.State.Schema = sch

	return resp
}

// tioneBillingResourceGroupAttachedWorkspacesFakeWorkspace builds a fake SDK
// attached workspace.
func tioneBillingResourceGroupAttachedWorkspacesFakeWorkspace() *tionev20211111.ResourceGroupAttachedWorkspace {
	return &tionev20211111.ResourceGroupAttachedWorkspace{
		TiProjectId:   tioneBillingResourceGroupAttachedWorkspacesStr("1894671936558989312"),
		TiProjectName: tioneBillingResourceGroupAttachedWorkspacesStr("tf-space"),
		RunningJobs: []*tionev20211111.JobBrief{
			{
				TaskId:     tioneBillingResourceGroupAttachedWorkspacesStr("nb-12xv3495y35"),
				TaskName:   tioneBillingResourceGroupAttachedWorkspacesStr("tf-notebook"),
				TaskType:   tioneBillingResourceGroupAttachedWorkspacesStr("NOTEBOOK"),
				TaskStatus: tioneBillingResourceGroupAttachedWorkspacesStr("RUNNING"),
				SubUin:     tioneBillingResourceGroupAttachedWorkspacesStr("100034105135"),
				SubUinName: tioneBillingResourceGroupAttachedWorkspacesStr("user-a"),
				StartTime:  tioneBillingResourceGroupAttachedWorkspacesStr("2026-01-28 21:01:44"),
				TaskResourceInfos: []*tionev20211111.TaskResourceInfo{
					{
						CpuNum:        tioneBillingResourceGroupAttachedWorkspacesInt64(4000),
						Memory:        tioneBillingResourceGroupAttachedWorkspacesInt64(8192),
						GpuNum:        tioneBillingResourceGroupAttachedWorkspacesInt64(100),
						GpuType:       tioneBillingResourceGroupAttachedWorkspacesStr("T4"),
						InstanceCount: tioneBillingResourceGroupAttachedWorkspacesInt64(1),
						EnableRDMA:    tioneBillingResourceGroupAttachedWorkspacesBool(false),
					},
				},
				InstanceSet: []*tionev20211111.ResourceInstanceInfo{
					{
						InstanceId:   tioneBillingResourceGroupAttachedWorkspacesStr("ins-12345"),
						InstanceName: tioneBillingResourceGroupAttachedWorkspacesStr("tf-node"),
					},
				},
				PodNames: []*string{tioneBillingResourceGroupAttachedWorkspacesStr("tf-notebook-pod-0")},
			},
		},
	}
}

// TestTioneBillingResourceGroupAttachedWorkspaces_MetadataAndSchema validates
// metadata and schema definition.
func TestTioneBillingResourceGroupAttachedWorkspaces_MetadataAndSchema(t *testing.T) {
	d := svtione.NewTioneBillingResourceGroupAttachedWorkspacesDataSource()

	metaResp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), datasource.MetadataRequest{}, metaResp)
	assert.Equal(t, "tencentcloud_tione_billing_resource_group_attached_workspaces", metaResp.TypeName)

	sch := tioneBillingResourceGroupAttachedWorkspacesSchema(t)
	attrs := sch.Attributes

	assert.True(t, attrs["id"].(schema.StringAttribute).Computed)
	assert.True(t, attrs["resource_group_id"].(schema.StringAttribute).Required)
	assert.True(t, attrs["ti_project_id"].(schema.StringAttribute).Optional)
	assert.True(t, attrs["workspaces"].(schema.ListNestedAttribute).Computed)

	workspacesAttrs := attrs["workspaces"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, workspacesAttrs["ti_project_id"].(schema.StringAttribute).Computed)
	assert.True(t, workspacesAttrs["ti_project_name"].(schema.StringAttribute).Computed)
	assert.True(t, workspacesAttrs["running_jobs"].(schema.ListNestedAttribute).Computed)

	jobAttrs := workspacesAttrs["running_jobs"].(schema.ListNestedAttribute).NestedObject.Attributes
	assert.True(t, jobAttrs["task_id"].(schema.StringAttribute).Computed)
	assert.True(t, jobAttrs["pod_names"].(schema.ListAttribute).Computed)
	assert.True(t, jobAttrs["task_resource_infos"].(schema.ListNestedAttribute).Computed)
	assert.True(t, jobAttrs["instance_set"].(schema.ListNestedAttribute).Computed)

	assert.NotContains(t, attrs, "limit")
	assert.NotContains(t, attrs, "offset")
	assert.NotContains(t, attrs, "total_count")
}

// TestTioneBillingResourceGroupAttachedWorkspaces_ReadBasic tests a successful
// read with one record and asserts every leaf field is read back.
func TestTioneBillingResourceGroupAttachedWorkspaces_ReadBasic(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroupAttachedWorkspaces", func(request *tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesRequest) (*tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponse, error) {
		if request.ResourceGroupId == nil || *request.ResourceGroupId != "ersg-8jpj27jc" {
			t.Errorf("expected resource group id to be passed to the API request")
		}
		if request.TiProjectId == nil || *request.TiProjectId != "0" {
			t.Errorf("expected ti project id to be passed to the API request")
		}

		return &tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponse{Response: &tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponseParams{
			Workspaces: []*tionev20211111.ResourceGroupAttachedWorkspace{
				tioneBillingResourceGroupAttachedWorkspacesFakeWorkspace(),
			},
			RequestId: tioneBillingResourceGroupAttachedWorkspacesStr("fake-request-id"),
		}}, nil
	})

	ds := svtione.NewTioneBillingResourceGroupAttachedWorkspacesDataSource().(*svtione.TioneBillingResourceGroupAttachedWorkspacesDataSource)
	setTioneBillingResourceGroupAttachedWorkspacesClient(ds, client)

	sch := tioneBillingResourceGroupAttachedWorkspacesSchema(t)
	raw := buildTioneBillingResourceGroupAttachedWorkspacesRawValue("ersg-8jpj27jc", "0")
	req := newTioneBillingResourceGroupAttachedWorkspacesReadRequest(sch, raw)
	resp := newTioneBillingResourceGroupAttachedWorkspacesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneBillingResourceGroupAttachedWorkspacesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.NotEmpty(t, result.Id.ValueString())
	assert.False(t, result.Workspaces.IsNull())

	var workspaces []svtione.TioneBillingResourceGroupAttachedWorkspacesItemModel
	resp.Diagnostics.Append(result.Workspaces.ElementsAs(context.Background(), &workspaces, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, workspaces, 1)

	assert.Equal(t, "1894671936558989312", workspaces[0].TiProjectId.ValueString())
	assert.Equal(t, "tf-space", workspaces[0].TiProjectName.ValueString())
	assert.False(t, workspaces[0].RunningJobs.IsNull())

	var jobs []svtione.TioneBillingResourceGroupAttachedWorkspacesRunningJobModel
	resp.Diagnostics.Append(workspaces[0].RunningJobs.ElementsAs(context.Background(), &jobs, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, jobs, 1)

	assert.Equal(t, "nb-12xv3495y35", jobs[0].TaskId.ValueString())
	assert.Equal(t, "tf-notebook", jobs[0].TaskName.ValueString())
	assert.Equal(t, "NOTEBOOK", jobs[0].TaskType.ValueString())
	assert.Equal(t, "RUNNING", jobs[0].TaskStatus.ValueString())
	assert.Equal(t, "100034105135", jobs[0].SubUin.ValueString())
	assert.Equal(t, "user-a", jobs[0].SubUinName.ValueString())
	assert.Equal(t, "2026-01-28 21:01:44", jobs[0].StartTime.ValueString())

	var podNames []string
	resp.Diagnostics.Append(jobs[0].PodNames.ElementsAs(context.Background(), &podNames, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"tf-notebook-pod-0"}, podNames)

	var infos []svtione.TioneBillingResourceGroupAttachedWorkspacesTaskResourceInfoModel
	resp.Diagnostics.Append(jobs[0].TaskResourceInfos.ElementsAs(context.Background(), &infos, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, infos, 1)

	assert.Equal(t, int64(4000), infos[0].CpuNum.ValueInt64())
	assert.Equal(t, int64(8192), infos[0].Memory.ValueInt64())
	assert.Equal(t, int64(100), infos[0].GpuNum.ValueInt64())
	assert.Equal(t, "T4", infos[0].GpuType.ValueString())
	assert.Equal(t, int64(1), infos[0].InstanceCount.ValueInt64())
	assert.False(t, infos[0].EnableRDMA.ValueBool())

	var instances []svtione.TioneBillingResourceGroupAttachedWorkspacesInstanceModel
	resp.Diagnostics.Append(jobs[0].InstanceSet.ElementsAs(context.Background(), &instances, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, instances, 1)

	assert.Equal(t, "ins-12345", instances[0].InstanceId.ValueString())
	assert.Equal(t, "tf-node", instances[0].InstanceName.ValueString())
}

// TestTioneBillingResourceGroupAttachedWorkspaces_ReadEmpty covers an empty
// result: a legitimate answer, not a failure.
func TestTioneBillingResourceGroupAttachedWorkspaces_ReadEmpty(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroupAttachedWorkspaces", func(request *tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesRequest) (*tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponse, error) {
		return &tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponse{Response: &tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponseParams{}}, nil
	})

	ds := svtione.NewTioneBillingResourceGroupAttachedWorkspacesDataSource().(*svtione.TioneBillingResourceGroupAttachedWorkspacesDataSource)
	setTioneBillingResourceGroupAttachedWorkspacesClient(ds, client)

	sch := tioneBillingResourceGroupAttachedWorkspacesSchema(t)
	raw := buildTioneBillingResourceGroupAttachedWorkspacesRawValue("ersg-8jpj27jc", "")
	req := newTioneBillingResourceGroupAttachedWorkspacesReadRequest(sch, raw)
	resp := newTioneBillingResourceGroupAttachedWorkspacesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.False(t, resp.Diagnostics.HasError(), "expected no error diagnostics, got: %v", resp.Diagnostics)

	var result svtione.TioneBillingResourceGroupAttachedWorkspacesDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &result)...)
	assert.False(t, resp.Diagnostics.HasError())

	assert.False(t, result.Workspaces.IsNull())

	var workspaces []svtione.TioneBillingResourceGroupAttachedWorkspacesItemModel
	resp.Diagnostics.Append(result.Workspaces.ElementsAs(context.Background(), &workspaces, false)...)
	assert.False(t, resp.Diagnostics.HasError())
	assert.Len(t, workspaces, 0)
}

// TestTioneBillingResourceGroupAttachedWorkspaces_ReadApiError covers an
// API-level failure: the error must surface through diagnostics.
func TestTioneBillingResourceGroupAttachedWorkspaces_ReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	client := &connectivity.TencentCloudClient{}
	tioneClient := &tionev20211111.Client{}
	patches.ApplyMethodReturn(client, "UseTioneV20211111Client", tioneClient)
	patches.ApplyMethodFunc(tioneClient, "DescribeBillingResourceGroupAttachedWorkspaces", func(request *tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesRequest) (*tionev20211111.DescribeBillingResourceGroupAttachedWorkspacesResponse, error) {
		return nil, fmt.Errorf("mocked API error")
	})

	ds := svtione.NewTioneBillingResourceGroupAttachedWorkspacesDataSource().(*svtione.TioneBillingResourceGroupAttachedWorkspacesDataSource)
	setTioneBillingResourceGroupAttachedWorkspacesClient(ds, client)

	sch := tioneBillingResourceGroupAttachedWorkspacesSchema(t)
	raw := buildTioneBillingResourceGroupAttachedWorkspacesRawValue("ersg-8jpj27jc", "0")
	req := newTioneBillingResourceGroupAttachedWorkspacesReadRequest(sch, raw)
	resp := newTioneBillingResourceGroupAttachedWorkspacesReadResponse(sch)

	ds.Read(context.Background(), req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "expected error diagnostics for API failure")
}
