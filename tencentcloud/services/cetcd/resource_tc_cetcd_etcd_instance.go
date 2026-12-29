package cetcd

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

var (
	_ resource.ResourceWithConfigure   = &EtcdInstanceResource{}
	_ resource.ResourceWithImportState = &EtcdInstanceResource{}
	_ resource.ResourceWithModifyPlan  = &EtcdInstanceResource{}
)

// NewEtcdInstanceResource is the factory referenced by
// tencentcloud/framework/registry.go to register this resource.
func NewEtcdInstanceResource() resource.Resource {
	return &EtcdInstanceResource{}
}

// EtcdInstanceResource implements resource.Resource for
// tencentcloud_cetcd_etcd_instance.
type EtcdInstanceResource struct {
	fw.ResourceWithConfigure
	fw.WithImportByID
}

// EtcdInstanceResourceModel maps the schema attributes; each attribute appears
// exactly once.
type EtcdInstanceResourceModel struct {
	Id       types.String           `tfsdk:"id"`
	Timeouts resourcetimeouts.Value `tfsdk:"timeouts"`

	Name               types.String `tfsdk:"name"`
	VpcId              types.String `tfsdk:"vpc_id"`
	ServiceSubnetId    types.String `tfsdk:"service_subnet_id"`
	SubnetIds          types.List   `tfsdk:"subnet_ids"`
	EtcdVersion        types.String `tfsdk:"etcd_version"`
	Size               types.Int64  `tfsdk:"size"`
	Description        types.String `tfsdk:"description"`
	Cpu                types.Int64  `tfsdk:"cpu"`
	Mem                types.Int64  `tfsdk:"mem"`
	StorageType        types.String `tfsdk:"storage_type"`
	AdvancedSettings   types.Object `tfsdk:"advanced_settings"`
	SecurityGroupIds   types.List   `tfsdk:"security_group_ids"`
	Tags               types.List   `tfsdk:"tags"`
	ChargeType         types.String `tfsdk:"charge_type"`
	ChargePrepaid      types.Object `tfsdk:"charge_prepaid"`
	DiskSize           types.Int64  `tfsdk:"disk_size"`
	DeletionProtection types.Bool   `tfsdk:"deletion_protection"`
	Password           types.String `tfsdk:"password"`
	EnableAuth         types.Bool   `tfsdk:"enable_auth"`
	EnableDeleteCos    types.Bool   `tfsdk:"enable_delete_cos"`
	Status             types.String `tfsdk:"status"`
	Version            types.String `tfsdk:"version"`
	Endpoint           types.String `tfsdk:"endpoint"`
	Members            types.List   `tfsdk:"members"`
}

// EtcdInstanceAdvancedSettingsModel maps the advanced_settings object.
type EtcdInstanceAdvancedSettingsModel struct {
	SecuritySettings       types.Object `tfsdk:"security_settings"`
	AutoCompactionSettings types.Object `tfsdk:"auto_compaction_settings"`
	MonitorSettings        types.Object `tfsdk:"monitor_settings"`
	BackupSettings         types.Object `tfsdk:"backup_settings"`
	CustomDomains          types.String `tfsdk:"custom_domains"`
	CustomIPs              types.String `tfsdk:"custom_ips"`
}

// EtcdInstanceSecuritySettingsModel maps the security_settings object.
type EtcdInstanceSecuritySettingsModel struct {
	Https          types.Bool `tfsdk:"https"`
	ClientCertAuth types.Bool `tfsdk:"client_cert_auth"`
}

// EtcdInstanceAutoCompactionSettingsModel maps the auto_compaction_settings
// object.
type EtcdInstanceAutoCompactionSettingsModel struct {
	AutoCompactionMode      types.String `tfsdk:"auto_compaction_mode"`
	AutoCompactionRetention types.String `tfsdk:"auto_compaction_retention"`
}

// EtcdInstanceMonitorSettingsModel maps the monitor_settings object.
type EtcdInstanceMonitorSettingsModel struct {
	PrometheusCreationParam     types.Object `tfsdk:"prometheus_creation_param"`
	ExistedPrometheusInstanceId types.String `tfsdk:"existed_prometheus_instance_id"`
}

// EtcdInstancePrometheusCreationParamModel maps the prometheus_creation_param
// object.
type EtcdInstancePrometheusCreationParamModel struct {
	SubnetId        types.String `tfsdk:"subnet_id"`
	DataRetention   types.Int64  `tfsdk:"data_retention"`
	GrafanaUserName types.String `tfsdk:"grafana_user_name"`
	GrafanaPassword types.String `tfsdk:"grafana_password"`
}

// EtcdInstanceBackupSettingsModel maps the backup_settings object.
type EtcdInstanceBackupSettingsModel struct {
	BackupInterval types.Int64  `tfsdk:"backup_interval"`
	MaxBackupCount types.Int64  `tfsdk:"max_backup_count"`
	User           types.String `tfsdk:"user"`
	Password       types.String `tfsdk:"password"`
	CosBucketName  types.String `tfsdk:"cos_bucket_name"`
}

// EtcdInstanceChargePrepaidModel maps the charge_prepaid object.
type EtcdInstanceChargePrepaidModel struct {
	Period    types.Int64  `tfsdk:"period"`
	RenewFlag types.String `tfsdk:"renew_flag"`
}

// EtcdInstanceTagModel maps one tags element.
type EtcdInstanceTagModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

// EtcdInstanceMemberModel maps one members element.
type EtcdInstanceMemberModel struct {
	Name    types.String `tfsdk:"name"`
	Version types.String `tfsdk:"version"`
	Zone    types.String `tfsdk:"zone"`
	Status  types.String `tfsdk:"status"`
}

func (r *EtcdInstanceResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cetcd_etcd_instance"
}

