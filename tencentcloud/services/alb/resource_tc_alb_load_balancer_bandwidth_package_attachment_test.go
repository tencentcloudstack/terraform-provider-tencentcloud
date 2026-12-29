package alb_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	albv20251030 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/alb/v20251030"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/sharedmeta"
	svallb "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/alb"
)

const (
	albBandwidthPackageAttachmentTestLoadBalancerId     = "alb-12345678"
	albBandwidthPackageAttachmentTestBandwidthPackageId = "bwp-12345678"
	albBandwidthPackageAttachmentTestOtherPackageId     = "bwp-87654321"
	albBandwidthPackageAttachmentTestId                 = "alb-12345678#bwp-12345678"
	albBandwidthPackageAttachmentTestRequestId          = "fake-request-id"
)

// albBandwidthPackageAttachmentStr returns a pointer to the given string.
func albBandwidthPackageAttachmentStr(v string) *string { return &v }

// albBandwidthPackageAttachmentTestTimeoutsAttrTypes mirrors the timeouts
// block attributes declared by the resource schema.
func albBandwidthPackageAttachmentTestTimeoutsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"delete": types.StringType,
	}
}

// albBandwidthPackageAttachmentTestTimeouts builds a short user timeout so
// the wait path is exercised without waiting minutes.
func albBandwidthPackageAttachmentTestTimeouts() resourcetimeouts.Value {
	return resourcetimeouts.Value{Object: types.ObjectValueMust(
		albBandwidthPackageAttachmentTestTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue("5s"),
			"delete": types.StringValue("5s"),
		},
	)}
}

// albBandwidthPackageAttachmentTestModel builds the terraform model used for
// plan/state. Every unset attribute carries an explicit typed null value.
func albBandwidthPackageAttachmentTestModel() svallb.AlbLoadBalancerBandwidthPackageAttachmentResourceModel {
	return svallb.AlbLoadBalancerBandwidthPackageAttachmentResourceModel{
		Id:                 types.StringValue(albBandwidthPackageAttachmentTestId),
		LoadBalancerId:     types.StringValue(albBandwidthPackageAttachmentTestLoadBalancerId),
		BandwidthPackageId: types.StringValue(albBandwidthPackageAttachmentTestBandwidthPackageId),
		Timeouts:           albBandwidthPackageAttachmentTestTimeouts(),
	}
}

// albBandwidthPackageAttachmentTestDetail builds the DescribeLoadBalancerDetail
// answer carrying the given bandwidth package binding.
func albBandwidthPackageAttachmentTestDetail(bandwidthPackageId string) *albv20251030.LoadBalancerDetail {
	return &albv20251030.LoadBalancerDetail{
		LoadBalancerId: albBandwidthPackageAttachmentStr(albBandwidthPackageAttachmentTestLoadBalancerId),
		LoadBalancerBillingConfig: &albv20251030.LoadBalancerBillingConfig{
			ChargeType:         albBandwidthPackageAttachmentStr("POSTPAID_BY_HOUR"),
			BandwidthPackageId: albBandwidthPackageAttachmentStr(bandwidthPackageId),
		},
	}
}

// albBandwidthPackageAttachmentTestContext wires the resource to a configured
// client.
type albBandwidthPackageAttachmentTestContext struct {
	resource resource.Resource
	schema   schema.Schema
	client   *connectivity.TencentCloudClient
}

func newAlbBandwidthPackageAttachmentTestContext(t *testing.T) *albBandwidthPackageAttachmentTestContext {
	t.Helper()

	client := &connectivity.TencentCloudClient{}

	res := svallb.NewAlbLoadBalancerBandwidthPackageAttachmentResource()
	configured, ok := res.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithConfigure")
	}

	var configureResp resource.ConfigureResponse
	configured.Configure(
		context.Background(),
		resource.ConfigureRequest{ProviderData: &sharedmeta.ProviderMeta{Client: client}},
		&configureResp,
	)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("failed to configure resource: %v", configureResp.Diagnostics.Errors())
	}

	var schemaResp resource.SchemaResponse
	res.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("failed to build schema: %v", schemaResp.Diagnostics.Errors())
	}

	return &albBandwidthPackageAttachmentTestContext{resource: res, schema: schemaResp.Schema, client: client}
}

func (c *albBandwidthPackageAttachmentTestContext) plan(t *testing.T, m svallb.AlbLoadBalancerBandwidthPackageAttachmentResourceModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: c.schema}
	if diags := plan.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build plan: %v", diags.Errors())
	}

	return plan
}

