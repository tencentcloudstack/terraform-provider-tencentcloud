package tke

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	int64validator "github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	tkev20180525 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tke/v20180525"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions.
//
// The resource deliberately does NOT support `terraform import`: DescribeImageCaches
// does not return `subnet_id` / `vpc_id`, which are Required + RequiresReplace, so an
// imported state would always plan a forced replacement (recreating a billed image
// cache). A resource without ResourceWithImportState is rejected by Terraform with a
// clear "does not support import" error instead of silently destroying the cache.
var (
	_ resource.ResourceWithConfigure = &KubernetesImageCacheResource{}
)

// NewKubernetesImageCacheResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewKubernetesImageCacheResource() resource.Resource {
	return &KubernetesImageCacheResource{}
}

// KubernetesImageCacheResource implements resource.Resource for
// tencentcloud_kubernetes_image_cache.
type KubernetesImageCacheResource struct {
	fw.ResourceWithConfigure
}

// KubernetesImageCacheResourceModel maps the schema attributes; each attribute
// appears exactly once.
type KubernetesImageCacheResourceModel struct {
	Id types.String `tfsdk:"id"`

	Timeouts timeouts.Value `tfsdk:"timeouts"`

	Images                   types.Set    `tfsdk:"images"`
	SubnetId                 types.String `tfsdk:"subnet_id"`
	VpcId                    types.String `tfsdk:"vpc_id"`
	ImageCacheName           types.String `tfsdk:"image_cache_name"`
	SecurityGroupIds         types.Set    `tfsdk:"security_group_ids"`
	ImageRegistryCredentials types.List   `tfsdk:"image_registry_credentials"`
	ExistedEipId             types.String `tfsdk:"existed_eip_id"`
	AutoCreateEip            types.Bool   `tfsdk:"auto_create_eip"`
	AutoCreateEipAttribute   types.Object `tfsdk:"auto_create_eip_attribute"`
	ImageCacheSize           types.Int64  `tfsdk:"image_cache_size"`
	RetentionDays            types.Int64  `tfsdk:"retention_days"`
	RegistrySkipVerifyList   types.Set    `tfsdk:"registry_skip_verify_list"`
	RegistryHttpEndPointList types.Set    `tfsdk:"registry_http_end_point_list"`
	ResolveConfig            types.String `tfsdk:"resolve_config"`
	Tags                     types.List   `tfsdk:"tags"`

	// Computed-only outputs reported by DescribeImageCaches.
	Status          types.String `tfsdk:"status"`
	SnapshotId      types.String `tfsdk:"snapshot_id"`
	CreationTime    types.String `tfsdk:"creation_time"`
	ExpireDateTime  types.String `tfsdk:"expire_date_time"`
	LastMatchedTime types.String `tfsdk:"last_matched_time"`
	ImageCacheType  types.String `tfsdk:"image_cache_type"`
	Snapshotter     types.String `tfsdk:"snapshotter"`
	Events          types.List   `tfsdk:"events"`
}

// KubernetesImageCacheEventModel maps one element of events.
type KubernetesImageCacheEventModel struct {
	ImageCacheId   types.String `tfsdk:"image_cache_id"`
	Type           types.String `tfsdk:"type"`
	Reason         types.String `tfsdk:"reason"`
	Message        types.String `tfsdk:"message"`
	FirstTimestamp types.String `tfsdk:"first_timestamp"`
	LastTimestamp  types.String `tfsdk:"last_timestamp"`
}