func (r *EtcdInstanceResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a Cloud Native Etcd (CETCD) instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Etcd instance name.",
			},
			"vpc_id": schema.StringAttribute{
				Required:    true,
				Description: "VPC to which the etcd belongs.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"service_subnet_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Subnet where the ip addresses used by etcd to provide external access is located.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"subnet_ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Subnets where the etcd is deployed.",
			},
			"etcd_version": schema.StringAttribute{
				Required:    true,
				Description: "Etcd version.",
			},
			"size": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Number of etcd nodes. Valid values: 1, 3, 5.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Description of the etcd cluster.",
			},
			"cpu": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Node CPU.",
			},
			"mem": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Node memory.",
			},
			"storage_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Node storage type.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"advanced_settings": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Advanced settings.",
				Attributes: map[string]schema.Attribute{
					"security_settings": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Security related settings.",
						PlanModifiers: []planmodifier.Object{
							objectplanmodifier.RequiresReplace(),
						},
						Attributes: map[string]schema.Attribute{
							"https": schema.BoolAttribute{
								Optional:    true,
								Description: "Whether to enable https.",
							},
							"client_cert_auth": schema.BoolAttribute{
								Optional:    true,
								Description: "Whether to enable client certificate authentication.",
							},
						},
					},
					"auto_compaction_settings": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Automatic compaction settings.",
						Attributes: map[string]schema.Attribute{
							"auto_compaction_mode": schema.StringAttribute{
								Required:    true,
								Description: "Automatic compaction mode.",
							},
							"auto_compaction_retention": schema.StringAttribute{
								Required:    true,
								Description: "Automatic compaction retention time / revision count.",
							},
						},
					},
					"monitor_settings": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Monitoring settings.",
						Attributes: map[string]schema.Attribute{
							"prometheus_creation_param": schema.SingleNestedAttribute{
								Optional:    true,
								Description: "Prometheus creation parameters.",
								Attributes: map[string]schema.Attribute{
									"subnet_id": schema.StringAttribute{
										Required:    true,
										Description: "Subnet ID.",
									},
									"data_retention": schema.Int64Attribute{
										Required:    true,
										Description: "Retention duration, in days only (12d = 12 days).",
									},
									"grafana_user_name": schema.StringAttribute{
										Required:    true,
										Description: "Grafana user name.",
									},
									"grafana_password": schema.StringAttribute{
										Required:    true,
										Sensitive:   true,
										Description: "Grafana password.",
									},
								},
							},
							"existed_prometheus_instance_id": schema.StringAttribute{
								Optional:    true,
								Description: "Prometheus ID.",
							},
						},
					},
					"backup_settings": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Backup related settings.",
						PlanModifiers: []planmodifier.Object{
							objectplanmodifier.RequiresReplace(),
						},
						Attributes: map[string]schema.Attribute{
							"backup_interval": schema.Int64Attribute{
								Required:    true,
								Description: "Backup interval, in seconds.",
							},
							"max_backup_count": schema.Int64Attribute{
								Required:    true,
								Description: "Maximum number of backups.",
							},
							"user": schema.StringAttribute{
								Optional:    true,
								Description: "User name.",
							},
							"password": schema.StringAttribute{
								Optional:    true,
								Sensitive:   true,
								Description: "Password.",
							},
							"cos_bucket_name": schema.StringAttribute{
								Optional:    true,
								Description: "COS bucket name.",
							},
						},
					},
					"custom_domains": schema.StringAttribute{
						Optional:    true,
						Description: "Custom domains.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
						},
					},
					"custom_ips": schema.StringAttribute{
						Optional:    true,
						Description: "Custom ip addresses.",
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.RequiresReplace(),
						},
					},
				},
			},
			"security_group_ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "List of security groups bound to the instance.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"tags": schema.ListNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Tencent Cloud tags.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"key": schema.StringAttribute{
							Required:    true,
							Description: "Tag key.",
						},
						"value": schema.StringAttribute{
							Required:    true,
							Description: "Tag value.",
						},
					},
				},
			},
			"charge_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Charge type. Valid values: `PREPAID` (prepaid), `POSTPAID_BY_HOUR` (postpaid by hour).",
			},
			"charge_prepaid": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Prepaid related configuration.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"period": schema.Int64Attribute{
						Required:    true,
						Description: "Prepaid purchase period, in months.",
					},
					"renew_flag": schema.StringAttribute{
						Required:    true,
						Description: "Prepaid auto-renewal setting. Valid values: `NOTIFY_AND_MANUAL_RENEW` (default state, the user has not set it, i.e. the initial state), `NOTIFY_AND_AUTO_RENEW` (auto-renewal), `DISABLE_NOTIFY_AND_MANUAL_RENEW` (explicitly no auto-renewal, set by the user).",
					},
				},
			},
			"disk_size": schema.Int64Attribute{
				Optional:    true,
				Description: "Storage size in GB.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"deletion_protection": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Deletion protection: true means deletion protection is enabled; false means it is disabled.",
			},
			"password": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Password of the root account.",
			},
			"enable_auth": schema.BoolAttribute{
				Optional:    true,
				Description: "Synchronize the auth state.",
			},
			"enable_delete_cos": schema.BoolAttribute{
				Optional:    true,
				Description: "Delete the COS data associated with the cluster.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Instance status.",
			},
			"version": schema.StringAttribute{
				Computed:    true,
				Description: "Etcd version reported by the cloud.",
			},
			"endpoint": schema.StringAttribute{
				Computed:    true,
				Description: "External access address.",
			},
			"members": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Etcd member information.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Node name.",
						},
						"version": schema.StringAttribute{
							Computed:    true,
							Description: "Current version of the node.",
						},
						"zone": schema.StringAttribute{
							Computed:    true,
							Description: "Availability zone.",
						},
						"status": schema.StringAttribute{
							Computed:    true,
							Description: "Node status.",
						},
					},
				},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": etcdInstanceTimeoutsBlock(ctx),
		},
	}
}

// defaultEtcdInstanceAsyncTimeout is the built-in maximum duration to wait
// for an asynchronous etcd instance task when the user does not override it
// through the `timeouts` block.
const defaultEtcdInstanceAsyncTimeout = 30 * time.Minute

// etcdInstanceTimeoutsBlock builds the `timeouts` block from the official
// terraform-plugin-framework-timeouts module.
func etcdInstanceTimeoutsBlock(ctx context.Context) schema.Block {
	block := resourcetimeouts.Block(ctx, resourcetimeouts.Opts{
		Create:            true,
		Update:            true,
		Delete:            true,
		CreateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous creation task. Default is `30m`.",
		UpdateDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous update task. Default is `30m`.",
		DeleteDescription: "A string that can be parsed as a duration (https://pkg.go.dev/time#ParseDuration), e.g. `30m`. It limits how long to wait for the asynchronous deletion task. Default is `30m`.",
	})

	if nested, ok := block.(schema.SingleNestedBlock); ok {
		nested.Description = "The timeouts block allows you to specify the timeout for the create/update/delete operations."
		return nested
	}

	return block
}

// Create handles `terraform apply` for new resources.
func (r *EtcdInstanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan EtcdInstanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createEtcdInstanceRequest := cetcdv20220325.NewCreateEtcdInstanceRequest()
	expandEtcdInstanceCreateRequest(ctx, &plan, createEtcdInstanceRequest, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewCetcdService(r.Client())

	timeout, timeoutDiags := plan.Timeouts.Create(ctx, defaultEtcdInstanceAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId, err := service.CreateEtcdInstance(ctx, createEtcdInstanceRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating etcd instance",
			fmt.Sprintf("CreateEtcdInstance failed: %v", err),
		)

		return
	}

	if instanceId == "" {
		resp.Diagnostics.AddError(
			"Error creating etcd instance",
			"CreateEtcdInstance returned an empty instance id.",
		)

		return
	}

	plan.Id = types.StringValue(instanceId)

	planned := plan
	normalizeEtcdInstanceComputedUnknowns(&plan)

	// Persist the identity before waiting so a failed or timed-out wait still
	// leaves a destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := service.WaitEtcdTaskDone(ctx, instanceId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for etcd instance creation",
			fmt.Sprintf("etcd instance %s creation wait failed: %v", instanceId, err),
		)

		return
	}

	// password / enable_auth / enable_delete_cos are only accepted by
	// ModifyEtcdAttribute, so values configured at creation are applied right
	// after the instance is created (conventions section 7.0 rule 17 (d)).
	if !plan.Password.IsNull() || !plan.EnableAuth.IsNull() || !plan.EnableDeleteCos.IsNull() {
		if err := applyEtcdInstanceAttributeAfterCreate(ctx, service, &plan, instanceId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error applying etcd instance attributes after create",
				fmt.Sprintf("ModifyEtcdAttribute failed: %v", err),
			)

			return
		}
	}

	item, err := readEtcdInstance(ctx, service, instanceId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading etcd instance after create", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"Etcd instance not readable after create",
			fmt.Sprintf("etcd instance %s was created but cannot be read back", instanceId),
		)

		return
	}

	applyEtcdInstanceReadBack(ctx, &planned, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
}