func (c *albBandwidthPackageAttachmentTestContext) state(t *testing.T, m svallb.AlbLoadBalancerBandwidthPackageAttachmentResourceModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: c.schema}
	if diags := state.Set(context.Background(), m); diags.HasError() {
		t.Fatalf("failed to build state: %v", diags.Errors())
	}

	return state
}

// patchAlbBandwidthPackageAttachmentSdkClient stubs the versioned client
// accessor and returns the mock SDK client.
func patchAlbBandwidthPackageAttachmentSdkClient(patches *gomonkey.Patches, client *connectivity.TencentCloudClient) *albv20251030.Client {
	albClient := &albv20251030.Client{}
	patches.ApplyMethodReturn(client, "UseAlbV20251030Client", albClient)

	return albClient
}

// stubAlbBandwidthPackageAttachmentDetail stubs DescribeLoadBalancerDetail with
// a fixed answer.
func stubAlbBandwidthPackageAttachmentDetail(patches *gomonkey.Patches, albClient *albv20251030.Client, detail *albv20251030.LoadBalancerDetail) {
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetailWithContext", func(_ context.Context, req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		return &albv20251030.DescribeLoadBalancerDetailResponse{Response: &albv20251030.DescribeLoadBalancerDetailResponseParams{
			LoadBalancerDetail: detail,
			RequestId:          albBandwidthPackageAttachmentStr(albBandwidthPackageAttachmentTestRequestId),
		}}, nil
	})
}

// stubAlbBandwidthPackageAttachmentDetailError stubs DescribeLoadBalancerDetail
// with a fixed error.
func stubAlbBandwidthPackageAttachmentDetailError(patches *gomonkey.Patches, albClient *albv20251030.Client, err error) {
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetailWithContext", func(_ context.Context, req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		return nil, err
	})
}

// stubAlbBandwidthPackageAttachmentAsyncJobs stubs DescribeAsyncJobs to answer
// the terminal Succeeded status on the first poll.
func stubAlbBandwidthPackageAttachmentAsyncJobs(patches *gomonkey.Patches, albClient *albv20251030.Client) {
	patches.ApplyMethodFunc(albClient, "DescribeAsyncJobsWithContext", func(_ context.Context, req *albv20251030.DescribeAsyncJobsRequest) (*albv20251030.DescribeAsyncJobsResponse, error) {
		return &albv20251030.DescribeAsyncJobsResponse{Response: &albv20251030.DescribeAsyncJobsResponseParams{
			Jobs: []*albv20251030.Job{
				{
					ApiName:   albBandwidthPackageAttachmentStr("AssociateBandwidthPackageWithLoadBalancer"),
					RequestId: albBandwidthPackageAttachmentStr(albBandwidthPackageAttachmentTestRequestId),
					Status:    albBandwidthPackageAttachmentStr("Succeeded"),
				},
			},
			RequestId: albBandwidthPackageAttachmentStr(albBandwidthPackageAttachmentTestRequestId),
		}}, nil
	})
}

// TestAlbBandwidthPackageAttachmentMetadata verifies the registered type name.
func TestAlbBandwidthPackageAttachmentMetadata(t *testing.T) {
	ctx := newAlbBandwidthPackageAttachmentTestContext(t)

	var metadataResp resource.MetadataResponse
	ctx.resource.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "tencentcloud"}, &metadataResp)
	if metadataResp.TypeName != "tencentcloud_alb_load_balancer_bandwidth_package_attachment" {
		t.Errorf("type name = %q, want tencentcloud_alb_load_balancer_bandwidth_package_attachment", metadataResp.TypeName)
	}
}