// KubernetesImageCacheImageRegistryCredentialModel maps one element of
// image_registry_credentials.
type KubernetesImageCacheImageRegistryCredentialModel struct {
	Server   types.String `tfsdk:"server"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
	Name     types.String `tfsdk:"name"`
}

// KubernetesImageCacheTagModel maps one element of tags.
type KubernetesImageCacheTagModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

// KubernetesImageCacheAutoCreateEipAttributeModel maps auto_create_eip_attribute.
type KubernetesImageCacheAutoCreateEipAttributeModel struct {
	DeletePolicy            types.String `tfsdk:"delete_policy"`
	InternetServiceProvider types.String `tfsdk:"internet_service_provider"`
	InternetMaxBandwidthOut types.Int64  `tfsdk:"internet_max_bandwidth_out"`
}

func (r *KubernetesImageCacheResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_kubernetes_image_cache"
}

func (r *KubernetesImageCacheResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a Kubernetes image cache.",
		Blocks: map[string]schema.Block{
			"timeouts": kubernetesImageCacheTimeoutsBlock(ctx),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the image cache.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"images": schema.SetAttribute{
				ElementType: types.StringType,
				Required:    true,
				Description: "Set of container images used to build the image cache. UpdateImageCache accepts it as well, so a change is applied in place.",
			},
			"subnet_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the subnet the instance belongs to. UpdateImageCache does not accept it, so a change forces replacement.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"vpc_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the VPC the instance belongs to. UpdateImageCache does not accept it, so a change forces replacement.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"image_cache_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Name of the image cache. UpdateImageCache accepts it as well, so a change is applied in place.",
			},
			"security_group_ids": schema.SetAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Set of security group IDs. UpdateImageCache accepts it as well, so a change (including clearing the set with an explicit empty array) is applied in place.",
			},
			"image_registry_credentials": schema.ListNestedAttribute{
				// Plain Optional (NOT Computed): removing the configuration must
				// produce a KNOWN null plan so the removal is visible. With
				// Computed the framework plans an omitted attribute as UNKNOWN
				// whenever any other change is pending, so the removal would be
				// hidden and never converge.
				//
				// UpdateImageCache cannot clear the list in place: an explicit
				// empty slice is dropped by the SDK encoder (`omitnil,omitempty` +
				// OmitEmpty) and an explicit empty JSON array is rejected by the
				// cloud (or ignored while Pending). Clearing therefore replaces
				// the cache, which is created without credentials.
				Optional:    true,
				Description: "Array of image registry credentials. UpdateImageCache accepts it as well, so a change is applied in place. Every update re-sends the configured credentials (the cloud clears any list an update request omits). Clearing the list is not supported by UpdateImageCache, so removing the configuration forces replacement of the resource (which recreates the billed image cache build instance and snapshot).",
				PlanModifiers: []planmodifier.List{
					kubernetesImageCacheListClearReplaces{},
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"server": schema.StringAttribute{
							Optional:    true,
							Description: "Address of the image registry.",
						},
						"username": schema.StringAttribute{
							Optional:    true,
							Description: "User name.",
						},
						"password": schema.StringAttribute{
							Optional:    true,
							Sensitive:   true,
							Description: "Password.",
						},
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "Name of the image registry credential.",
						},
					},
				},
			},
			"existed_eip_id": schema.StringAttribute{
				Optional:    true,
				Description: "An existing EIP to be bound to the container instance. UpdateImageCache does not accept it, so a change forces replacement.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"auto_create_eip": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to automatically create an EIP for the container instance. Default value: `false`. If it is set to `true`, it is mutually exclusive with ExistedEipId. UpdateImageCache does not accept it, so a change forces replacement.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"auto_create_eip_attribute": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Optional parameters for automatically creating an EIP. If this parameter is passed, an EIP is created automatically. This parameter is mutually exclusive with ExistedEipId. UpdateImageCache does not accept it, so a change forces replacement.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"delete_policy": schema.StringAttribute{
						Required:    true,
						Description: "Whether the EIP is released after the container instance is deleted. `Never` means it is not released; any other value, including an empty string, means it is released.",
					},
					"internet_service_provider": schema.StringAttribute{
						Optional:    true,
						Description: "EIP line type. Default value: `BGP`. Optional values for users who have been whitelisted for static single-line IPs: `CMCC` (China Mobile), `CTCC` (China Telecom), `CUCC` (China Unicom). Note: static single-line IPs are supported in only some regions.",
					},
					"internet_max_bandwidth_out": schema.Int64Attribute{
						Optional:    true,
						Description: "Upper limit of the EIP outbound bandwidth in Mbps. Note: this field may return null, indicating that no valid value can be obtained.",
					},
				},
			},
			"image_cache_size": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				// A negative value cannot be represented as the uint64 the SDK
				// request takes: without a validator it is silently turned into
				// "do not send this field", the cloud builds the cache with the
				// default size, and the negative state value diff-forever.
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
				Description: "Size of the image cache in GiB. Default value: 20 GiB. For the value range, see the size limit of the high-performance cloud disk type in [Cloud Disk Types](https://cloud.tencent.com/document/product/362/2353). UpdateImageCache accepts it as well, so a change is applied in place.",
			},
			"retention_days": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				// A negative value cannot be represented as the uint64 the SDK
				// request takes: without a validator it is silently turned into
				// "do not send this field", the cloud keeps the default
				// retention, and the negative state value diff-forever.
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
				Description: "Retention period of the image cache in days. It is automatically cleaned up after it expires. Default value: 0, which means it never expires. UpdateImageCache accepts it as well, so a change is applied in place.",
			},
			"registry_skip_verify_list": schema.SetAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Do not verify the certificate when pulling images from the specified image registries, e.g. `[\"harbor.example.com\"]`. UpdateImageCache does not accept it, so a change forces replacement.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
			"registry_http_end_point_list": schema.SetAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Use the HTTP protocol when pulling images from the specified image registries, e.g. `[\"harbor.example.com\"]`. UpdateImageCache does not accept it, so a change forces replacement.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
			"resolve_config": schema.StringAttribute{
				Optional:    true,
				Description: "DNS on the host of the container instance during the custom image cache building process, e.g. \"nameserver 4.4.4.4\\nnameserver 8.8.8.8\". UpdateImageCache does not accept it, so a change forces replacement.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"tags": schema.ListNestedAttribute{
				// Plain Optional (NOT Computed) on purpose. With Computed, a config
				// that omits tags is planned UNKNOWN whenever any other change is
				// pending; the update guard would skip the unknown value, the apply
				// read-back would adopt the stale cloud tags, and the plan would
				// show the same diff forever.
				//
				// UpdateImageCache cannot clear tags in place: the typed SDK
				// request drops an empty slice (`omitnil,omitempty` + OmitEmpty),
				// and an explicit empty JSON array is rejected by the cloud
				// (InternalError when Ready) or silently ignored (while Pending).
				// Clearing therefore replaces the cache, which is created without
				// tags. Note that changing `images` rebuilds the cache instance and
				// the cloud clears every list omitted from that request, so Update
				// re-sends the planned tags together with the new images.
				Optional:    true,
				Description: "Tencent Cloud tags. UpdateImageCache accepts them as well, so a change is applied in place. Every update re-sends the configured tags (the cloud clears any list an update request omits). Clearing the list is not supported by UpdateImageCache, so removing the configuration forces replacement of the resource (which recreates the billed image cache build instance and snapshot).",
				PlanModifiers: []planmodifier.List{
					kubernetesImageCacheListClearReplaces{},
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"key": schema.StringAttribute{
							Optional:    true,
							Description: "Tag key.",
						},
						"value": schema.StringAttribute{
							Optional:    true,
							Description: "Tag value.",
						},
					},
				},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Status of the image cache. Possible values: `Pending` (creating), `Ready` (created successfully), `Failed` (creation failed), `Updating` (updating), `UpdateFailed` (update failed). Only a `Ready` image cache can be used.",
			},
			"snapshot_id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the snapshot the image cache is built from.",
			},
			"creation_time": schema.StringAttribute{
				Computed:    true,
				Description: "Creation time of the image cache.",
			},
			"expire_date_time": schema.StringAttribute{
				Computed:    true,
				Description: "Expiration time of the image cache.",
			},
			"last_matched_time": schema.StringAttribute{
				Computed:    true,
				Description: "Time the image cache was last matched.",
			},
			"image_cache_type": schema.StringAttribute{
				Computed:    true,
				Description: "Type of the image cache.",
			},
			"snapshotter": schema.StringAttribute{
				Computed:    true,
				Description: "Snapshotter type the image cache uses.",
			},
			"events": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Events recorded for the image cache, e.g. the failure reason when the status is `Failed`.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"image_cache_id": schema.StringAttribute{
							Computed:    true,
							Description: "ID of the image cache the event belongs to.",
						},
						"type": schema.StringAttribute{
							Computed:    true,
							Description: "Event type, `Normal` or `Warning`.",
						},
						"reason": schema.StringAttribute{
							Computed:    true,
							Description: "Short reason of the event.",
						},
						"message": schema.StringAttribute{
							Computed:    true,
							Description: "Detailed message of the event.",
						},
						"first_timestamp": schema.StringAttribute{
							Computed:    true,
							Description: "Time the event first occurred.",
						},
						"last_timestamp": schema.StringAttribute{
							Computed:    true,
							Description: "Time the event last occurred.",
						},
					},
				},
			},
		},
	}
}