// readEtcdInstance describes the instance by id and picks its own item from
// the returned list; nil means the instance no longer exists.
func readEtcdInstance(ctx context.Context, service CetcdService, instanceId string) (*etcdInstanceItem, error) {
	describeEtcdInstancesRequest := cetcdv20220325.NewDescribeEtcdInstancesRequest()
	describeEtcdInstancesRequest.InstanceIds = []*string{&instanceId}

	// The raw describe shape is used because the vendored SDK Etcd struct lacks
	// several live fields (service subnet, size, cpu, mem, storage type,
	// subnet / security group ids, charge type, advanced configurations, tags).
	etcds, err := service.DescribeEtcdInstancesRaw(ctx, describeEtcdInstancesRequest)
	if err != nil {
		return nil, err
	}

	return findEtcdInstance(etcds, instanceId), nil
}

// Read handles `terraform refresh` and post-apply state refresh.
func (r *EtcdInstanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state EtcdInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := state.Id.ValueString()

	service := NewCetcdService(r.Client())

	item, err := readEtcdInstance(ctx, service, instanceId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading etcd instance", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddWarning(
			"Resource not found",
			fmt.Sprintf("etcd instance %s not found, removing from state.", instanceId),
		)

		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(refreshEtcdInstanceModel(ctx, &state, item)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. The six update APIs are grouped by
// the attributes they own and each is called only when one of them changed.
func (r *EtcdInstanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan EtcdInstanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state EtcdInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := state.Id.ValueString()

	service := NewCetcdService(r.Client())

	timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultEtcdInstanceAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// ModifyEtcdAttribute: name, description, subnet_ids, password,
	// enable_auth, enable_delete_cos.
	if !plan.Name.Equal(state.Name) || etcdInstanceStringChanged(plan.Description, state.Description) ||
		!plan.SubnetIds.Equal(state.SubnetIds) || !plan.Password.Equal(state.Password) ||
		!plan.EnableAuth.Equal(state.EnableAuth) || !plan.EnableDeleteCos.Equal(state.EnableDeleteCos) {
		modifyEtcdAttributeRequest := cetcdv20220325.NewModifyEtcdAttributeRequest()
		modifyEtcdAttributeRequest.InstanceId = &instanceId
		modifyEtcdAttributeRequest.Name = fwHelper.StringPointerFromValue(plan.Name)
		modifyEtcdAttributeRequest.Description = fwHelper.StringPointerFromValue(plan.Description)
		modifyEtcdAttributeRequest.SubnetIds = fwHelper.PointersFromList[string](ctx, plan.SubnetIds, &resp.Diagnostics)
		modifyEtcdAttributeRequest.Password = fwHelper.StringPointerFromValue(plan.Password)
		modifyEtcdAttributeRequest.EnableAuth = fwHelper.BoolPointerFromValue(plan.EnableAuth)
		modifyEtcdAttributeRequest.EnableDeleteCos = fwHelper.BoolPointerFromValue(plan.EnableDeleteCos)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyEtcdAttribute(ctx, modifyEtcdAttributeRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating etcd instance attribute",
				fmt.Sprintf("ModifyEtcdAttribute failed: %v", err),
			)

			return
		}

		if err := service.WaitEtcdTaskDone(ctx, instanceId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for etcd instance attribute update",
				fmt.Sprintf("etcd instance %s update wait failed: %v", instanceId, err),
			)

			return
		}
	}

	// UpgradeEtcdInstance: etcd_version.
	if !plan.EtcdVersion.Equal(state.EtcdVersion) {
		upgradeEtcdInstanceRequest := cetcdv20220325.NewUpgradeEtcdInstanceRequest()
		upgradeEtcdInstanceRequest.InstanceId = &instanceId
		upgradeEtcdInstanceRequest.EtcdVersion = fwHelper.StringPointerFromValue(plan.EtcdVersion)

		if err := service.UpgradeEtcdInstance(ctx, upgradeEtcdInstanceRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error upgrading etcd instance",
				fmt.Sprintf("UpgradeEtcdInstance failed: %v", err),
			)

			return
		}

		if err := service.WaitEtcdTaskDone(ctx, instanceId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for etcd instance upgrade",
				fmt.Sprintf("etcd instance %s upgrade wait failed: %v", instanceId, err),
			)

			return
		}
	}

	// ResizeEtcdInstance: size.
	if !plan.Size.IsUnknown() && !plan.Size.Equal(state.Size) {
		resizeEtcdInstanceRequest := cetcdv20220325.NewResizeEtcdInstanceRequest()
		resizeEtcdInstanceRequest.InstanceId = &instanceId
		resizeEtcdInstanceRequest.Size = fwHelper.Uint64PointerFromValue(plan.Size)

		if err := service.ResizeEtcdInstance(ctx, resizeEtcdInstanceRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error resizing etcd instance",
				fmt.Sprintf("ResizeEtcdInstance failed: %v", err),
			)

			return
		}

		if err := service.WaitEtcdTaskDone(ctx, instanceId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for etcd instance resize",
				fmt.Sprintf("etcd instance %s resize wait failed: %v", instanceId, err),
			)

			return
		}
	}

	// ModifyEtcdConfiguration: cpu, mem, charge_type, auto_compaction_settings,
	// monitor_settings, prepaid_config. Size is also accepted by this API but
	// is owned by ResizeEtcdInstance above.
	var plannedAdvancedSettings EtcdInstanceAdvancedSettingsModel
	if !plan.AdvancedSettings.IsUnknown() && !plan.AdvancedSettings.IsNull() {
		resp.Diagnostics.Append(plan.AdvancedSettings.As(ctx, &plannedAdvancedSettings, basetypes.ObjectAsOptions{})...)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	var stateAdvancedSettings EtcdInstanceAdvancedSettingsModel
	if !state.AdvancedSettings.IsUnknown() && !state.AdvancedSettings.IsNull() {
		resp.Diagnostics.Append(state.AdvancedSettings.As(ctx, &stateAdvancedSettings, basetypes.ObjectAsOptions{})...)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	if etcdInstanceInt64Changed(plan.Cpu, state.Cpu) || etcdInstanceInt64Changed(plan.Mem, state.Mem) || etcdInstanceStringChanged(plan.ChargeType, state.ChargeType) ||
		!plannedAdvancedSettings.AutoCompactionSettings.Equal(stateAdvancedSettings.AutoCompactionSettings) ||
		!plannedAdvancedSettings.MonitorSettings.Equal(stateAdvancedSettings.MonitorSettings) {
		modifyEtcdConfigurationRequest := cetcdv20220325.NewModifyEtcdConfigurationRequest()
		modifyEtcdConfigurationRequest.InstanceId = &instanceId
		modifyEtcdConfigurationRequest.AutoCompactionSettings = expandEtcdInstanceAutoCompactionSettings(ctx, plannedAdvancedSettings.AutoCompactionSettings, &resp.Diagnostics)
		modifyEtcdConfigurationRequest.MonitorSettings = expandEtcdInstanceMonitorSettings(ctx, plannedAdvancedSettings.MonitorSettings, &resp.Diagnostics)
		modifyEtcdConfigurationRequest.ChargeType = fwHelper.StringPointerFromValue(plan.ChargeType)
		modifyEtcdConfigurationRequest.InstanceConfig = expandEtcdInstanceInstanceConfig(ctx, plan.Cpu, plan.Mem, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyEtcdConfiguration(ctx, modifyEtcdConfigurationRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error modifying etcd instance configuration",
				fmt.Sprintf("ModifyEtcdConfiguration failed: %v", err),
			)

			return
		}

		if err := service.WaitEtcdTaskDone(ctx, instanceId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for etcd instance configuration update",
				fmt.Sprintf("etcd instance %s configuration update wait failed: %v", instanceId, err),
			)

			return
		}
	}

	// EnableEtcdInstanceDeletionProtection / DisableEtcdInstanceDeletionProtection.
	// An unknown plan value (Optional+Computed left unchanged) is not a change;
	// a null plan value (attribute removed from the configuration) is not a
	// change either, so only an explicit configured value drives the switch.
	if !plan.DeletionProtection.IsUnknown() && !plan.DeletionProtection.IsNull() && !plan.DeletionProtection.Equal(state.DeletionProtection) {
		log.Printf("[DEBUG]%s etcd instance %s deletion_protection plan=%s state=%s, switching",
			tccommon.GetLogId(ctx), instanceId, plan.DeletionProtection.String(), state.DeletionProtection.String())

		if err := switchEtcdInstanceDeletionProtection(ctx, service, instanceId, plan.DeletionProtection.ValueBool(), timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error switching etcd instance deletion protection",
				err.Error(),
			)

			return
		}
	}

	item, err := readEtcdInstance(ctx, service, instanceId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading etcd instance after update", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"Etcd instance not readable after update",
			fmt.Sprintf("etcd instance %s was updated but cannot be read back", instanceId),
		)

		return
	}

	plan.Id = state.Id
	applyEtcdInstanceReadBack(ctx, &plan, item, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// switchEtcdInstanceDeletionProtection enables or disables deletion protection
// and waits for the resulting task.
func switchEtcdInstanceDeletionProtection(ctx context.Context, service CetcdService, instanceId string, enable bool, timeout time.Duration) error {
	if enable {
		enableRequest := cetcdv20220325.NewEnableEtcdInstanceDeletionProtectionRequest()
		enableRequest.InstanceId = &instanceId
		if err := service.EnableEtcdInstanceDeletionProtection(ctx, enableRequest); err != nil {
			return fmt.Errorf("EnableEtcdInstanceDeletionProtection failed: %w", err)
		}
	} else {
		disableRequest := cetcdv20220325.NewDisableEtcdInstanceDeletionProtectionRequest()
		disableRequest.InstanceId = &instanceId
		if err := service.DisableEtcdInstanceDeletionProtection(ctx, disableRequest); err != nil {
			return fmt.Errorf("DisableEtcdInstanceDeletionProtection failed: %w", err)
		}
	}

	return service.WaitEtcdTaskDone(ctx, instanceId, timeout)
}

// applyEtcdInstanceAttributeAfterCreate sends the ModifyEtcdAttribute-only
// attributes (password / enable_auth / enable_delete_cos) configured at
// creation and waits for the resulting task.
func applyEtcdInstanceAttributeAfterCreate(ctx context.Context, service CetcdService, plan *EtcdInstanceResourceModel, instanceId string, timeout time.Duration) error {
	modifyEtcdAttributeRequest := cetcdv20220325.NewModifyEtcdAttributeRequest()
	modifyEtcdAttributeRequest.InstanceId = &instanceId
	modifyEtcdAttributeRequest.Password = fwHelper.StringPointerFromValue(plan.Password)
	modifyEtcdAttributeRequest.EnableAuth = fwHelper.BoolPointerFromValue(plan.EnableAuth)
	modifyEtcdAttributeRequest.EnableDeleteCos = fwHelper.BoolPointerFromValue(plan.EnableDeleteCos)

	if err := service.ModifyEtcdAttribute(ctx, modifyEtcdAttributeRequest); err != nil {
		return err
	}

	return service.WaitEtcdTaskDone(ctx, instanceId, timeout)
}

// ModifyPlan reconciles the `timeouts` block by duration semantics: a stage
// whose configured duration equals the one stored in state (for example `30m`
// vs `1800s`) keeps the state spelling, so the plan reports no in-place diff
// for an equivalent spelling. Create and destroy plans are no-ops for that
// reconciliation; destroy plans additionally refuse to destroy an instance
// whose state records deletion protection as enabled.
func (r *EtcdInstanceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	resp.Diagnostics.Append(fw.TimeoutsModifyPlan(ctx, req, resp)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Only a destroy plan has a null planned object with a non-null prior
	// state. Terraform passes a NULL configuration for destroy plans, so the
	// check below can only rely on state.
	if req.State.Raw.IsNull() || !req.Plan.Raw.IsNull() {
		return
	}

	var deletionProtection types.Bool
	if diags := req.State.GetAttribute(ctx, path.Root("deletion_protection"), &deletionProtection); diags.HasError() {
		return
	}
	if deletionProtection.IsNull() || deletionProtection.IsUnknown() || !deletionProtection.ValueBool() {
		return
	}

	instanceId := ""
	var stateId types.String
	if diags := req.State.GetAttribute(ctx, path.Root("id"), &stateId); !diags.HasError() && !stateId.IsNull() && !stateId.IsUnknown() {
		instanceId = stateId.ValueString()
	}

	resp.Diagnostics.AddError(
		"Error deleting etcd instance",
		fmt.Sprintf("etcd instance %s deletion protection is enabled, cannot delete; please set deletion_protection to `false` to disable deletion protection and then run destroy again", instanceId),
	)
}

// Delete handles resource deletion.
func (r *EtcdInstanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state EtcdInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := state.Id.ValueString()

	deleteEtcdInstanceRequest := cetcdv20220325.NewDeleteEtcdInstanceRequest()
	deleteEtcdInstanceRequest.InstanceId = &instanceId

	service := NewCetcdService(r.Client())

	timeout, timeoutDiags := state.Timeouts.Delete(ctx, defaultEtcdInstanceAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := switchEtcdInstanceDeletionProtection(ctx, service, instanceId, false, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error disabling etcd instance deletion protection before force delete",
			err.Error(),
		)
		return
	}

	if err := service.DeleteEtcdInstance(ctx, deleteEtcdInstanceRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting etcd instance",
			fmt.Sprintf("DeleteEtcdInstance failed: %v", err),
		)

		return
	}

	if err := service.WaitEtcdTaskDone(ctx, instanceId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for etcd instance deletion",
			fmt.Sprintf("etcd instance %s deletion wait failed: %v", instanceId, err),
		)

		return
	}
}