// TestAlbBandwidthPackageAttachmentCreateSuccess verifies Create sends the bind
// request, waits for the async task, composes the parent-first composite id
// and reads the binding back from the load balancer detail.
func TestAlbBandwidthPackageAttachmentCreateSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbBandwidthPackageAttachmentTestContext(t)
	albClient := patchAlbBandwidthPackageAttachmentSdkClient(patches, ctx.client)

	var captured *albv20251030.AssociateBandwidthPackageWithLoadBalancerRequest
	patches.ApplyMethodFunc(albClient, "AssociateBandwidthPackageWithLoadBalancerWithContext", func(_ context.Context, req *albv20251030.AssociateBandwidthPackageWithLoadBalancerRequest) (*albv20251030.AssociateBandwidthPackageWithLoadBalancerResponse, error) {
		captured = req

		return &albv20251030.AssociateBandwidthPackageWithLoadBalancerResponse{Response: &albv20251030.AssociateBandwidthPackageWithLoadBalancerResponseParams{
			RequestId: albBandwidthPackageAttachmentStr(albBandwidthPackageAttachmentTestRequestId),
		}}, nil
	})

	var polledRequestIds []string
	patches.ApplyMethodFunc(albClient, "DescribeAsyncJobsWithContext", func(_ context.Context, req *albv20251030.DescribeAsyncJobsRequest) (*albv20251030.DescribeAsyncJobsResponse, error) {
		for _, id := range req.RequestIds {
			if id != nil {
				polledRequestIds = append(polledRequestIds, *id)
			}
		}

		return &albv20251030.DescribeAsyncJobsResponse{Response: &albv20251030.DescribeAsyncJobsResponseParams{
			Jobs: []*albv20251030.Job{
				{
					RequestId: albBandwidthPackageAttachmentStr(albBandwidthPackageAttachmentTestRequestId),
					Status:    albBandwidthPackageAttachmentStr("Succeeded"),
				},
			},
			RequestId: albBandwidthPackageAttachmentStr(albBandwidthPackageAttachmentTestRequestId),
		}}, nil
	})
	stubAlbBandwidthPackageAttachmentDetail(patches, albClient, albBandwidthPackageAttachmentTestDetail(albBandwidthPackageAttachmentTestBandwidthPackageId))

	model := albBandwidthPackageAttachmentTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("AssociateBandwidthPackageWithLoadBalancer request is nil")
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albBandwidthPackageAttachmentTestLoadBalancerId {
		t.Errorf("bind request load_balancer_id = %v, want %q", captured.LoadBalancerId, albBandwidthPackageAttachmentTestLoadBalancerId)
	}
	if captured.BandwidthPackageId == nil || *captured.BandwidthPackageId != albBandwidthPackageAttachmentTestBandwidthPackageId {
		t.Errorf("bind request bandwidth_package_id = %v, want %q", captured.BandwidthPackageId, albBandwidthPackageAttachmentTestBandwidthPackageId)
	}
	if captured.ClientToken == nil || *captured.ClientToken == "" {
		t.Error("bind request client_token should be generated")
	}
	if len(polledRequestIds) != 1 || polledRequestIds[0] != albBandwidthPackageAttachmentTestRequestId {
		t.Errorf("DescribeAsyncJobs polled with %v, want [%q]", polledRequestIds, albBandwidthPackageAttachmentTestRequestId)
	}

	var got svallb.AlbLoadBalancerBandwidthPackageAttachmentResourceModel
	if diags := createResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.Id.ValueString() != albBandwidthPackageAttachmentTestId {
		t.Errorf("id = %q, want the parent-first composite %q", got.Id.ValueString(), albBandwidthPackageAttachmentTestId)
	}
}

// TestAlbBandwidthPackageAttachmentCreateApiError verifies a bind failure
// surfaces as an error diagnostic.
func TestAlbBandwidthPackageAttachmentCreateApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbBandwidthPackageAttachmentTestContext(t)
	albClient := patchAlbBandwidthPackageAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "AssociateBandwidthPackageWithLoadBalancerWithContext", func(_ context.Context, req *albv20251030.AssociateBandwidthPackageWithLoadBalancerRequest) (*albv20251030.AssociateBandwidthPackageWithLoadBalancerResponse, error) {
		return nil, fmt.Errorf("associate failed")
	})

	model := albBandwidthPackageAttachmentTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail on an API error")
	}
}