// defaultKubernetesImageCacheAsyncTimeout is the built-in maximum duration to wait for
// the image cache to become Ready (a create moves Pending -> Ready, an update
// moves Updating -> Ready; real deployments take minutes) when the practitioner
// does not override it through the `timeouts` block.
const defaultKubernetesImageCacheAsyncTimeout = 30 * time.Minute

// kubernetesImageCacheTimeoutsBlock builds the `timeouts` block from the official
// terraform-plugin-framework-timeouts module. That module leaves the block
// itself undescribed (only the attributes carry descriptions), so the block
// description is restored here to keep the schema self-explanatory.
func kubernetesImageCacheTimeoutsBlock(ctx context.Context) schema.Block {
	block := timeouts.Block(ctx, timeouts.Opts{
		Create:            true,
		Update:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the image cache to become Ready after creation. Default is `30m`.",
		UpdateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the image cache to become Ready after an in-place update. Default is `30m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create/update operations."

		return nested
	}

	return block
}

// Create handles `terraform apply` for new resources.
func (r *KubernetesImageCacheResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan KubernetesImageCacheResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createImageCacheRequest := tkev20180525.NewCreateImageCacheRequest()
	createImageCacheRequest.Images = fwHelper.PointersFromSet[string](ctx, plan.Images, &resp.Diagnostics)
	createImageCacheRequest.SubnetId = fwHelper.StringPointerFromValue(plan.SubnetId)
	createImageCacheRequest.VpcId = fwHelper.StringPointerFromValue(plan.VpcId)
	createImageCacheRequest.ImageCacheName = fwHelper.StringPointerFromValue(plan.ImageCacheName)
	createImageCacheRequest.SecurityGroupIds = fwHelper.PointersFromSet[string](ctx, plan.SecurityGroupIds, &resp.Diagnostics)
	createImageCacheRequest.ImageRegistryCredentials = kubernetesImageCacheExpandCredentials(ctx, plan.ImageRegistryCredentials, &resp.Diagnostics)
	createImageCacheRequest.ExistedEipId = fwHelper.StringPointerFromValue(plan.ExistedEipId)
	createImageCacheRequest.AutoCreateEip = fwHelper.BoolPointerFromValue(plan.AutoCreateEip)
	createImageCacheRequest.AutoCreateEipAttribute = kubernetesImageCacheExpandAutoCreateEipAttribute(ctx, plan.AutoCreateEipAttribute, &resp.Diagnostics)
	createImageCacheRequest.ImageCacheSize = fwHelper.Uint64PointerFromValue(plan.ImageCacheSize)
	createImageCacheRequest.RetentionDays = fwHelper.Uint64PointerFromValue(plan.RetentionDays)
	createImageCacheRequest.RegistrySkipVerifyList = fwHelper.PointersFromSet[string](ctx, plan.RegistrySkipVerifyList, &resp.Diagnostics)
	createImageCacheRequest.RegistryHttpEndPointList = fwHelper.PointersFromSet[string](ctx, plan.RegistryHttpEndPointList, &resp.Diagnostics)
	createImageCacheRequest.ResolveConfig = fwHelper.StringPointerFromValue(plan.ResolveConfig)
	createImageCacheRequest.Tags = kubernetesImageCacheExpandTags(ctx, plan.Tags, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewTkeService(r.Client())

	// The timeout is resolved BEFORE the write API so a malformed duration
	// fails the apply without any cloud-side effect.
	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultKubernetesImageCacheAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	imageCacheId, err := service.CreateImageCache(ctx, createImageCacheRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating Kubernetes image cache",
			fmt.Sprintf("CreateImageCache failed: %v", err),
		)

		return
	}

	// Never write an empty id into state.
	if imageCacheId == "" {
		resp.Diagnostics.AddError(
			"Error creating Kubernetes image cache",
			"CreateImageCache returned an empty image cache id.",
		)

		return
	}

	plan.Id = types.StringValue(imageCacheId)

	// `plan` is normalized (unknown -> null) and persisted below only to leave
	// a destroyable resource in state on a partial failure; the final state is
	// written from `planned` after applyKubernetesImageCacheReadBack fills the
	// unknowns from the read-back.
	planned := plan
	normalizeKubernetesImageCacheComputedUnknowns(&plan)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// CreateImageCache is asynchronous: the cache moves Pending -> Ready and the
	// cloud rejects operations on a cache that is not Ready yet. Wait for Ready
	// BEFORE the read-back so a partial failure still leaves a destroyable
	// resource in state.
	if err := service.WaitKubernetesImageCacheReady(ctx, imageCacheId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for Kubernetes image cache to be ready",
			fmt.Sprintf("image cache %s did not become Ready: %v", imageCacheId, err),
		)

		return
	}

	describeImageCachesRequest := tkev20180525.NewDescribeImageCachesRequest()
	describeImageCachesRequest.ImageCacheIds = []*string{fwHelper.String(imageCacheId)}

	imageCaches, err := service.DescribeImageCaches(ctx, describeImageCachesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Kubernetes image cache after create", err.Error())
		return
	}

	item := findKubernetesImageCache(imageCaches, imageCacheId)
	if item == nil {
		resp.Diagnostics.AddError(
			"Kubernetes image cache not readable after create",
			fmt.Sprintf("image cache %s was created but cannot be read back", imageCacheId),
		)

		return
	}

	applyKubernetesImageCacheReadBack(ctx, &planned, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *KubernetesImageCacheResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state KubernetesImageCacheResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	imageCacheId := state.Id.ValueString()

	describeImageCachesRequest := tkev20180525.NewDescribeImageCachesRequest()
	describeImageCachesRequest.ImageCacheIds = []*string{fwHelper.String(imageCacheId)}

	service := NewTkeService(r.Client())

	imageCaches, err := service.DescribeImageCaches(ctx, describeImageCachesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Kubernetes image cache", err.Error())
		return
	}

	item := findKubernetesImageCache(imageCaches, imageCacheId)

	// Confirmed "not found" on the cloud side => drop it from state so
	// Terraform plans a recreation.
	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("Kubernetes image cache %s not found, removing from state.", imageCacheId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshKubernetesImageCacheModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications through UpdateImageCache.
func (r *KubernetesImageCacheResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan KubernetesImageCacheResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state KubernetesImageCacheResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	imageCacheId := state.Id.ValueString()

	service := NewTkeService(r.Client())

	// The timeout is resolved BEFORE the write API so a malformed duration fails
	// the apply without any cloud-side effect.
	timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultKubernetesImageCacheAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The two Ready waits of this step (before and after the write) share this
	// budget: the second wait uses what the first one left over.
	start := time.Now()

	// Call the write API only when an attribute it covers changed. Every other
	// configurable attribute carries a replace plan modifier, so it never
	// reaches Update. A planned UNKNOWN value is not a change: the framework
	// marks a config-omitted Optional+Computed attribute unknown whenever the
	// plan changes.
	//
	// Every write carries the FULL desired state of the three lists the cloud
	// wipes when they are omitted (verified on the real API: an update without
	// `Tags` — for a size-only change just as for an Images rebuild — clears
	// the cloud-side tags, and the same applies to the other lists). Sending
	// only the changed scalar would destroy cloud data the configuration still
	// declares. `tags` and `image_registry_credentials` are plain Optional
	// (not Computed), which is what makes a removal plan a KNOWN null instead
	// of "(known after apply)"; a clearing plan carries
	// `kubernetesImageCacheListClearReplaces` and never reaches Update (the cloud
	// cannot clear those two lists in place).
	//
	// `images` is only sent when it actually changed: a rebuild is expensive
	// and the list is Required, so its planned value is always the desired
	// state anyway.
	imagesChanged := !plan.Images.Equal(state.Images)

	updated := false

	// Lists whose planned value is empty (null or an explicit empty list) but
	// which the cloud verifiably accepts as a real clear are sent as EXPLICIT
	// EMPTY JSON arrays through the common-request path: every field of the
	// typed SDK request is tagged `omitnil,omitempty` and the provider runs
	// the SDK encoder in OmitEmpty mode, so a known-empty slice would be
	// dropped from the body and the cloud would keep its old members.
	emptyLists := make([]string, 0, 1)

	updateImageCacheRequest := tkev20180525.NewUpdateImageCacheRequest()
	updateImageCacheRequest.ImageCacheId = fwHelper.String(imageCacheId)

	if imagesChanged {
		updateImageCacheRequest.Images = fwHelper.PointersFromSet[string](ctx, plan.Images, &resp.Diagnostics)
		updated = true
	}

	securityGroupPlan := plan.SecurityGroupIds
	if securityGroupPlan.IsUnknown() {
		// A planned UNKNOWN (no config, another change pending) must not wipe
		// the cloud-side list: send nothing for it and let the read-back
		// resolve the planned value afterwards.
		securityGroupPlan = state.SecurityGroupIds
	}

	if !securityGroupPlan.Equal(state.SecurityGroupIds) {
		// The cloud verifiably accepts `{"SecurityGroupIds": []}` as a real
		// clear (unlike Tags / ImageRegistryCredentials). The typed SDK
		// request still cannot express it (the empty slice is dropped by the
		// OmitEmpty encoder), so a clearing plan is routed through the
		// common-request path below, which encodes an explicit empty array.
		if kubernetesImageCacheSetIsEmpty(securityGroupPlan) {
			emptyLists = append(emptyLists, kubernetesImageCacheParamSecurityGroupIds)
		} else {
			updateImageCacheRequest.SecurityGroupIds = fwHelper.PointersFromSet[string](ctx, securityGroupPlan, &resp.Diagnostics)
		}

		updated = true
	} else if !kubernetesImageCacheSetIsEmpty(securityGroupPlan) {
		// Unchanged non-empty set: still sent, because the cloud clears every
		// list omitted from an update request.
		updateImageCacheRequest.SecurityGroupIds = fwHelper.PointersFromSet[string](ctx, securityGroupPlan, &resp.Diagnostics)
	}

	if !plan.ImageCacheName.IsUnknown() && (imagesChanged || !plan.ImageCacheName.Equal(state.ImageCacheName)) {
		updateImageCacheRequest.ImageCacheName = fwHelper.StringPointerFromValue(plan.ImageCacheName)
		updated = true
	}

	if !plan.ImageCacheSize.IsUnknown() && (imagesChanged || !plan.ImageCacheSize.Equal(state.ImageCacheSize)) {
		updateImageCacheRequest.ImageCacheSize = fwHelper.Uint64PointerFromValue(plan.ImageCacheSize)
		updated = true
	}

	if !plan.RetentionDays.IsUnknown() && (imagesChanged || !plan.RetentionDays.Equal(state.RetentionDays)) {
		updateImageCacheRequest.RetentionDays = fwHelper.Uint64PointerFromValue(plan.RetentionDays)
		updated = true
	}

	// image_registry_credentials: always part of a write. A clearing plan is
	// rejected above (the schema replaces the resource instead); a known empty
	// plan with an empty state means both sides are already empty, so nothing
	// is sent for the list. An UNKNOWN plan (creation adopt / no config) must
	// not wipe the cloud-side list, so nothing is sent and the read-back
	// resolves it.
	if !plan.ImageRegistryCredentials.IsUnknown() && !kubernetesImageCacheListIsEmpty(plan.ImageRegistryCredentials) {
		updateImageCacheRequest.ImageRegistryCredentials = kubernetesImageCacheExpandCredentials(ctx, plan.ImageRegistryCredentials, &resp.Diagnostics)
	}

	if !plan.ImageRegistryCredentials.IsUnknown() && !plan.ImageRegistryCredentials.Equal(state.ImageRegistryCredentials) {
		if kubernetesImageCacheListIsEmpty(plan.ImageRegistryCredentials) && !kubernetesImageCacheListIsEmpty(state.ImageRegistryCredentials) {
			resp.Diagnostics.AddAttributeError(
				path.Root("image_registry_credentials"),
				"Cannot clear Kubernetes image cache credentials in place",
				"UpdateImageCache cannot clear image_registry_credentials: an empty list is rejected or ignored by the cloud. "+
					"Removing the configuration requires replacing the resource.",
			)

			return
		}

		updated = true
	}

	// tags: same full-state semantics as image_registry_credentials.
	if !plan.Tags.IsUnknown() && !kubernetesImageCacheListIsEmpty(plan.Tags) {
		updateImageCacheRequest.Tags = kubernetesImageCacheExpandTags(ctx, plan.Tags, &resp.Diagnostics)
	}

	if !plan.Tags.IsUnknown() && !plan.Tags.Equal(state.Tags) {
		if kubernetesImageCacheListIsEmpty(plan.Tags) && !kubernetesImageCacheListIsEmpty(state.Tags) {
			resp.Diagnostics.AddAttributeError(
				path.Root("tags"),
				"Cannot clear Kubernetes image cache tags in place",
				"UpdateImageCache cannot clear tags: an empty list is rejected or ignored by the cloud. "+
					"Removing the configuration requires replacing the resource.",
			)

			return
		}

		updated = true
	}

	if resp.Diagnostics.HasError() {
		return
	}

	if updated {
		// UpdateImageCache is asynchronous (Updating -> Ready) and the cloud
		// intermittently answers `InternalError: Please try again later` while the
		// cache is still Pending, so wait for Ready BEFORE the write and after
		// it. The two waits share the configured timeout: what the first wait
		// consumes is subtracted from the second, so the total wait never
		// exceeds the `timeouts.update` value.
		if err := service.WaitKubernetesImageCacheReady(ctx, imageCacheId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for Kubernetes image cache to be ready before update",
				fmt.Sprintf("image cache %s is not Ready: %v", imageCacheId, err),
			)

			return
		}

		remaining := timeout - time.Since(start)

		var err error
		if len(emptyLists) > 0 {
			err = service.UpdateImageCacheWithEmptyLists(ctx, updateImageCacheRequest, emptyLists...)
		} else {
			err = service.UpdateImageCache(ctx, updateImageCacheRequest)
		}

		if err != nil {
			resp.Diagnostics.AddError(
				"Error updating Kubernetes image cache",
				fmt.Sprintf("UpdateImageCache failed: %v", err),
			)

			return
		}

		if err := service.WaitKubernetesImageCacheReady(ctx, imageCacheId, remaining); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for Kubernetes image cache to be ready after update",
				fmt.Sprintf("image cache %s did not become Ready: %v", imageCacheId, err),
			)

			return
		}
	}

	describeImageCachesRequest := tkev20180525.NewDescribeImageCachesRequest()
	describeImageCachesRequest.ImageCacheIds = []*string{fwHelper.String(imageCacheId)}

	imageCaches, err := service.DescribeImageCaches(ctx, describeImageCachesRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Kubernetes image cache after update", err.Error())
		return
	}

	item := findKubernetesImageCache(imageCaches, imageCacheId)
	if item == nil {
		resp.Diagnostics.AddError(
			"Kubernetes image cache not readable after update",
			fmt.Sprintf("image cache %s was updated but cannot be read back", imageCacheId),
		)

		return
	}

	plan.Id = state.Id
	applyKubernetesImageCacheReadBack(ctx, &plan, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion. DeleteImageCaches is synchronous: it
// returns no task id, so there is nothing to wait for.
func (r *KubernetesImageCacheResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state KubernetesImageCacheResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	imageCacheId := state.Id.ValueString()

	deleteImageCachesRequest := tkev20180525.NewDeleteImageCachesRequest()
	deleteImageCachesRequest.ImageCacheIds = []*string{fwHelper.String(imageCacheId)}

	service := NewTkeService(r.Client())

	if err := service.DeleteImageCaches(ctx, deleteImageCachesRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting Kubernetes image cache",
			fmt.Sprintf("DeleteImageCaches failed: %v", err),
		)

		return
	}
}

// kubernetesImageCacheListIsEmpty reports whether a list value is a known empty list
// (null or an explicit empty list). An unknown value is not "empty": it must
// be resolved from the read-back.
func kubernetesImageCacheListIsEmpty(v types.List) bool {
	if v.IsUnknown() {
		return false
	}

	return v.IsNull() || len(v.Elements()) == 0
}

// kubernetesImageCacheSetIsEmpty is kubernetesImageCacheListIsEmpty for a types.Set.
func kubernetesImageCacheSetIsEmpty(v types.Set) bool {
	if v.IsUnknown() {
		return false
	}

	return v.IsNull() || len(v.Elements()) == 0
}

// kubernetesImageCacheListClearReplaces forces a replacement when a user-configurable
// list is cleared (removed from the configuration or set to an empty list).
// UpdateImageCache cannot clear Tags / ImageRegistryCredentials in place: the
// typed SDK request drops an empty slice (`omitnil,omitempty` + OmitEmpty), and
// an explicit empty JSON array is rejected by the cloud (InternalError while
// Ready) or silently ignored (while Pending). Removing the list therefore
// replaces the cache, which is created without the members.
//
// Cost warning for practitioners: a replacement creates a new image cache, so
// a "clear one list" change rebuilds the billed build instance (2C4G pod) and a
// new snapshot. Remove the whole `resource` block instead when the cache is no
// longer needed.
type kubernetesImageCacheListClearReplaces struct{}

func (kubernetesImageCacheListClearReplaces) Description(_ context.Context) string {
	return "Clearing this list is not supported by UpdateImageCache and forces replacement of the resource."
}

func (m kubernetesImageCacheListClearReplaces) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (kubernetesImageCacheListClearReplaces) PlanModifyList(_ context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	// Only a transition away from a non-empty prior state is a clearing plan:
	// creation (null state) and a stable null config never replace.
	if req.PlanValue.IsUnknown() || kubernetesImageCacheListIsEmpty(req.StateValue) {
		return
	}

	if kubernetesImageCacheListIsEmpty(req.PlanValue) {
		resp.RequiresReplace = true
	}
}

// refreshKubernetesImageCacheModel copies cloud-owned fields into the model for READ
// (refresh / import): the cloud truth is recorded and drift becomes visible.
// It is never called from the apply path.
//
// subnet_id, vpc_id, security_group_ids, existed_eip_id, auto_create_eip,
// auto_create_eip_attribute, registry_skip_verify_list,
// registry_http_end_point_list and resolve_config are create-only on the cloud
// side (DescribeImageCaches does not return them), so Read keeps the
// configured value.
func refreshKubernetesImageCacheModel(ctx context.Context, m *KubernetesImageCacheResourceModel, item *tkev20180525.ImageCache) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.ImageCacheName = fwHelper.StringValueOrPrev(item.ImageCacheName, m.ImageCacheName)
	m.Images = fwHelper.SetFromPointersOrPrev(ctx, types.StringType, item.Images, m.Images, &diags)
	m.ImageRegistryCredentials = kubernetesImageCacheFlattenCredentialsOrPrev(ctx, item.ImageRegistryCredentials, m.ImageRegistryCredentials, &diags)
	m.ImageCacheSize = fwHelper.Int64ValueFromUintOrPrev(item.ImageCacheSize, m.ImageCacheSize)
	m.RetentionDays = fwHelper.Int64ValueFromUintOrPrev(item.RetentionDays, m.RetentionDays)
	m.Tags = kubernetesImageCacheFlattenTagsOrPrev(ctx, item.Tags, m.Tags, &diags)

	// Cloud-owned read-only outputs: the cloud truth is recorded so
	// `terraform console` / outputs can read them and drift becomes visible.
	m.Status = fwHelper.StringPointerValueOrNull(item.Status)
	m.SnapshotId = fwHelper.StringPointerValueOrNull(item.SnapshotId)
	m.CreationTime = fwHelper.StringPointerValueOrNull(item.CreationTime)
	m.ExpireDateTime = fwHelper.StringPointerValueOrNull(item.ExpireDateTime)
	m.LastMatchedTime = fwHelper.StringPointerValueOrNull(item.LastMatchedTime)
	m.ImageCacheType = fwHelper.StringPointerValueOrNull(item.ImageCacheType)
	m.Snapshotter = fwHelper.StringPointerValueOrNull(item.Snapshotter)
	m.Events = kubernetesImageCacheFlattenEvents(ctx, item.Events, &diags)

	return diags
}

// applyKubernetesImageCacheReadBack merges the post-write read-back into the PLANNED
// model for Create and Update: a known planned value stays verbatim (never
// adopting a diverging cloud value, which would fail the apply with
// "inconsistent result after apply"), an unknown planned value adopts the
// cloud value and is never persisted as unknown.
func applyKubernetesImageCacheReadBack(ctx context.Context, m *KubernetesImageCacheResourceModel, item *tkev20180525.ImageCache, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.ImageCacheName.IsUnknown() {
		m.ImageCacheName = fwHelper.StringPointerValueOrNull(item.ImageCacheName)
	}

	if m.ImageCacheSize.IsUnknown() {
		m.ImageCacheSize = fwHelper.Int64ValueFromUint(item.ImageCacheSize)
	}

	if m.RetentionDays.IsUnknown() {
		m.RetentionDays = fwHelper.Int64ValueFromUint(item.RetentionDays)
	}

	if m.ImageRegistryCredentials.IsUnknown() {
		m.ImageRegistryCredentials = kubernetesImageCacheFlattenCredentials(ctx, item.ImageRegistryCredentials, m.ImageRegistryCredentials, diags)
	}

	if m.Tags.IsUnknown() {
		m.Tags = kubernetesImageCacheFlattenTags(ctx, item.Tags, diags)
	}

	// The Computed-only outputs are always unknown in the plan, so they are
	// always resolved from the read-back.
	m.Status = fwHelper.StringPointerValueOrNull(item.Status)
	m.SnapshotId = fwHelper.StringPointerValueOrNull(item.SnapshotId)
	m.CreationTime = fwHelper.StringPointerValueOrNull(item.CreationTime)
	m.ExpireDateTime = fwHelper.StringPointerValueOrNull(item.ExpireDateTime)
	m.LastMatchedTime = fwHelper.StringPointerValueOrNull(item.LastMatchedTime)
	m.ImageCacheType = fwHelper.StringPointerValueOrNull(item.ImageCacheType)
	m.Snapshotter = fwHelper.StringPointerValueOrNull(item.Snapshotter)
	m.Events = kubernetesImageCacheFlattenEvents(ctx, item.Events, diags)
}

// kubernetesImageCacheFlattenEvents maps the cloud events into the model type.
func kubernetesImageCacheFlattenEvents(ctx context.Context, events []*tkev20180525.ImageCacheEvent, diags *diag.Diagnostics) types.List {
	if events == nil {
		return types.ListNull(kubernetesImageCacheEventAttrType())
	}

	values := make([]KubernetesImageCacheEventModel, 0, len(events))
	for _, event := range events {
		if event == nil {
			continue
		}

		values = append(values, KubernetesImageCacheEventModel{
			ImageCacheId:   fwHelper.StringPointerValueOrNull(event.ImageCacheId),
			Type:           fwHelper.StringPointerValueOrNull(event.Type),
			Reason:         fwHelper.StringPointerValueOrNull(event.Reason),
			Message:        fwHelper.StringPointerValueOrNull(event.Message),
			FirstTimestamp: fwHelper.StringPointerValueOrNull(event.FirstTimestamp),
			LastTimestamp:  fwHelper.StringPointerValueOrNull(event.LastTimestamp),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, kubernetesImageCacheEventAttrType(), values)
	diags.Append(listDiags...)

	return list
}

// kubernetesImageCacheEventAttrType is the framework type of one events element.
func kubernetesImageCacheEventAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"image_cache_id":  types.StringType,
		"type":            types.StringType,
		"reason":          types.StringType,
		"message":         types.StringType,
		"first_timestamp": types.StringType,
		"last_timestamp":  types.StringType,
	}}
}

// normalizeKubernetesImageCacheComputedUnknowns rewrites unknown attributes to null so
// the model can be persisted into state before the read-back fills them with
// the cloud-side values.
func normalizeKubernetesImageCacheComputedUnknowns(m *KubernetesImageCacheResourceModel) {
	if m.ImageCacheName.IsUnknown() {
		m.ImageCacheName = types.StringNull()
	}

	if m.ImageCacheSize.IsUnknown() {
		m.ImageCacheSize = types.Int64Null()
	}

	if m.RetentionDays.IsUnknown() {
		m.RetentionDays = types.Int64Null()
	}

	if m.ImageRegistryCredentials.IsUnknown() {
		m.ImageRegistryCredentials = types.ListNull(kubernetesImageCacheCredentialAttrType())
	}

	if m.Tags.IsUnknown() {
		m.Tags = types.ListNull(kubernetesImageCacheTagAttrType())
	}

	// Computed-only outputs: always null in the intermediate state, then the
	// read-back fills them.
	if m.Status.IsUnknown() {
		m.Status = types.StringNull()
	}

	if m.SnapshotId.IsUnknown() {
		m.SnapshotId = types.StringNull()
	}

	if m.CreationTime.IsUnknown() {
		m.CreationTime = types.StringNull()
	}

	if m.ExpireDateTime.IsUnknown() {
		m.ExpireDateTime = types.StringNull()
	}

	if m.LastMatchedTime.IsUnknown() {
		m.LastMatchedTime = types.StringNull()
	}

	if m.ImageCacheType.IsUnknown() {
		m.ImageCacheType = types.StringNull()
	}

	if m.Snapshotter.IsUnknown() {
		m.Snapshotter = types.StringNull()
	}

	if m.Events.IsUnknown() {
		m.Events = types.ListNull(kubernetesImageCacheEventAttrType())
	}
}

// kubernetesImageCacheCredentialAttrType is the framework type of one
// image_registry_credentials element.
func kubernetesImageCacheCredentialAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"server":   types.StringType,
		"username": types.StringType,
		"password": types.StringType,
		"name":     types.StringType,
	}}
}

// kubernetesImageCacheTagAttrType is the framework type of one tags element.
func kubernetesImageCacheTagAttrType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
	}}
}

// kubernetesImageCacheExpandCredentials converts image_registry_credentials into the
// SDK structure.
func kubernetesImageCacheExpandCredentials(ctx context.Context, value types.List, diags *diag.Diagnostics) []*tkev20180525.ImageRegistryCredential {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []KubernetesImageCacheImageRegistryCredentialModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	credentials := make([]*tkev20180525.ImageRegistryCredential, 0, len(items))
	for _, item := range items {
		credentials = append(credentials, &tkev20180525.ImageRegistryCredential{
			Server:   fwHelper.StringPointerFromValue(item.Server),
			Username: fwHelper.StringPointerFromValue(item.Username),
			Password: fwHelper.StringPointerFromValue(item.Password),
			Name:     fwHelper.StringPointerFromValue(item.Name),
		})
	}

	return credentials
}

// kubernetesImageCacheExpandTags converts tags into the SDK structure.
func kubernetesImageCacheExpandTags(ctx context.Context, value types.List, diags *diag.Diagnostics) []*tkev20180525.Tag {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []KubernetesImageCacheTagModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	tags := make([]*tkev20180525.Tag, 0, len(items))
	for _, item := range items {
		tags = append(tags, &tkev20180525.Tag{
			Key:   fwHelper.StringPointerFromValue(item.Key),
			Value: fwHelper.StringPointerFromValue(item.Value),
		})
	}

	return tags
}

// kubernetesImageCacheExpandAutoCreateEipAttribute converts auto_create_eip_attribute
// into the SDK structure.
func kubernetesImageCacheExpandAutoCreateEipAttribute(ctx context.Context, value types.Object, diags *diag.Diagnostics) *tkev20180525.EipAttribute {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var item KubernetesImageCacheAutoCreateEipAttributeModel
	diags.Append(value.As(ctx, &item, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &tkev20180525.EipAttribute{
		DeletePolicy:            fwHelper.StringPointerFromValue(item.DeletePolicy),
		InternetServiceProvider: fwHelper.StringPointerFromValue(item.InternetServiceProvider),
		InternetMaxBandwidthOut: fwHelper.Uint64PointerFromValue(item.InternetMaxBandwidthOut),
	}
}

// kubernetesImageCacheCredentialModelFromListElement decodes one element of a
// credentials types.List; ok is false when the element is unusable.
func kubernetesImageCacheCredentialModelFromListElement(ctx context.Context, element attr.Value, diags *diag.Diagnostics) (KubernetesImageCacheImageRegistryCredentialModel, bool) {
	var model KubernetesImageCacheImageRegistryCredentialModel
	if element == nil || element.IsNull() || element.IsUnknown() {
		return model, false
	}

	d := element.(types.Object).As(ctx, &model, basetypes.ObjectAsOptions{})
	diags.Append(d...)

	return model, !diags.HasError()
}

// kubernetesImageCachePasswordOrPrev keeps the password from the previous model value
// when the cloud reports the credential without a usable password
// (DescribeImageCaches masks it as an empty value). `index` is the position of
// the credential inside the cloud list; the value at the same index of `prev`
// is reused. Falls back to null when the cloud reports a real password, when
// there is no usable previous element at that position, or when the previous
// password is unknown.
func kubernetesImageCachePasswordOrPrev(ctx context.Context, cloud *string, index int, prev types.List, diags *diag.Diagnostics) types.String {
	if cloud != nil && *cloud != "" {
		return types.StringValue(*cloud)
	}

	if prev.IsNull() || prev.IsUnknown() {
		return types.StringNull()
	}

	elements := prev.Elements()
	if index >= len(elements) {
		return types.StringNull()
	}

	model, ok := kubernetesImageCacheCredentialModelFromListElement(ctx, elements[index], diags)
	if !ok || model.Password.IsNull() || model.Password.IsUnknown() {
		return types.StringNull()
	}

	return model.Password
}

// kubernetesImageCacheFlattenCredentials maps the cloud credentials into the model
// type (nil becomes null, an empty list stays an empty list). `prev` carries
// the previous model value; its passwords are re-used when the cloud reports
// the masked ones (see kubernetesImageCachePasswordOrPrev). The read-back callers
// pass the planned value, so an unknown planned password element is kept
// planned; the refresh caller passes the previous state.
func kubernetesImageCacheFlattenCredentials(ctx context.Context, credentials []*tkev20180525.ImageRegistryCredential, prev types.List, diags *diag.Diagnostics) types.List {
	if credentials == nil {
		return types.ListNull(kubernetesImageCacheCredentialAttrType())
	}

	values := make([]KubernetesImageCacheImageRegistryCredentialModel, 0, len(credentials))
	for index, credential := range credentials {
		if credential == nil {
			continue
		}

		values = append(values, KubernetesImageCacheImageRegistryCredentialModel{
			Server:   fwHelper.StringPointerValueOrNull(credential.Server),
			Username: fwHelper.StringPointerValueOrNull(credential.Username),
			// DescribeImageCaches reports the password masked (an empty value,
			// sometimes a nil pointer). The truth is not knowable from the
			// cloud side, so the PREVIOUS configured value is kept: writing the
			// masked value into state would diff forever and re-trigger an
			// update on every plan (the caller keeps prev when the list is
			// empty through kubernetesImageCacheFlattenCredentialsOrPrev; this guard
			// covers a NON-empty cloud list whose passwords are masked).
			Password: kubernetesImageCachePasswordOrPrev(ctx, credential.Password, index, prev, diags),
			Name:     fwHelper.StringPointerValueOrNull(credential.Name),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, kubernetesImageCacheCredentialAttrType(), values)
	diags.Append(listDiags...)

	return list
}

// kubernetesImageCacheFlattenCredentialsOrPrev keeps the previous value when the cloud
// omits the field or reports an empty list (user-configurable attribute,
// refresh path). See kubernetesImageCacheFlattenTagsOrPrev for the null/empty rules.
func kubernetesImageCacheFlattenCredentialsOrPrev(ctx context.Context, credentials []*tkev20180525.ImageRegistryCredential, prev types.List, diags *diag.Diagnostics) types.List {
	if len(credentials) == 0 {
		return kubernetesImageCacheEmptyListOrPrev(prev, kubernetesImageCacheCredentialAttrType())
	}

	return kubernetesImageCacheFlattenCredentials(ctx, credentials, prev, diags)
}

// kubernetesImageCacheFlattenTags maps the cloud tags into the model type.
func kubernetesImageCacheFlattenTags(ctx context.Context, tags []*tkev20180525.Tag, diags *diag.Diagnostics) types.List {
	if tags == nil {
		return types.ListNull(kubernetesImageCacheTagAttrType())
	}

	values := make([]KubernetesImageCacheTagModel, 0, len(tags))
	for _, tag := range tags {
		if tag == nil {
			continue
		}

		values = append(values, KubernetesImageCacheTagModel{
			Key:   fwHelper.StringPointerValueOrNull(tag.Key),
			Value: fwHelper.StringPointerValueOrNull(tag.Value),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, kubernetesImageCacheTagAttrType(), values)
	diags.Append(listDiags...)

	return list
}

// kubernetesImageCacheFlattenTagsOrPrev keeps the previous value when the cloud omits
// the field or reports it as empty (user-configurable attribute, refresh
// path). The cloud answers an unset list with `[]`, which must NOT be written
// into state as an empty list: a configuration that omits the attribute is a
// null list, and `[] -> null` would show up as a permanent diff on every plan.
// An explicitly configured empty list stays an empty list; a non-empty
// previous value that the cloud cleared becomes null so the drift is visible.
func kubernetesImageCacheFlattenTagsOrPrev(ctx context.Context, tags []*tkev20180525.Tag, prev types.List, diags *diag.Diagnostics) types.List {
	if len(tags) == 0 {
		return kubernetesImageCacheEmptyListOrPrev(prev, kubernetesImageCacheTagAttrType())
	}

	return kubernetesImageCacheFlattenTags(ctx, tags, diags)
}

// kubernetesImageCacheEmptyListOrPrev normalizes the "cloud has no members" case of a
// user-configurable list: null/unknown previous values become null, an
// explicitly configured empty list is preserved, and a non-empty previous
// value the cloud cleared becomes null so the next plan refreshes it.
func kubernetesImageCacheEmptyListOrPrev(prev types.List, elemType attr.Type) types.List {
	if prev.IsNull() || prev.IsUnknown() {
		return types.ListNull(elemType)
	}

	if len(prev.Elements()) == 0 {
		return prev
	}

	return types.ListNull(elemType)
}

// findKubernetesImageCache picks this resource's own item from a describe list.
func findKubernetesImageCache(imageCaches []*tkev20180525.ImageCache, imageCacheId string) *tkev20180525.ImageCache {
	for _, imageCache := range imageCaches {
		if imageCache != nil && imageCache.ImageCacheId != nil && *imageCache.ImageCacheId == imageCacheId {
			return imageCache
		}
	}

	return nil
}