// expandEtcdInstanceCreateRequest fills the CreateEtcdInstance request from the
// planned model.
func expandEtcdInstanceCreateRequest(ctx context.Context, plan *EtcdInstanceResourceModel, request *cetcdv20220325.CreateEtcdInstanceRequest, diags *diag.Diagnostics) {
	request.Name = fwHelper.StringPointerFromValue(plan.Name)
	request.VpcId = fwHelper.StringPointerFromValue(plan.VpcId)
	request.ServiceSubnetId = fwHelper.StringPointerFromValue(plan.ServiceSubnetId)
	request.SubnetIds = fwHelper.PointersFromList[string](ctx, plan.SubnetIds, diags)
	request.EtcdVersion = fwHelper.StringPointerFromValue(plan.EtcdVersion)
	request.Size = fwHelper.Uint64PointerFromValue(plan.Size)
	request.Description = fwHelper.StringPointerFromValue(plan.Description)
	request.Cpu = fwHelper.Uint64PointerFromValue(plan.Cpu)
	request.Mem = fwHelper.Uint64PointerFromValue(plan.Mem)
	request.StorageType = fwHelper.StringPointerFromValue(plan.StorageType)
	request.SecurityGroupIds = fwHelper.PointersFromList[string](ctx, plan.SecurityGroupIds, diags)
	request.Tags = expandEtcdInstanceTags(ctx, plan.Tags, diags)
	request.ChargeType = fwHelper.StringPointerFromValue(plan.ChargeType)
	request.DiskSize = fwHelper.Uint64PointerFromValue(plan.DiskSize)
	request.DeletionProtection = fwHelper.BoolPointerFromValue(plan.DeletionProtection)

	if !plan.ChargePrepaid.IsNull() && !plan.ChargePrepaid.IsUnknown() {
		var chargePrepaid EtcdInstanceChargePrepaidModel
		diags.Append(plan.ChargePrepaid.As(ctx, &chargePrepaid, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return
		}

		request.ChargePrepaid = &cetcdv20220325.ChargePrepaidConfig{
			Period:    fwHelper.Int64PointerFromValue(chargePrepaid.Period),
			RenewFlag: fwHelper.StringPointerFromValue(chargePrepaid.RenewFlag),
		}
	}

	if !plan.AdvancedSettings.IsNull() && !plan.AdvancedSettings.IsUnknown() {
		var advanced EtcdInstanceAdvancedSettingsModel
		diags.Append(plan.AdvancedSettings.As(ctx, &advanced, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return
		}

		request.AdvancedSettings = expandEtcdInstanceAdvancedSettings(ctx, advanced, diags)
	}
}

// expandEtcdInstanceAdvancedSettings converts the advanced_settings object
// into the SDK structure.
func expandEtcdInstanceAdvancedSettings(ctx context.Context, advanced EtcdInstanceAdvancedSettingsModel, diags *diag.Diagnostics) *cetcdv20220325.EtcdAdvancedSettings {
	// Sub-objects the user did not configure expand to nil, so the request
	// never carries an object whose required members are empty.
	expanded := &cetcdv20220325.EtcdAdvancedSettings{
		SecuritySettings:       expandEtcdInstanceSecuritySettings(ctx, advanced.SecuritySettings, diags),
		AutoCompactionSettings: expandEtcdInstanceAutoCompactionSettings(ctx, advanced.AutoCompactionSettings, diags),
		MonitorSettings:        expandEtcdInstanceMonitorSettings(ctx, advanced.MonitorSettings, diags),
		BackupSettings:         expandEtcdInstanceBackupSettings(ctx, advanced.BackupSettings, diags),
		CustomDomains:          fwHelper.StringPointerFromValue(advanced.CustomDomains),
		CustomIPs:              fwHelper.StringPointerFromValue(advanced.CustomIPs),
	}

	if expanded.SecuritySettings == nil && expanded.AutoCompactionSettings == nil && expanded.MonitorSettings == nil &&
		expanded.BackupSettings == nil && expanded.CustomDomains == nil && expanded.CustomIPs == nil {
		return nil
	}

	return expanded
}

// expandEtcdInstanceSecuritySettings converts the security_settings object
// into the SDK structure.
func expandEtcdInstanceSecuritySettings(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cetcdv20220325.EtcdSecuritySettings {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model EtcdInstanceSecuritySettingsModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	https := fwHelper.BoolPointerFromValue(model.Https)
	clientCertAuth := fwHelper.BoolPointerFromValue(model.ClientCertAuth)
	if https == nil && clientCertAuth == nil {
		return nil
	}

	return &cetcdv20220325.EtcdSecuritySettings{
		Https:          https,
		ClientCertAuth: clientCertAuth,
	}
}

// expandEtcdInstanceAutoCompactionSettings converts the auto_compaction_settings
// object into the SDK structure.
func expandEtcdInstanceAutoCompactionSettings(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cetcdv20220325.EtcdAutoCompactionSettings {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model EtcdInstanceAutoCompactionSettingsModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	mode, retention := fwHelper.StringPointerFromValue(model.AutoCompactionMode), fwHelper.StringPointerFromValue(model.AutoCompactionRetention)
	if mode == nil && retention == nil {
		return nil
	}

	return &cetcdv20220325.EtcdAutoCompactionSettings{
		AutoCompactionMode:      mode,
		AutoCompactionRetention: retention,
	}
}

// expandEtcdInstanceMonitorSettings converts the monitor_settings object into
// the SDK structure.
func expandEtcdInstanceMonitorSettings(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cetcdv20220325.EtcdMonitorSettings {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model EtcdInstanceMonitorSettingsModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	prometheusCreationParam := expandEtcdInstancePrometheusCreationParam(ctx, model.PrometheusCreationParam, diags)
	existedPrometheusInstanceId := fwHelper.StringPointerFromValue(model.ExistedPrometheusInstanceId)
	if prometheusCreationParam == nil && existedPrometheusInstanceId == nil {
		return nil
	}

	return &cetcdv20220325.EtcdMonitorSettings{
		PrometheusCreationParam:     prometheusCreationParam,
		ExistedPrometheusInstanceId: existedPrometheusInstanceId,
	}
}

// expandEtcdInstancePrometheusCreationParam converts the
// prometheus_creation_param object into the SDK structure.
func expandEtcdInstancePrometheusCreationParam(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cetcdv20220325.PrometheusCreationParam {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model EtcdInstancePrometheusCreationParamModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cetcdv20220325.PrometheusCreationParam{
		SubnetId:        fwHelper.StringPointerFromValue(model.SubnetId),
		DataRetention:   fwHelper.Int64PointerFromValue(model.DataRetention),
		GrafanaUserName: fwHelper.StringPointerFromValue(model.GrafanaUserName),
		GrafanaPassword: fwHelper.StringPointerFromValue(model.GrafanaPassword),
	}
}

// expandEtcdInstanceBackupSettings converts the backup_settings object into
// the SDK structure.
func expandEtcdInstanceBackupSettings(ctx context.Context, value types.Object, diags *diag.Diagnostics) *cetcdv20220325.EtcdBackupSettings {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var model EtcdInstanceBackupSettingsModel
	diags.Append(value.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cetcdv20220325.EtcdBackupSettings{
		BackupInterval: fwHelper.Int64PointerFromValue(model.BackupInterval),
		MaxBackupCount: fwHelper.Int64PointerFromValue(model.MaxBackupCount),
		User:           fwHelper.StringPointerFromValue(model.User),
		Password:       fwHelper.StringPointerFromValue(model.Password),
		CosBucketName:  fwHelper.StringPointerFromValue(model.CosBucketName),
	}
}

// expandEtcdInstanceInstanceConfig converts cpu / mem into the InstanceConfig
// structure accepted by ModifyEtcdConfiguration.
func expandEtcdInstanceInstanceConfig(ctx context.Context, cpu, mem types.Int64, diags *diag.Diagnostics) *cetcdv20220325.InstanceConfig {
	if cpu.IsNull() || cpu.IsUnknown() || mem.IsNull() || mem.IsUnknown() {
		return nil
	}

	return &cetcdv20220325.InstanceConfig{
		Cpu: fwHelper.Uint64PointerFromValue(cpu),
		Mem: fwHelper.Uint64PointerFromValue(mem),
	}
}

// expandEtcdInstanceTags converts the tags list into the SDK structure.
func expandEtcdInstanceTags(ctx context.Context, value types.List, diags *diag.Diagnostics) []*cetcdv20220325.Tag {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var items []EtcdInstanceTagModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil
	}

	tags := make([]*cetcdv20220325.Tag, 0, len(items))
	for _, item := range items {
		tags = append(tags, &cetcdv20220325.Tag{
			Key:   fwHelper.StringPointerFromValue(item.Key),
			Value: fwHelper.StringPointerFromValue(item.Value),
		})
	}

	return tags
}

// refreshEtcdInstanceModel copies cloud-owned fields into the model for READ
// (refresh / import): the cloud truth is recorded, drift becomes visible.
func refreshEtcdInstanceModel(ctx context.Context, m *EtcdInstanceResourceModel, item *etcdInstanceItem) diag.Diagnostics {
	if item == nil {
		return nil
	}

	var diags diag.Diagnostics

	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.VpcId = fwHelper.StringValueOrPrev(item.VpcId, m.VpcId)
	m.ServiceSubnetId = fwHelper.StringValueOrPrev(item.ServiceSubnetId, m.ServiceSubnetId)
	m.EtcdVersion = fwHelper.StringValueOrPrev(item.Version, m.EtcdVersion)
	// The live API reports Size directly; the member count is the fallback.
	if item.Size != nil {
		m.Size = fwHelper.Int64ValueFromUintOrPrev(item.Size, m.Size)
	} else if len(item.Members) > 0 {
		m.Size = types.Int64Value(int64(len(item.Members)))
	}
	m.Description = fwHelper.StringValueOrPrev(item.Description, m.Description)
	m.Cpu = fwHelper.Int64ValueFromUintOrPrev(item.Cpu, m.Cpu)
	m.Mem = fwHelper.Int64ValueFromUintOrPrev(item.Mem, m.Mem)
	m.StorageType = fwHelper.StringValueOrPrev(item.StorageType, m.StorageType)
	m.SubnetIds = fwHelper.ListFromPointersOrPrev(ctx, types.StringType, item.SubnetIds, m.SubnetIds, &diags)
	m.SecurityGroupIds = fwHelper.ListFromPointersOrPrev(ctx, types.StringType, item.SecurityGroupIds, m.SecurityGroupIds, &diags)
	m.Tags = flattenEtcdInstanceTagsOrPrev(ctx, item.Tags, m.Tags, &diags)
	m.ChargeType = fwHelper.StringValueOrPrev(item.ChargeType, m.ChargeType)
	// deletion_protection records the configured desired state: the Update
	// path drives the cloud to it through Enable / DisableEtcdInstanceDeletion
	// Protection, and Delete reads it to decide whether the protection has to
	// be turned off first. Only an omitted configuration (null state) adopts
	// the cloud value; a configured false is kept as false.
	if m.DeletionProtection.IsNull() {
		m.DeletionProtection = fwHelper.BoolValueOrNull(item.DeletionProtection)
	}
	m.Status = fwHelper.StringPointerValueOrNull(item.Status)
	m.Version = fwHelper.StringPointerValueOrNull(item.Version)
	m.Endpoint = fwHelper.StringPointerValueOrNull(item.Endpoint)
	m.Members = flattenEtcdInstanceMembers(ctx, item.Members, m.Members, &diags)
	refreshEtcdInstanceAdvancedSettings(ctx, m, item.AdvancedConfigurations, &diags)

	return diags
}

// refreshEtcdInstanceAdvancedSettings copies the advanced settings the cloud
// reports back into the model (Read / import). Only the objects the live API
// returns are refreshed; the others keep their previous value.
func refreshEtcdInstanceAdvancedSettings(ctx context.Context, m *EtcdInstanceResourceModel, cloud *etcdInstanceAdvancedConfigurations, diags *diag.Diagnostics) {
	if cloud == nil {
		return
	}

	// Every nested object starts as a typed null: the zero value types.Object{}
	// carries no attribute types and fails the framework's type check when it
	// reaches the state.
	model := EtcdInstanceAdvancedSettingsModel{
		SecuritySettings:       types.ObjectNull(EtcdInstanceSecuritySettingsAttrTypes()),
		AutoCompactionSettings: types.ObjectNull(EtcdInstanceAutoCompactionSettingsAttrTypes()),
		MonitorSettings:        types.ObjectNull(EtcdInstanceMonitorSettingsAttrTypes()),
		BackupSettings:         types.ObjectNull(EtcdInstanceBackupSettingsAttrTypes()),
	}
	if !m.AdvancedSettings.IsNull() && !m.AdvancedSettings.IsUnknown() {
		diags.Append(m.AdvancedSettings.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return
		}
	}

	if cloud.SecurityConfigurations != nil {
		model.SecuritySettings = flattenEtcdInstanceSecuritySettings(ctx, cloud.SecurityConfigurations, model.SecuritySettings, diags)
	}

	if cloud.AutoCompactionConfigurations != nil {
		model.AutoCompactionSettings = flattenEtcdInstanceAutoCompactionSettings(ctx, cloud.AutoCompactionConfigurations, model.AutoCompactionSettings, diags)
	}

	if cloud.MonitorSettings != nil && cloud.MonitorSettings.ExistedPrometheusInstanceId != nil {
		monitor := EtcdInstanceMonitorSettingsModel{
			PrometheusCreationParam: types.ObjectNull(EtcdInstancePrometheusCreationParamAttrTypes()),
		}
		if !model.MonitorSettings.IsNull() && !model.MonitorSettings.IsUnknown() {
			diags.Append(model.MonitorSettings.As(ctx, &monitor, basetypes.ObjectAsOptions{})...)
			if diags.HasError() {
				return
			}
		}

		// The cloud reports "" when no Prometheus instance is bound: an empty
		// string is "not set" and is recorded as null (conventions section 2
		// rule 10), so an omitted configuration shows no diff and a binding
		// removed on the cloud side surfaces as drift.
		monitor.ExistedPrometheusInstanceId = fwHelper.StringValueOrNull(*cloud.MonitorSettings.ExistedPrometheusInstanceId)
		model.MonitorSettings = etcdInstanceFlattenObject(ctx, EtcdInstanceMonitorSettingsAttrTypes(), monitor, diags)
	}

	m.AdvancedSettings = etcdInstanceFlattenObject(ctx, EtcdInstanceAdvancedSettingsAttrTypes(), model, diags)
}

// flattenEtcdInstanceSecuritySettings converts the cloud security settings
// into the model object; an absent cloud object keeps the previous value.
func flattenEtcdInstanceSecuritySettings(ctx context.Context, cloud *cetcdv20220325.EtcdSecuritySettings, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return prev
	}

	var model EtcdInstanceSecuritySettingsModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(EtcdInstanceSecuritySettingsAttrTypes())
		}
	}

	model.Https = fwHelper.BoolValueOrPrev(cloud.Https, model.Https)
	model.ClientCertAuth = fwHelper.BoolValueOrPrev(cloud.ClientCertAuth, model.ClientCertAuth)

	return etcdInstanceFlattenObject(ctx, EtcdInstanceSecuritySettingsAttrTypes(), model, diags)
}

// flattenEtcdInstanceAutoCompactionSettings converts the cloud auto compaction
// settings into the model object; an absent cloud object keeps the previous
// value.
func flattenEtcdInstanceAutoCompactionSettings(ctx context.Context, cloud *cetcdv20220325.EtcdAutoCompactionSettings, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		return prev
	}

	var model EtcdInstanceAutoCompactionSettingsModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &model, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return types.ObjectNull(EtcdInstanceAutoCompactionSettingsAttrTypes())
		}
	}

	model.AutoCompactionMode = fwHelper.StringValueOrPrev(cloud.AutoCompactionMode, model.AutoCompactionMode)
	model.AutoCompactionRetention = fwHelper.StringValueOrPrev(cloud.AutoCompactionRetention, model.AutoCompactionRetention)

	return etcdInstanceFlattenObject(ctx, EtcdInstanceAutoCompactionSettingsAttrTypes(), model, diags)
}