// TestAlbBandwidthPackageAttachmentCreateWaitFailed verifies a failed async
// task surfaces as an error diagnostic.
func TestAlbBandwidthPackageAttachmentCreateWaitFailed(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbBandwidthPackageAttachmentTestContext(t)
	albClient := patchAlbBandwidthPackageAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "AssociateBandwidthPackageWithLoadBalancerWithContext", func(_ context.Context, req *albv20251030.AssociateBandwidthPackageWithLoadBalancerRequest) (*albv20251030.AssociateBandwidthPackageWithLoadBalancerResponse, error) {
		return &albv20251030.AssociateBandwidthPackageWithLoadBalancerResponse{Response: &albv20251030.AssociateBandwidthPackageWithLoadBalancerResponseParams{
			RequestId: albBandwidthPackageAttachmentStr(albBandwidthPackageAttachmentTestRequestId),
		}}, nil
	})
	patches.ApplyMethodFunc(albClient, "DescribeAsyncJobsWithContext", func(_ context.Context, req *albv20251030.DescribeAsyncJobsRequest) (*albv20251030.DescribeAsyncJobsResponse, error) {
		return &albv20251030.DescribeAsyncJobsResponse{Response: &albv20251030.DescribeAsyncJobsResponseParams{
			Jobs: []*albv20251030.Job{
				{
					RequestId: albBandwidthPackageAttachmentStr(albBandwidthPackageAttachmentTestRequestId),
					Status:    albBandwidthPackageAttachmentStr("Failed"),
				},
			},
			RequestId: albBandwidthPackageAttachmentStr(albBandwidthPackageAttachmentTestRequestId),
		}}, nil
	})

	model := albBandwidthPackageAttachmentTestModel()
	var createResp resource.CreateResponse
	createResp.State = ctx.state(t, model)
	ctx.resource.Create(context.Background(), resource.CreateRequest{Plan: ctx.plan(t, model)}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("Create should fail when the async task fails")
	}
}

// TestAlbBandwidthPackageAttachmentReadSuccess verifies Read splits the
// composite id and checks the binding in the parent load balancer detail.
func TestAlbBandwidthPackageAttachmentReadSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbBandwidthPackageAttachmentTestContext(t)
	albClient := patchAlbBandwidthPackageAttachmentSdkClient(patches, ctx.client)

	var gotLoadBalancerId string
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetailWithContext", func(_ context.Context, req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		if req.LoadBalancerId != nil {
			gotLoadBalancerId = *req.LoadBalancerId
		}

		return &albv20251030.DescribeLoadBalancerDetailResponse{Response: &albv20251030.DescribeLoadBalancerDetailResponseParams{
			LoadBalancerDetail: albBandwidthPackageAttachmentTestDetail(albBandwidthPackageAttachmentTestBandwidthPackageId),
			RequestId:          albBandwidthPackageAttachmentStr(albBandwidthPackageAttachmentTestRequestId),
		}}, nil
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albBandwidthPackageAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albBandwidthPackageAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics.Errors())
	}

	if gotLoadBalancerId != albBandwidthPackageAttachmentTestLoadBalancerId {
		t.Errorf("DescribeLoadBalancerDetail called with %q, want %q", gotLoadBalancerId, albBandwidthPackageAttachmentTestLoadBalancerId)
	}

	var got svallb.AlbLoadBalancerBandwidthPackageAttachmentResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.BandwidthPackageId.ValueString() != albBandwidthPackageAttachmentTestBandwidthPackageId {
		t.Errorf("bandwidth_package_id = %q, want %q", got.BandwidthPackageId.ValueString(), albBandwidthPackageAttachmentTestBandwidthPackageId)
	}
}

// TestAlbBandwidthPackageAttachmentReadNotFound verifies that a load balancer
// detail carrying another bandwidth package drops the resource from state.
func TestAlbBandwidthPackageAttachmentReadNotFound(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbBandwidthPackageAttachmentTestContext(t)
	albClient := patchAlbBandwidthPackageAttachmentSdkClient(patches, ctx.client)
	stubAlbBandwidthPackageAttachmentDetail(patches, albClient, albBandwidthPackageAttachmentTestDetail(albBandwidthPackageAttachmentTestOtherPackageId))

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albBandwidthPackageAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albBandwidthPackageAttachmentTestModel())}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read should not error on a binding that is gone: %v", readResp.Diagnostics.Errors())
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("state should be removed after the binding is confirmed gone")
	}
}

// TestAlbBandwidthPackageAttachmentReadApiError verifies a describe failure
// surfaces as an error diagnostic.
func TestAlbBandwidthPackageAttachmentReadApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbBandwidthPackageAttachmentTestContext(t)
	albClient := patchAlbBandwidthPackageAttachmentSdkClient(patches, ctx.client)
	patches.ApplyMethodFunc(albClient, "DescribeLoadBalancerDetailWithContext", func(_ context.Context, req *albv20251030.DescribeLoadBalancerDetailRequest) (*albv20251030.DescribeLoadBalancerDetailResponse, error) {
		return nil, fmt.Errorf("describe failed")
	})

	var readResp resource.ReadResponse
	readResp.State = ctx.state(t, albBandwidthPackageAttachmentTestModel())
	ctx.resource.Read(context.Background(), resource.ReadRequest{State: ctx.state(t, albBandwidthPackageAttachmentTestModel())}, &readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read should fail on a transport error")
	}
}