// flattenEtcdInstanceTagsOrPrev converts the cloud tag list into the model list;
// an empty cloud list keeps the previous configured value.
func flattenEtcdInstanceTagsOrPrev(ctx context.Context, cloud []*cetcdv20220325.Tag, prev types.List, diags *diag.Diagnostics) types.List {
	if len(cloud) == 0 {
		return prev
	}

	values := make([]EtcdInstanceTagModel, 0, len(cloud))
	for _, tag := range cloud {
		if tag == nil {
			continue
		}

		values = append(values, EtcdInstanceTagModel{
			Key:   fwHelper.StringPointerValueOrNull(tag.Key),
			Value: fwHelper.StringPointerValueOrNull(tag.Value),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: EtcdInstanceTagAttrTypes()}, values)
	diags.Append(listDiags...)

	return list
}

// etcdInstanceFlattenObject builds a nested object and normalizes an
// all-null object to null.
func etcdInstanceFlattenObject(ctx context.Context, attrTypes map[string]attr.Type, model interface{}, diags *diag.Diagnostics) types.Object {
	result, objectDiags := types.ObjectValueFrom(ctx, attrTypes, model)
	diags.Append(objectDiags...)
	if result.IsNull() || result.IsUnknown() {
		return result
	}

	for _, value := range result.Attributes() {
		if !value.IsNull() {
			return result
		}
	}

	return types.ObjectNull(attrTypes)
}

// applyEtcdInstanceReadBack merges the post-write read-back into the PLANNED
// model for Create and Update: a KNOWN planned value stays verbatim, an
// UNKNOWN planned value adopts the cloud value and is never left unknown.
func applyEtcdInstanceReadBack(ctx context.Context, m *EtcdInstanceResourceModel, item *etcdInstanceItem, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	if m.Description.IsUnknown() {
		m.Description = fwHelper.StringPointerValueOrNull(item.Description)
	}

	// size is Optional+Computed: an omitted size adopts the member count the
	// cloud reports, or stays null when the cloud reports no member.
	if m.Size.IsUnknown() {
		m.Size = types.Int64Null()
		if len(item.Members) > 0 {
			m.Size = types.Int64Value(int64(len(item.Members)))
		}
	}

	if m.DeletionProtection.IsUnknown() {
		m.DeletionProtection = fwHelper.BoolValueOrNull(item.DeletionProtection)
	}

	if m.Status.IsUnknown() {
		m.Status = fwHelper.StringPointerValueOrNull(item.Status)
	}

	if m.Version.IsUnknown() {
		m.Version = fwHelper.StringPointerValueOrNull(item.Version)
	}

	if m.Endpoint.IsUnknown() {
		m.Endpoint = fwHelper.StringPointerValueOrNull(item.Endpoint)
	}

	if m.Members.IsUnknown() {
		m.Members = flattenEtcdInstanceMembers(ctx, item.Members, types.ListNull(types.ObjectType{AttrTypes: EtcdInstanceMemberAttrTypes()}), diags)
	}

	if m.SubnetIds.IsUnknown() {
		m.SubnetIds = fwHelper.ListFromPointers[string](ctx, types.StringType, item.SubnetIds, diags)
	}

	if m.ServiceSubnetId.IsUnknown() {
		m.ServiceSubnetId = fwHelper.StringPointerValueOrNull(item.ServiceSubnetId)
	}

	if m.Cpu.IsUnknown() {
		m.Cpu = fwHelper.Int64ValueFromUint(item.Cpu)
	}

	if m.Mem.IsUnknown() {
		m.Mem = fwHelper.Int64ValueFromUint(item.Mem)
	}

	if m.StorageType.IsUnknown() {
		m.StorageType = fwHelper.StringPointerValueOrNull(item.StorageType)
	}

	if m.SecurityGroupIds.IsUnknown() {
		m.SecurityGroupIds = fwHelper.ListFromPointers[string](ctx, types.StringType, item.SecurityGroupIds, diags)
	}

	if m.Tags.IsUnknown() {
		m.Tags = flattenEtcdInstanceTagsOrPrev(ctx, item.Tags, types.ListNull(types.ObjectType{AttrTypes: EtcdInstanceTagAttrTypes()}), diags)
	}

	if m.ChargeType.IsUnknown() {
		m.ChargeType = fwHelper.StringPointerValueOrNull(item.ChargeType)
	}
}

// normalizeEtcdInstanceComputedUnknowns rewrites unknown computed attributes to
// null so the model can be persisted into state before the read-back fills
// them with the cloud-side values.
func normalizeEtcdInstanceComputedUnknowns(m *EtcdInstanceResourceModel) {
	if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}

	if m.Size.IsUnknown() {
		m.Size = types.Int64Null()
	}

	if m.DeletionProtection.IsUnknown() {
		m.DeletionProtection = types.BoolNull()
	}

	if m.Status.IsUnknown() {
		m.Status = types.StringNull()
	}

	if m.Version.IsUnknown() {
		m.Version = types.StringNull()
	}

	if m.Endpoint.IsUnknown() {
		m.Endpoint = types.StringNull()
	}

	if m.Members.IsUnknown() {
		m.Members = types.ListNull(types.ObjectType{AttrTypes: EtcdInstanceMemberAttrTypes()})
	}

	if m.Cpu.IsUnknown() {
		m.Cpu = types.Int64Null()
	}

	if m.Mem.IsUnknown() {
		m.Mem = types.Int64Null()
	}

	if m.ChargeType.IsUnknown() {
		m.ChargeType = types.StringNull()
	}
}

// etcdInstanceInt64Changed reports whether an Optional+Computed int64
// attribute really changed: an unknown plan value is not a change.
func etcdInstanceInt64Changed(plan, state types.Int64) bool {
	return !plan.IsUnknown() && !plan.Equal(state)
}

// etcdInstanceStringChanged reports whether a string attribute with an
// Optional+Computed shape really changed: an unknown plan value is not a
// change.
func etcdInstanceStringChanged(plan, state types.String) bool {
	return !plan.IsUnknown() && !plan.Equal(state)
}

// findEtcdInstance picks this resource's own item from a describe list.
func findEtcdInstance(etcds []*etcdInstanceItem, instanceId string) *etcdInstanceItem {
	for _, e := range etcds {
		if e != nil && e.InstanceId != nil && *e.InstanceId == instanceId {
			return e
		}
	}

	return nil
}

// flattenEtcdInstanceMembers converts the cloud member list into the model
// list. Members are Computed-only: nil -> null, empty -> empty list.
func flattenEtcdInstanceMembers(ctx context.Context, cloud []*cetcdv20220325.EtcdMember, prev types.List, diags *diag.Diagnostics) types.List {
	if len(cloud) == 0 {
		return types.ListNull(types.ObjectType{AttrTypes: EtcdInstanceMemberAttrTypes()})
	}

	values := make([]EtcdInstanceMemberModel, 0, len(cloud))
	for _, member := range cloud {
		if member == nil {
			continue
		}

		values = append(values, EtcdInstanceMemberModel{
			Name:    fwHelper.StringPointerValueOrNull(member.Name),
			Version: fwHelper.StringPointerValueOrNull(member.Version),
			Zone:    fwHelper.StringPointerValueOrNull(member.Zone),
			Status:  fwHelper.StringPointerValueOrNull(member.Status),
		})
	}

	list, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: EtcdInstanceMemberAttrTypes()}, values)
	diags.Append(listDiags...)

	return list
}