// TestAlbBandwidthPackageAttachmentDeleteSuccess verifies Delete splits the
// composite id into the unbind request and waits for the async task.
func TestAlbBandwidthPackageAttachmentDeleteSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbBandwidthPackageAttachmentTestContext(t)
	albClient := patchAlbBandwidthPackageAttachmentSdkClient(patches, ctx.client)
	// Delete preflights the binding through DescribeLoadBalancerDetail; the
	// package is still bound so the unbind call below is exercised.
	stubAlbBandwidthPackageAttachmentDetail(patches, albClient, albBandwidthPackageAttachmentTestDetail(albBandwidthPackageAttachmentTestBandwidthPackageId))

	var captured *albv20251030.DisassociateBandwidthPackageFromLoadBalancerRequest
	patches.ApplyMethodFunc(albClient, "DisassociateBandwidthPackageFromLoadBalancerWithContext", func(_ context.Context, req *albv20251030.DisassociateBandwidthPackageFromLoadBalancerRequest) (*albv20251030.DisassociateBandwidthPackageFromLoadBalancerResponse, error) {
		captured = req

		return &albv20251030.DisassociateBandwidthPackageFromLoadBalancerResponse{Response: &albv20251030.DisassociateBandwidthPackageFromLoadBalancerResponseParams{
			RequestId: albBandwidthPackageAttachmentStr(albBandwidthPackageAttachmentTestRequestId),
		}}, nil
	})
	stubAlbBandwidthPackageAttachmentAsyncJobs(patches, albClient)

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albBandwidthPackageAttachmentTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", deleteResp.Diagnostics.Errors())
	}

	if captured == nil {
		t.Fatal("DisassociateBandwidthPackageFromLoadBalancer request is nil")
	}
	if captured.LoadBalancerId == nil || *captured.LoadBalancerId != albBandwidthPackageAttachmentTestLoadBalancerId {
		t.Errorf("unbind request load_balancer_id = %v, want %q", captured.LoadBalancerId, albBandwidthPackageAttachmentTestLoadBalancerId)
	}
	if captured.BandwidthPackageId == nil || *captured.BandwidthPackageId != albBandwidthPackageAttachmentTestBandwidthPackageId {
		t.Errorf("unbind request bandwidth_package_id = %v, want %q", captured.BandwidthPackageId, albBandwidthPackageAttachmentTestBandwidthPackageId)
	}
}

// TestAlbBandwidthPackageAttachmentDeleteApiError verifies an unbind failure
// surfaces as an error diagnostic.
func TestAlbBandwidthPackageAttachmentDeleteApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbBandwidthPackageAttachmentTestContext(t)
	albClient := patchAlbBandwidthPackageAttachmentSdkClient(patches, ctx.client)
	// The package is still bound, so Delete proceeds to the unbind call that
	// this test makes fail.
	stubAlbBandwidthPackageAttachmentDetail(patches, albClient, albBandwidthPackageAttachmentTestDetail(albBandwidthPackageAttachmentTestBandwidthPackageId))
	patches.ApplyMethodFunc(albClient, "DisassociateBandwidthPackageFromLoadBalancerWithContext", func(_ context.Context, req *albv20251030.DisassociateBandwidthPackageFromLoadBalancerRequest) (*albv20251030.DisassociateBandwidthPackageFromLoadBalancerResponse, error) {
		return nil, fmt.Errorf("disassociate failed")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albBandwidthPackageAttachmentTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail on an API error")
	}
}