// EtcdInstanceAdvancedSettingsAttrTypes mirrors the advanced_settings object
// declared by the resource schema.
func EtcdInstanceAdvancedSettingsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"security_settings":        types.ObjectType{AttrTypes: EtcdInstanceSecuritySettingsAttrTypes()},
		"auto_compaction_settings": types.ObjectType{AttrTypes: EtcdInstanceAutoCompactionSettingsAttrTypes()},
		"monitor_settings":         types.ObjectType{AttrTypes: EtcdInstanceMonitorSettingsAttrTypes()},
		"backup_settings":          types.ObjectType{AttrTypes: EtcdInstanceBackupSettingsAttrTypes()},
		"custom_domains":           types.StringType,
		"custom_ips":               types.StringType,
	}
}

// EtcdInstanceSecuritySettingsAttrTypes mirrors the security_settings object
// declared by the resource schema.
func EtcdInstanceSecuritySettingsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"https":            types.BoolType,
		"client_cert_auth": types.BoolType,
	}
}

// EtcdInstanceAutoCompactionSettingsAttrTypes mirrors the
// auto_compaction_settings object declared by the resource schema.
func EtcdInstanceAutoCompactionSettingsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"auto_compaction_mode":      types.StringType,
		"auto_compaction_retention": types.StringType,
	}
}