// TestAlbBandwidthPackageAttachmentDeleteAlreadyUnboundSuccess verifies Delete
// is idempotent when the bandwidth package is already detached: the describe
// preflight sees a foreign/empty binding and the destroy succeeds without
// issuing the unbind call (which the API rejects with a permanent
// InvalidParameter error).
func TestAlbBandwidthPackageAttachmentDeleteAlreadyUnboundSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbBandwidthPackageAttachmentTestContext(t)
	albClient := patchAlbBandwidthPackageAttachmentSdkClient(patches, ctx.client)
	// The parent load balancer exists but carries another (or no) bandwidth
	// package.
	stubAlbBandwidthPackageAttachmentDetail(patches, albClient, albBandwidthPackageAttachmentTestDetail(albBandwidthPackageAttachmentTestOtherPackageId))

	disassociateCalls := 0
	patches.ApplyMethodFunc(albClient, "DisassociateBandwidthPackageFromLoadBalancerWithContext", func(_ context.Context, req *albv20251030.DisassociateBandwidthPackageFromLoadBalancerRequest) (*albv20251030.DisassociateBandwidthPackageFromLoadBalancerResponse, error) {
		disassociateCalls++

		return nil, fmt.Errorf("DisassociateBandwidthPackageFromLoadBalancer should not be called for an unbound package")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albBandwidthPackageAttachmentTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete should succeed when the attachment is already unbound: %v", deleteResp.Diagnostics.Errors())
	}
	if disassociateCalls != 0 {
		t.Errorf("DisassociateBandwidthPackageFromLoadBalancer was called %d time(s), want 0", disassociateCalls)
	}
}

// TestAlbBandwidthPackageAttachmentDeleteLoadBalancerNotFoundSuccess verifies
// Delete succeeds without unbinding when the parent load balancer is confirmed
// gone: the DescribeLoadBalancerDetail API answers ResourceNotFound for a
// deleted instance, which the service method translates into the shared
// ErrNotFound sentinel (see TestAlbLoadBalancerReadTreatsResourceNotFoundAsGone),
// and Delete treats that sentinel as "nothing left to detach".
func TestAlbBandwidthPackageAttachmentDeleteLoadBalancerNotFoundSuccess(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbBandwidthPackageAttachmentTestContext(t)
	albClient := patchAlbBandwidthPackageAttachmentSdkClient(patches, ctx.client)
	stubAlbBandwidthPackageAttachmentDetailError(patches, albClient, sdkErrors.NewTencentCloudSDKError(albv20251030.RESOURCENOTFOUND_LOADBALANCER, "the load balancer does not exist", albBandwidthPackageAttachmentTestRequestId))

	disassociateCalls := 0
	patches.ApplyMethodFunc(albClient, "DisassociateBandwidthPackageFromLoadBalancerWithContext", func(_ context.Context, req *albv20251030.DisassociateBandwidthPackageFromLoadBalancerRequest) (*albv20251030.DisassociateBandwidthPackageFromLoadBalancerResponse, error) {
		disassociateCalls++

		return nil, fmt.Errorf("DisassociateBandwidthPackageFromLoadBalancer should not be called when the load balancer is gone")
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albBandwidthPackageAttachmentTestModel())}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete should succeed when the parent load balancer is gone: %v", deleteResp.Diagnostics.Errors())
	}
	if disassociateCalls != 0 {
		t.Errorf("DisassociateBandwidthPackageFromLoadBalancer was called %d time(s), want 0", disassociateCalls)
	}
}

// TestAlbBandwidthPackageAttachmentDeletePreflightApiError verifies a describe
// preflight failure that is not a "not found" answer is surfaced instead of
// being swallowed.
func TestAlbBandwidthPackageAttachmentDeletePreflightApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbBandwidthPackageAttachmentTestContext(t)
	albClient := patchAlbBandwidthPackageAttachmentSdkClient(patches, ctx.client)
	stubAlbBandwidthPackageAttachmentDetailError(patches, albClient, fmt.Errorf("describe failed"))

	disassociateCalls := 0
	patches.ApplyMethodFunc(albClient, "DisassociateBandwidthPackageFromLoadBalancerWithContext", func(_ context.Context, req *albv20251030.DisassociateBandwidthPackageFromLoadBalancerRequest) (*albv20251030.DisassociateBandwidthPackageFromLoadBalancerResponse, error) {
		disassociateCalls++

		return nil, nil
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albBandwidthPackageAttachmentTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail when the describe preflight fails with a non-NotFound error")
	}
	if disassociateCalls != 0 {
		t.Errorf("DisassociateBandwidthPackageFromLoadBalancer was called %d time(s), want 0", disassociateCalls)
	}
}

// TestAlbBandwidthPackageAttachmentDeleteBoundStillFailsOnApiError verifies a
// genuinely bound package whose unbind API call fails (e.g. the permanent
// InvalidParameter error) still surfaces as an error diagnostic: the preflight
// must not swallow real failures.
func TestAlbBandwidthPackageAttachmentDeleteBoundStillFailsOnApiError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()

	ctx := newAlbBandwidthPackageAttachmentTestContext(t)
	albClient := patchAlbBandwidthPackageAttachmentSdkClient(patches, ctx.client)
	stubAlbBandwidthPackageAttachmentDetail(patches, albClient, albBandwidthPackageAttachmentTestDetail(albBandwidthPackageAttachmentTestBandwidthPackageId))

	disassociateCalls := 0
	patches.ApplyMethodFunc(albClient, "DisassociateBandwidthPackageFromLoadBalancerWithContext", func(_ context.Context, req *albv20251030.DisassociateBandwidthPackageFromLoadBalancerRequest) (*albv20251030.DisassociateBandwidthPackageFromLoadBalancerResponse, error) {
		disassociateCalls++

		return nil, sdkErrors.NewTencentCloudSDKError("InvalidParameter", "A parameter `BandwidthPackageId` specified in the request is not valid.", albBandwidthPackageAttachmentTestRequestId)
	})

	var deleteResp resource.DeleteResponse
	ctx.resource.Delete(context.Background(), resource.DeleteRequest{State: ctx.state(t, albBandwidthPackageAttachmentTestModel())}, &deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete should fail when the unbind API rejects a still-bound package")
	}
	if disassociateCalls != 1 {
		t.Errorf("DisassociateBandwidthPackageFromLoadBalancer was called %d time(s), want 1", disassociateCalls)
	}
}

// TestAlbBandwidthPackageAttachmentImportState verifies the composite id is
// split into the id and both segment attributes.
func TestAlbBandwidthPackageAttachmentImportState(t *testing.T) {
	ctx := newAlbBandwidthPackageAttachmentTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: albBandwidthPackageAttachmentTestId}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics.Errors())
	}

	var got svallb.AlbLoadBalancerBandwidthPackageAttachmentResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back state: %v", diags.Errors())
	}
	if got.LoadBalancerId.ValueString() != albBandwidthPackageAttachmentTestLoadBalancerId || got.BandwidthPackageId.ValueString() != albBandwidthPackageAttachmentTestBandwidthPackageId {
		t.Errorf("segments = %q / %q, want %q / %q", got.LoadBalancerId.ValueString(), got.BandwidthPackageId.ValueString(), albBandwidthPackageAttachmentTestLoadBalancerId, albBandwidthPackageAttachmentTestBandwidthPackageId)
	}
}

// albBandwidthPackageAttachmentTestTimeoutsWith builds a `timeouts` block
// value carrying the given create/delete spellings.
func albBandwidthPackageAttachmentTestTimeoutsWith(create, delete string) resourcetimeouts.Value {
	return resourcetimeouts.Value{Object: types.ObjectValueMust(
		albBandwidthPackageAttachmentTestTimeoutsAttrTypes(),
		map[string]attr.Value{
			"create": types.StringValue(create),
			"delete": types.StringValue(delete),
		},
	)}
}

// runAlbBandwidthPackageAttachmentModifyPlan invokes ModifyPlan with the given
// state, config and planned models and returns the resulting plan model.
func runAlbBandwidthPackageAttachmentModifyPlan(t *testing.T, ctx *albBandwidthPackageAttachmentTestContext, stateModel, configModel, plannedModel svallb.AlbLoadBalancerBandwidthPackageAttachmentResourceModel) svallb.AlbLoadBalancerBandwidthPackageAttachmentResourceModel {
	t.Helper()

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithModifyPlan")
	}

	configPlan := ctx.plan(t, configModel)
	modifyResp := resource.ModifyPlanResponse{}
	modifyResp.Plan = ctx.plan(t, plannedModel)
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: configPlan.Raw},
		State:  ctx.state(t, stateModel),
		Plan:   ctx.plan(t, plannedModel),
	}, &modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed: %v", modifyResp.Diagnostics.Errors())
	}

	var got svallb.AlbLoadBalancerBandwidthPackageAttachmentResourceModel
	if diags := modifyResp.Plan.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("failed to read back plan: %v", diags.Errors())
	}

	return got
}