// EtcdInstanceMonitorSettingsAttrTypes mirrors the monitor_settings object
// declared by the resource schema.
func EtcdInstanceMonitorSettingsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"prometheus_creation_param":      types.ObjectType{AttrTypes: EtcdInstancePrometheusCreationParamAttrTypes()},
		"existed_prometheus_instance_id": types.StringType,
	}
}

// EtcdInstancePrometheusCreationParamAttrTypes mirrors the
// prometheus_creation_param object declared by the resource schema.
func EtcdInstancePrometheusCreationParamAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"subnet_id":         types.StringType,
		"data_retention":    types.Int64Type,
		"grafana_user_name": types.StringType,
		"grafana_password":  types.StringType,
	}
}

// EtcdInstanceBackupSettingsAttrTypes mirrors the backup_settings object
// declared by the resource schema.
func EtcdInstanceBackupSettingsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"backup_interval":  types.Int64Type,
		"max_backup_count": types.Int64Type,
		"user":             types.StringType,
		"password":         types.StringType,
		"cos_bucket_name":  types.StringType,
	}
}

// EtcdInstanceTagAttrTypes mirrors one tags element declared by the resource
// schema.
func EtcdInstanceTagAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
	}
}

// EtcdInstanceMemberAttrTypes mirrors one members element declared by the
// resource schema.
func EtcdInstanceMemberAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":    types.StringType,
		"version": types.StringType,
		"zone":    types.StringType,
		"status":  types.StringType,
	}
}

// EtcdInstanceChargePrepaidAttrTypes mirrors the charge_prepaid object
// declared by the resource schema (the prepaid_config object shares the same
// shape).
func EtcdInstanceChargePrepaidAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"period":     types.Int64Type,
		"renew_flag": types.StringType,
	}
}