// TestAlbBandwidthPackageAttachmentModifyPlanTimeoutsEquivalentDuration verifies
// that ModifyPlan reconciles the `timeouts` block by duration semantics: the same
// wait budget spelled differently in config (`900s` vs the `15m` in state) keeps
// the state spelling instead of planning a cosmetic in-place update that would
// never converge.
func TestAlbBandwidthPackageAttachmentModifyPlanTimeoutsEquivalentDuration(t *testing.T) {
	ctx := newAlbBandwidthPackageAttachmentTestContext(t)

	stateModel := albBandwidthPackageAttachmentTestModel()
	stateModel.Timeouts = albBandwidthPackageAttachmentTestTimeoutsWith("15m", "5s")

	configModel := albBandwidthPackageAttachmentTestModel()
	configModel.Timeouts = albBandwidthPackageAttachmentTestTimeoutsWith("900s", "5s")

	plannedModel := albBandwidthPackageAttachmentTestModel()
	plannedModel.Timeouts = configModel.Timeouts

	got := runAlbBandwidthPackageAttachmentModifyPlan(t, ctx, stateModel, configModel, plannedModel)

	create := got.Timeouts.Attributes()["create"].(types.String)
	if create.ValueString() != "15m" {
		t.Errorf("planned timeouts.create = %q, want the state spelling %q (no cosmetic diff)", create.ValueString(), "15m")
	}
}

// TestAlbBandwidthPackageAttachmentModifyPlanTimeoutsDifferentDuration verifies
// that a genuinely different duration in config is left untouched by ModifyPlan
// so Terraform still plans the in-place timeouts update.
func TestAlbBandwidthPackageAttachmentModifyPlanTimeoutsDifferentDuration(t *testing.T) {
	ctx := newAlbBandwidthPackageAttachmentTestContext(t)

	stateModel := albBandwidthPackageAttachmentTestModel()
	stateModel.Timeouts = albBandwidthPackageAttachmentTestTimeoutsWith("15m", "5s")

	configModel := albBandwidthPackageAttachmentTestModel()
	configModel.Timeouts = albBandwidthPackageAttachmentTestTimeoutsWith("20m", "5s")

	plannedModel := albBandwidthPackageAttachmentTestModel()
	plannedModel.Timeouts = configModel.Timeouts

	got := runAlbBandwidthPackageAttachmentModifyPlan(t, ctx, stateModel, configModel, plannedModel)

	create := got.Timeouts.Attributes()["create"].(types.String)
	if create.ValueString() != "20m" {
		t.Errorf("planned timeouts.create = %q, want the configured %q (diff preserved)", create.ValueString(), "20m")
	}
}

// TestAlbBandwidthPackageAttachmentModifyPlanCreateDestroyNoPanic verifies that
// ModifyPlan stays a no-op on the create (null prior state) and destroy (null
// proposed plan) paths.
func TestAlbBandwidthPackageAttachmentModifyPlanCreateDestroyNoPanic(t *testing.T) {
	ctx := newAlbBandwidthPackageAttachmentTestContext(t)

	modifier, ok := ctx.resource.(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("resource does not implement resource.ResourceWithModifyPlan")
	}

	model := albBandwidthPackageAttachmentTestModel()
	modifyPlan := ctx.plan(t, model)

	// Destroy: null proposed plan.
	var destroyResp resource.ModifyPlanResponse
	destroyResp.Plan = modifyPlan
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: modifyPlan.Raw},
		State:  ctx.state(t, model),
		Plan:   tfsdk.Plan{Schema: ctx.schema},
	}, &destroyResp)
	if destroyResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed on destroy: %v", destroyResp.Diagnostics.Errors())
	}

	// Create: null prior state.
	var createResp resource.ModifyPlanResponse
	createResp.Plan = modifyPlan
	modifier.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: ctx.schema, Raw: modifyPlan.Raw},
		State:  tfsdk.State{Schema: ctx.schema},
		Plan:   modifyPlan,
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan failed on create: %v", createResp.Diagnostics.Errors())
	}
}

// TestAlbBandwidthPackageAttachmentImportStateInvalidId verifies a malformed
// id is rejected instead of producing a half-filled state.
func TestAlbBandwidthPackageAttachmentImportStateInvalidId(t *testing.T) {
	ctx := newAlbBandwidthPackageAttachmentTestContext(t)

	importer, ok := ctx.resource.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement resource.ResourceWithImportState")
	}

	resp := resource.ImportStateResponse{State: tfsdk.State{
		Schema: ctx.schema,
		Raw:    tftypes.NewValue(ctx.schema.Type().TerraformType(context.Background()), nil),
	}}
	importer.ImportState(context.Background(), resource.ImportStateRequest{ID: "only-one-segment"}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("ImportState should reject an id without both segments")
	}
}
