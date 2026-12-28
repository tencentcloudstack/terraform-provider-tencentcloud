package cetcd

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	resourcetimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/fw"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// Compile-time interface assertions. Only assert the extension interfaces;
// the base resource.Resource interface is checked implicitly by the factory
// return value.
var (
	_ resource.ResourceWithConfigure   = &EtcdInstanceResource{}
	_ resource.ResourceWithImportState = &EtcdInstanceResource{}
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

// EtcdInstanceResourceModel maps the schema attributes; each attribute
// appears exactly once, in schema order, with the `timeouts` block after `id`.
type EtcdInstanceResourceModel struct {
	Id          types.String           `tfsdk:"id"`
	Timeouts    resourcetimeouts.Value `tfsdk:"timeouts"`
	Name        types.String           `tfsdk:"name"`
	Description types.String           `tfsdk:"description"`
	VpcId       types.String           `tfsdk:"vpc_id"`
	// ServiceSubnetId is the subnet holding the ip addresses used to access
	// the instance (API field ServiceSubnetId).
	ServiceSubnetId        types.String `tfsdk:"service_subnet_id"`
	SubnetIds              types.List   `tfsdk:"subnet_ids"`
	EtcdVersion            types.String `tfsdk:"etcd_version"`
	Size                   types.Int64  `tfsdk:"size"`
	Cpu                    types.Int64  `tfsdk:"cpu"`
	Mem                    types.Int64  `tfsdk:"mem"`
	StorageType            types.String `tfsdk:"storage_type"`
	DiskSize               types.Int64  `tfsdk:"disk_size"`
	ChargePrepaid          types.Object `tfsdk:"charge_prepaid"`
	ChargeType             types.String `tfsdk:"charge_type"`
	SecurityGroupIds       types.Set    `tfsdk:"security_group_ids"`
	Tags                   types.Set    `tfsdk:"tags"`
	DeletionProtection     types.Bool   `tfsdk:"deletion_protection"`
	AdvancedSettings       types.Object `tfsdk:"advanced_settings"`
	AutoCompactionSettings types.Object `tfsdk:"auto_compaction_settings"`
	MonitorSettings        types.Object `tfsdk:"monitor_settings"`
	// EnableAuth, EnableDeleteCos and Password are only accepted by
	// ModifyEtcdAttribute and are never returned by DescribeEtcdInstances.
	EnableAuth      types.Bool   `tfsdk:"enable_auth"`
	EnableDeleteCos types.Bool   `tfsdk:"enable_delete_cos"`
	Password        types.String `tfsdk:"password"`

	// Read-only fields returned by DescribeEtcdInstances.
	Status   types.String `tfsdk:"status"`
	Endpoint types.String `tfsdk:"endpoint"`
	Members  types.List   `tfsdk:"members"`
}

// etcdChargePrepaidModel mirrors the charge_prepaid nested attribute.
type etcdChargePrepaidModel struct {
	Period    types.Int64  `tfsdk:"period"`
	RenewFlag types.String `tfsdk:"renew_flag"`
}

// etcdTagModel mirrors one element of the tags nested set.
type etcdTagModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

// etcdAutoCompactionSettingsModel mirrors the auto_compaction_settings nested attribute.
type etcdAutoCompactionSettingsModel struct {
	AutoCompactionMode      types.String `tfsdk:"auto_compaction_mode"`
	AutoCompactionRetention types.String `tfsdk:"auto_compaction_retention"`
}

// etcdPrometheusCreationParamModel mirrors the prometheus_creation_param nested attribute.
type etcdPrometheusCreationParamModel struct {
	SubnetId        types.String `tfsdk:"subnet_id"`
	DataRetention   types.Int64  `tfsdk:"data_retention"`
	GrafanaUserName types.String `tfsdk:"grafana_user_name"`
	GrafanaPassword types.String `tfsdk:"grafana_password"`
}

// etcdMonitorSettingsModel mirrors the monitor_settings nested attribute.
type etcdMonitorSettingsModel struct {
	PrometheusCreationParam     types.Object `tfsdk:"prometheus_creation_param"`
	ExistedPrometheusInstanceId types.String `tfsdk:"existed_prometheus_instance_id"`
}

// etcdSecuritySettingsModel mirrors the security_settings nested attribute.
type etcdSecuritySettingsModel struct {
	Https          types.Bool `tfsdk:"https"`
	ClientCertAuth types.Bool `tfsdk:"client_cert_auth"`
}

// etcdBackupSettingsModel mirrors the backup_settings nested attribute.
type etcdBackupSettingsModel struct {
	BackupInterval types.Int64  `tfsdk:"backup_interval"`
	MaxBackupCount types.Int64  `tfsdk:"max_backup_count"`
	User           types.String `tfsdk:"user"`
	Password       types.String `tfsdk:"password"`
	CosBucketName  types.String `tfsdk:"cos_bucket_name"`
}

// etcdAdvancedSettingsModel mirrors the advanced_settings nested attribute.
type etcdAdvancedSettingsModel struct {
	SecuritySettings types.Object `tfsdk:"security_settings"`
	BackupSettings   types.Object `tfsdk:"backup_settings"`
	CustomDomains    types.String `tfsdk:"custom_domains"`
	CustomIPs        types.String `tfsdk:"custom_ips"`
}

func (r *EtcdInstanceResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "tencentcloud_cetcd_etcd_instance"
}

func (r *EtcdInstanceResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a resource to manage a Cloud Native etcd (CETCD) instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Name of the etcd instance.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Description of the etcd cluster.",
			},
			"vpc_id": schema.StringAttribute{
				Required:    true,
				Description: "VPC that the etcd instance belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"service_subnet_id": schema.StringAttribute{
				Required:    true,
				Description: "Subnet where the ip addresses used to access the etcd instance are located.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"subnet_ids": schema.ListAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "Deployment subnets of the etcd instance.",
			},
			"etcd_version": schema.StringAttribute{
				Required:    true,
				Description: "etcd version.",
			},
			"size": schema.Int64Attribute{
				Required:    true,
				Description: "Number of etcd nodes. Valid values: 1, 3, 5.",
			},
			"cpu": schema.Int64Attribute{
				Optional:    true,
				Description: "Node CPU.",
			},
			"mem": schema.Int64Attribute{
				Optional:    true,
				Description: "Node memory.",
			},
			"storage_type": schema.StringAttribute{
				Optional:    true,
				Description: "Node storage type.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"disk_size": schema.Int64Attribute{
				Optional:    true,
				Description: "Storage size in GB.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"charge_prepaid": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Prepaid configuration.",
				Attributes: map[string]schema.Attribute{
					"period": schema.Int64Attribute{
						Required:    true,
						Description: "Prepaid purchase period in months.",
					},
					"renew_flag": schema.StringAttribute{
						Required:    true,
						Description: "Auto-renewal setting of the prepaid instance. NOTIFY_AND_MANUAL_RENEW: the default status (not set by the user, i.e. the initial status). NOTIFY_AND_AUTO_RENEW: auto-renewal. DISABLE_NOTIFY_AND_MANUAL_RENEW: explicitly no auto-renewal (set by the user).",
					},
				},
			},
			"charge_type": schema.StringAttribute{
				Optional:    true,
				Description: "Charge type. PREPAID: prepaid. POSTPAID_BY_HOUR: postpaid by hour.",
			},
			"security_group_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Security groups bound to the instance.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
			"tags": schema.SetNestedAttribute{
				Optional:    true,
				Description: "Tencent Cloud tags.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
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
			"deletion_protection": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Deletion protection. true: deletion protection is enabled; false: deletion protection is disabled.",
			},
			"advanced_settings": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Advanced settings.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.RequiresReplace(),
				},
				Attributes: map[string]schema.Attribute{
					"security_settings": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Security related settings.",
						Attributes: map[string]schema.Attribute{
							"https": schema.BoolAttribute{
								Optional:    true,
								Description: "Whether to enable https. Note: this field may return null, indicating that no valid value can be obtained.",
							},
							"client_cert_auth": schema.BoolAttribute{
								Optional:    true,
								Description: "Whether to enable client certificate authentication. Note: this field may return null, indicating that no valid value can be obtained.",
							},
						},
					},
					"backup_settings": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Backup related settings.",
						Attributes: map[string]schema.Attribute{
							"backup_interval": schema.Int64Attribute{
								Optional:    true,
								Description: "Backup interval in seconds. Note: this field may return null, indicating that no valid value can be obtained.",
							},
							"max_backup_count": schema.Int64Attribute{
								Optional:    true,
								Description: "Maximum number of backups. Note: this field may return null, indicating that no valid value can be obtained.",
							},
							"user": schema.StringAttribute{
								Optional:    true,
								Description: "User name. Note: this field may return null, indicating that no valid value can be obtained.",
							},
							"password": schema.StringAttribute{
								Optional:    true,
								Sensitive:   true,
								Description: "Password. Note: this field may return null, indicating that no valid value can be obtained.",
							},
							"cos_bucket_name": schema.StringAttribute{
								Optional:    true,
								Description: "COS bucket name. Note: this field may return null, indicating that no valid value can be obtained.",
							},
						},
					},
					"custom_domains": schema.StringAttribute{
						Optional:    true,
						Description: "Custom domain names.",
					},
					"custom_ips": schema.StringAttribute{
						Optional:    true,
						Description: "Custom ip addresses.",
					},
				},
			},
			"auto_compaction_settings": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Auto compaction settings.",
				Attributes: map[string]schema.Attribute{
					"auto_compaction_mode": schema.StringAttribute{
						Required:    true,
						Description: "Auto compaction mode. Note: this field may return null, indicating that no valid value can be obtained.",
					},
					"auto_compaction_retention": schema.StringAttribute{
						Required:    true,
						Description: "Auto compaction retention time / revision count. Note: this field may return null, indicating that no valid value can be obtained.",
					},
				},
			},
			"monitor_settings": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Monitoring settings.",
				Attributes: map[string]schema.Attribute{
					"prometheus_creation_param": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "Parameters for creating a Prometheus instance.",
						Attributes: map[string]schema.Attribute{
							"subnet_id": schema.StringAttribute{
								Required:    true,
								Description: "Subnet ID.",
							},
							"data_retention": schema.Int64Attribute{
								Required:    true,
								Description: "Data retention period. Only days are supported, 12d means 12 days.",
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
						Description: "Prometheus instance ID.",
					},
				},
			},
			"enable_auth": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to synchronize the auth status.",
			},
			"enable_delete_cos": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to delete the COS data associated with the cluster.",
			},
			"password": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Password of the root account.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Instance status.",
			},
			"endpoint": schema.StringAttribute{
				Computed:    true,
				Description: "Access address. Note: this field may return null, indicating that no valid value can be obtained.",
			},
			"members": schema.ListNestedAttribute{
				Computed:    true,
				Description: "etcd member information. Note: this field may return null, indicating that no valid value can be obtained.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":    schema.StringAttribute{Computed: true, Description: "Node name."},
						"version": schema.StringAttribute{Computed: true, Description: "Current version of the node."},
						"zone":    schema.StringAttribute{Computed: true, Description: "Availability zone of the node."},
						"status":  schema.StringAttribute{Computed: true, Description: "Node status."},
					},
				},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": etcdInstanceTimeoutsBlock(ctx),
		},
	}
}

// defaultEtcdInstanceAsyncTimeout is the built-in maximum duration to wait for
// an asynchronous etcd instance task when the user does not override it
// through the `timeouts` block.
const defaultEtcdInstanceAsyncTimeout = 30 * time.Minute

// etcdInstanceTimeoutsBlock builds the `timeouts` block from the official
// terraform-plugin-framework-timeouts module. That module leaves the block
// itself undescribed, so the block description is restored here.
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

	// Persist the identity before waiting so a partial failure still leaves a
	// destroyable resource in state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := service.WaitEtcdInstanceReady(ctx, instanceId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for etcd instance creation",
			fmt.Sprintf("etcd instance creation wait failed: %v", err),
		)

		return
	}

	// password / enable_auth / enable_delete_cos are only accepted by
	// ModifyEtcdAttribute (not by CreateEtcdInstance): when they are configured
	// at creation, the modify API is applied once right after the create so the
	// configured values reach the cloud.
	if !plan.Password.IsNull() || !plan.EnableAuth.IsNull() || !plan.EnableDeleteCos.IsNull() {
		modifyEtcdAttributeRequest := cetcdv20220325.NewModifyEtcdAttributeRequest()
		modifyEtcdAttributeRequest.InstanceId = fwHelper.String(instanceId)
		modifyEtcdAttributeRequest.Password = fwHelper.StringPointerFromValue(plan.Password)
		modifyEtcdAttributeRequest.EnableAuth = fwHelper.BoolPointerFromValue(plan.EnableAuth)
		modifyEtcdAttributeRequest.EnableDeleteCos = fwHelper.BoolPointerFromValue(plan.EnableDeleteCos)

		if err := service.ModifyEtcdAttribute(ctx, modifyEtcdAttributeRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error applying etcd instance attributes after create",
				fmt.Sprintf("ModifyEtcdAttribute failed: %v", err),
			)

			return
		}

		if err := service.WaitEtcdInstanceReady(ctx, instanceId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for etcd instance attributes after create",
				fmt.Sprintf("etcd instance attribute wait failed: %v", err),
			)

			return
		}
	}

	item, err := describeEtcdInstanceById(ctx, service, instanceId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading etcd instance after create", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"etcd instance not readable after create",
			fmt.Sprintf("instance %s was created but cannot be read back", instanceId),
		)

		return
	}

	applyEtcdInstanceReadBack(&planned, item)
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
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

	item, err := describeEtcdInstanceById(ctx, service, instanceId)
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

	refreshEtcdInstanceModel(&state, item)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update handles in-place modifications. Each write API is called only when an
// attribute it is responsible for changed; the read-back runs either way.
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

	// The timeout is resolved BEFORE the first write API, so a malformed
	// duration fails the apply without any cloud-side effect.
	timeout, timeoutDiags := plan.Timeouts.Update(ctx, defaultEtcdInstanceAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// ModifyEtcdAttribute: name / description / subnet_ids / password /
	// enable_auth / enable_delete_cos.
	if etcdInstanceAttributeChanged(&plan, &state) {
		modifyEtcdAttributeRequest := cetcdv20220325.NewModifyEtcdAttributeRequest()
		modifyEtcdAttributeRequest.InstanceId = fwHelper.String(instanceId)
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
				"Error updating etcd instance",
				fmt.Sprintf("ModifyEtcdAttribute failed: %v", err),
			)

			return
		}

		if err := service.WaitEtcdInstanceReady(ctx, instanceId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for etcd instance attribute change",
				fmt.Sprintf("etcd instance attribute change wait failed: %v", err),
			)

			return
		}
	}

	// UpgradeEtcdInstance: etcd_version.
	if !plan.EtcdVersion.Equal(state.EtcdVersion) {
		upgradeEtcdInstanceRequest := cetcdv20220325.NewUpgradeEtcdInstanceRequest()
		upgradeEtcdInstanceRequest.InstanceId = fwHelper.String(instanceId)
		upgradeEtcdInstanceRequest.EtcdVersion = fwHelper.StringPointerFromValue(plan.EtcdVersion)

		if err := service.UpgradeEtcdInstance(ctx, upgradeEtcdInstanceRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error upgrading etcd instance",
				fmt.Sprintf("UpgradeEtcdInstance failed: %v", err),
			)

			return
		}

		if err := service.WaitEtcdInstanceReady(ctx, instanceId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for etcd instance upgrade",
				fmt.Sprintf("etcd instance upgrade wait failed: %v", err),
			)

			return
		}
	}

	// ResizeEtcdInstance: size.
	if !plan.Size.Equal(state.Size) {
		resizeEtcdInstanceRequest := cetcdv20220325.NewResizeEtcdInstanceRequest()
		resizeEtcdInstanceRequest.InstanceId = fwHelper.String(instanceId)
		resizeEtcdInstanceRequest.Size = fwHelper.Uint64PointerFromValue(plan.Size)

		if err := service.ResizeEtcdInstance(ctx, resizeEtcdInstanceRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error resizing etcd instance",
				fmt.Sprintf("ResizeEtcdInstance failed: %v", err),
			)

			return
		}

		if err := service.WaitEtcdInstanceReady(ctx, instanceId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for etcd instance resize",
				fmt.Sprintf("etcd instance resize wait failed: %v", err),
			)

			return
		}
	}

	// EnableEtcdInstanceDeletionProtection / DisableEtcdInstanceDeletionProtection:
	// deletion_protection. An unknown planned value (config omitted) is not a
	// change.
	if !plan.DeletionProtection.IsUnknown() && !plan.DeletionProtection.Equal(state.DeletionProtection) {
		if plan.DeletionProtection.ValueBool() {
			enableEtcdInstanceDeletionProtectionRequest := cetcdv20220325.NewEnableEtcdInstanceDeletionProtectionRequest()
			enableEtcdInstanceDeletionProtectionRequest.InstanceId = fwHelper.String(instanceId)

			if err := service.EnableEtcdInstanceDeletionProtection(ctx, enableEtcdInstanceDeletionProtectionRequest); err != nil {
				resp.Diagnostics.AddError(
					"Error enabling etcd instance deletion protection",
					fmt.Sprintf("EnableEtcdInstanceDeletionProtection failed: %v", err),
				)

				return
			}
		} else {
			disableEtcdInstanceDeletionProtectionRequest := cetcdv20220325.NewDisableEtcdInstanceDeletionProtectionRequest()
			disableEtcdInstanceDeletionProtectionRequest.InstanceId = fwHelper.String(instanceId)

			if err := service.DisableEtcdInstanceDeletionProtection(ctx, disableEtcdInstanceDeletionProtectionRequest); err != nil {
				resp.Diagnostics.AddError(
					"Error disabling etcd instance deletion protection",
					fmt.Sprintf("DisableEtcdInstanceDeletionProtection failed: %v", err),
				)

				return
			}
		}

		if err := service.WaitEtcdInstanceReady(ctx, instanceId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for etcd instance deletion protection change",
				fmt.Sprintf("etcd instance deletion protection change wait failed: %v", err),
			)

			return
		}
	}

	// ModifyEtcdConfiguration: auto_compaction_settings / monitor_settings /
	// charge_type / cpu / mem / charge_prepaid.
	if etcdInstanceConfigurationChanged(&plan, &state) {
		modifyEtcdConfigurationRequest := cetcdv20220325.NewModifyEtcdConfigurationRequest()
		modifyEtcdConfigurationRequest.InstanceId = fwHelper.String(instanceId)
		modifyEtcdConfigurationRequest.AutoCompactionSettings = expandEtcdAutoCompactionSettings(ctx, plan.AutoCompactionSettings, &resp.Diagnostics)
		modifyEtcdConfigurationRequest.MonitorSettings = expandEtcdMonitorSettings(ctx, plan.MonitorSettings, &resp.Diagnostics)
		modifyEtcdConfigurationRequest.ChargeType = fwHelper.StringPointerFromValue(plan.ChargeType)
		if !plan.Cpu.IsNull() || !plan.Mem.IsNull() {
			modifyEtcdConfigurationRequest.InstanceConfig = &cetcdv20220325.InstanceConfig{
				Cpu: fwHelper.Uint64PointerFromValue(plan.Cpu),
				Mem: fwHelper.Uint64PointerFromValue(plan.Mem),
				// Size is Required on the API side; the planned value is the
				// authoritative cluster size, kept in sync by ResizeEtcdInstance.
				Size: fwHelper.Uint64PointerFromValue(plan.Size),
			}
		}
		modifyEtcdConfigurationRequest.PrepaidConfig = expandEtcdChargePrepaid(ctx, plan.ChargePrepaid, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		if err := service.ModifyEtcdConfiguration(ctx, modifyEtcdConfigurationRequest); err != nil {
			resp.Diagnostics.AddError(
				"Error updating etcd instance configuration",
				fmt.Sprintf("ModifyEtcdConfiguration failed: %v", err),
			)

			return
		}

		if err := service.WaitEtcdInstanceReady(ctx, instanceId, timeout); err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for etcd instance configuration change",
				fmt.Sprintf("etcd instance configuration change wait failed: %v", err),
			)

			return
		}
	}

	item, err := describeEtcdInstanceById(ctx, service, instanceId)
	if err != nil {
		resp.Diagnostics.AddError("Error reading etcd instance after update", err.Error())
		return
	}

	if item == nil {
		resp.Diagnostics.AddError(
			"etcd instance not readable after update",
			fmt.Sprintf("instance %s was updated but cannot be read back", instanceId),
		)

		return
	}

	plan.Id = state.Id
	applyEtcdInstanceReadBack(&plan, item)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete handles resource deletion. Deletion protection is turned off first
// (the cloud refuses to delete a protected instance), then the instance is
// deleted and the deletion is polled until the instance disappears.
func (r *EtcdInstanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state EtcdInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := state.Id.ValueString()

	service := NewCetcdService(r.Client())

	timeout, timeoutDiags := state.Timeouts.Delete(ctx, defaultEtcdInstanceAsyncTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Deletion protection is disabled first (synchronous API, no wait).
	disableEtcdInstanceDeletionProtectionRequest := cetcdv20220325.NewDisableEtcdInstanceDeletionProtectionRequest()
	disableEtcdInstanceDeletionProtectionRequest.InstanceId = fwHelper.String(instanceId)

	if err := service.DisableEtcdInstanceDeletionProtection(ctx, disableEtcdInstanceDeletionProtectionRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error disabling etcd instance deletion protection",
			fmt.Sprintf("DisableEtcdInstanceDeletionProtection failed: %v", err),
		)

		return
	}

	deleteEtcdInstanceRequest := cetcdv20220325.NewDeleteEtcdInstanceRequest()
	deleteEtcdInstanceRequest.InstanceId = fwHelper.String(instanceId)

	if err := service.DeleteEtcdInstance(ctx, deleteEtcdInstanceRequest); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting etcd instance",
			fmt.Sprintf("DeleteEtcdInstance failed: %v", err),
		)

		return
	}

	if err := service.WaitEtcdInstanceDestroyed(ctx, instanceId, timeout); err != nil {
		resp.Diagnostics.AddError(
			"Error waiting for etcd instance deletion",
			fmt.Sprintf("etcd instance deletion wait failed: %v", err),
		)

		return
	}
}

// describeEtcdInstanceById reads the instance by id through the shared
// DescribeEtcdInstances service method and picks this resource's own item
// from the returned list. A nil item means the instance is not found.
func describeEtcdInstanceById(ctx context.Context, service CetcdService, instanceId string) (*cetcdv20220325.Etcd, error) {
	describeEtcdInstancesRequest := cetcdv20220325.NewDescribeEtcdInstancesRequest()
	describeEtcdInstancesRequest.InstanceIds = []*string{fwHelper.String(instanceId)}

	etcds, err := service.DescribeEtcdInstances(ctx, describeEtcdInstancesRequest)
	if err != nil {
		return nil, err
	}

	return findEtcdInstance(etcds, instanceId), nil
}

// findEtcdInstance picks this resource's own item from a describe list.
func findEtcdInstance(etcds []*cetcdv20220325.Etcd, instanceId string) *cetcdv20220325.Etcd {
	for _, etcd := range etcds {
		if etcd.InstanceId != nil && *etcd.InstanceId == instanceId {
			return etcd
		}
	}

	return nil
}

// expandEtcdInstanceCreateRequest fills the CreateEtcdInstance request from the
// planned model. Configured fields are passed through as configured; null or
// unknown values yield nil ("do not send this field").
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
	request.DiskSize = fwHelper.Uint64PointerFromValue(plan.DiskSize)
	request.ChargeType = fwHelper.StringPointerFromValue(plan.ChargeType)
	request.ChargePrepaid = expandEtcdChargePrepaid(ctx, plan.ChargePrepaid, diags)
	request.SecurityGroupIds = fwHelper.PointersFromSet[string](ctx, plan.SecurityGroupIds, diags)
	request.Tags = expandEtcdTags(ctx, plan.Tags, diags)
	request.DeletionProtection = fwHelper.BoolPointerFromValue(plan.DeletionProtection)
	request.AdvancedSettings = expandEtcdAdvancedSettings(ctx, plan, diags)
	if diags.HasError() {
		return
	}
}

// expandEtcdChargePrepaid expands the charge_prepaid nested attribute.
func expandEtcdChargePrepaid(ctx context.Context, v types.Object, diags *diag.Diagnostics) *cetcdv20220325.ChargePrepaidConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var m etcdChargePrepaidModel
	diags.Append(v.As(ctx, &m, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cetcdv20220325.ChargePrepaidConfig{
		Period:    fwHelper.Int64PointerFromValue(m.Period),
		RenewFlag: fwHelper.StringPointerFromValue(m.RenewFlag),
	}
}

// expandEtcdTags expands the tags nested set.
func expandEtcdTags(ctx context.Context, v types.Set, diags *diag.Diagnostics) []*cetcdv20220325.Tag {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []etcdTagModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	tags := make([]*cetcdv20220325.Tag, 0, len(models))
	for _, m := range models {
		tags = append(tags, &cetcdv20220325.Tag{
			Key:   fwHelper.StringPointerFromValue(m.Key),
			Value: fwHelper.StringPointerFromValue(m.Value),
		})
	}

	return tags
}

// expandEtcdAutoCompactionSettings expands the auto_compaction_settings nested attribute.
func expandEtcdAutoCompactionSettings(ctx context.Context, v types.Object, diags *diag.Diagnostics) *cetcdv20220325.EtcdAutoCompactionSettings {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var m etcdAutoCompactionSettingsModel
	diags.Append(v.As(ctx, &m, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	return &cetcdv20220325.EtcdAutoCompactionSettings{
		AutoCompactionMode:      fwHelper.StringPointerFromValue(m.AutoCompactionMode),
		AutoCompactionRetention: fwHelper.StringPointerFromValue(m.AutoCompactionRetention),
	}
}

// expandEtcdMonitorSettings expands the monitor_settings nested attribute.
func expandEtcdMonitorSettings(ctx context.Context, v types.Object, diags *diag.Diagnostics) *cetcdv20220325.EtcdMonitorSettings {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var m etcdMonitorSettingsModel
	diags.Append(v.As(ctx, &m, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	settings := &cetcdv20220325.EtcdMonitorSettings{
		ExistedPrometheusInstanceId: fwHelper.StringPointerFromValue(m.ExistedPrometheusInstanceId),
	}

	if !m.PrometheusCreationParam.IsNull() && !m.PrometheusCreationParam.IsUnknown() {
		var p etcdPrometheusCreationParamModel
		diags.Append(m.PrometheusCreationParam.As(ctx, &p, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return nil
		}

		settings.PrometheusCreationParam = &cetcdv20220325.PrometheusCreationParam{
			SubnetId:        fwHelper.StringPointerFromValue(p.SubnetId),
			DataRetention:   fwHelper.Int64PointerFromValue(p.DataRetention),
			GrafanaUserName: fwHelper.StringPointerFromValue(p.GrafanaUserName),
			GrafanaPassword: fwHelper.StringPointerFromValue(p.GrafanaPassword),
		}
	}

	return settings
}

// expandEtcdAdvancedSettings expands the advanced_settings nested attribute
// (security / backup / custom settings, only accepted at creation time) and
// carries auto_compaction_settings / monitor_settings, which the create API
// accepts under AdvancedSettings and ModifyEtcdConfiguration accepts on its own.
func expandEtcdAdvancedSettings(ctx context.Context, plan *EtcdInstanceResourceModel, diags *diag.Diagnostics) *cetcdv20220325.EtcdAdvancedSettings {
	v := plan.AdvancedSettings
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var target etcdAdvancedSettingsModel
	diags.Append(v.As(ctx, &target, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}

	settings := &cetcdv20220325.EtcdAdvancedSettings{
		CustomDomains: fwHelper.StringPointerFromValue(target.CustomDomains),
		CustomIPs:     fwHelper.StringPointerFromValue(target.CustomIPs),
	}

	if !target.SecuritySettings.IsNull() && !target.SecuritySettings.IsUnknown() {
		var s etcdSecuritySettingsModel
		diags.Append(target.SecuritySettings.As(ctx, &s, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return nil
		}

		settings.SecuritySettings = &cetcdv20220325.EtcdSecuritySettings{
			Https:          fwHelper.BoolPointerFromValue(s.Https),
			ClientCertAuth: fwHelper.BoolPointerFromValue(s.ClientCertAuth),
		}
	}

	if !target.BackupSettings.IsNull() && !target.BackupSettings.IsUnknown() {
		var b etcdBackupSettingsModel
		diags.Append(target.BackupSettings.As(ctx, &b, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return nil
		}

		settings.BackupSettings = &cetcdv20220325.EtcdBackupSettings{
			BackupInterval: fwHelper.Int64PointerFromValue(b.BackupInterval),
			MaxBackupCount: fwHelper.Int64PointerFromValue(b.MaxBackupCount),
			User:           fwHelper.StringPointerFromValue(b.User),
			Password:       fwHelper.StringPointerFromValue(b.Password),
			CosBucketName:  fwHelper.StringPointerFromValue(b.CosBucketName),
		}
	}

	settings.AutoCompactionSettings = expandEtcdAutoCompactionSettings(ctx, plan.AutoCompactionSettings, diags)
	settings.MonitorSettings = expandEtcdMonitorSettings(ctx, plan.MonitorSettings, diags)

	return settings
}

// refreshEtcdInstanceModel copies the cloud-owned fields into the model for
// READ (refresh / import): the cloud truth is recorded, drift becomes visible.
// It is never called from the apply path (see applyEtcdInstanceReadBack).
func refreshEtcdInstanceModel(m *EtcdInstanceResourceModel, item *cetcdv20220325.Etcd) {
	if item == nil {
		return
	}

	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.Description = fwHelper.StringValueOrPrev(item.Description, m.Description)
	m.VpcId = fwHelper.StringValueOrPrev(item.VpcId, m.VpcId)
	m.EtcdVersion = fwHelper.StringValueOrPrev(item.Version, m.EtcdVersion)
	m.DeletionProtection = fwHelper.BoolValueOrPrev(item.DeletionProtection, m.DeletionProtection)

	m.Status = fwHelper.StringPointerValueOrNull(item.Status)
	m.Endpoint = fwHelper.StringPointerValueOrNull(item.Endpoint)

	m.Members = flattenEtcdMembers(item.Members)
}

// flattenEtcdMembers converts the member list of the describe response into
// the read-only members list value.
func flattenEtcdMembers(members []*cetcdv20220325.EtcdMember) types.List {
	if len(members) < 1 {
		return types.ListNull(types.ObjectType{AttrTypes: etcdMemberAttrTypes()})
	}

	values := make([]attr.Value, 0, len(members))
	for _, member := range members {
		values = append(values, types.ObjectValueMust(etcdMemberAttrTypes(), map[string]attr.Value{
			"name":    fwHelper.StringPointerValueOrNull(member.Name),
			"version": fwHelper.StringPointerValueOrNull(member.Version),
			"zone":    fwHelper.StringPointerValueOrNull(member.Zone),
			"status":  fwHelper.StringPointerValueOrNull(member.Status),
		}))
	}

	return types.ListValueMust(types.ObjectType{AttrTypes: etcdMemberAttrTypes()}, values)
}

// etcdMemberAttrTypes returns the attribute types of one members element.
func etcdMemberAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":    types.StringType,
		"version": types.StringType,
		"zone":    types.StringType,
		"status":  types.StringType,
	}
}

// applyEtcdInstanceReadBack merges the post-write read-back into the PLANNED
// model for Create and Update: a KNOWN planned value stays verbatim, an
// UNKNOWN planned value adopts the cloud value (and never stays unknown).
func applyEtcdInstanceReadBack(m *EtcdInstanceResourceModel, item *cetcdv20220325.Etcd) {
	if item == nil {
		return
	}

	if m.Name.IsUnknown() {
		m.Name = fwHelper.StringPointerValueOrNull(item.Name)
	}

	if m.Description.IsUnknown() {
		m.Description = fwHelper.StringPointerValueOrNull(item.Description)
	}

	if m.DeletionProtection.IsUnknown() {
		m.DeletionProtection = fwHelper.BoolValueOrNull(item.DeletionProtection)
	}

	if m.Status.IsUnknown() {
		m.Status = fwHelper.StringPointerValueOrNull(item.Status)
	}

	if m.Endpoint.IsUnknown() {
		m.Endpoint = fwHelper.StringPointerValueOrNull(item.Endpoint)
	}

	if m.Members.IsUnknown() {
		m.Members = flattenEtcdMembers(item.Members)
	}
}

// normalizeEtcdInstanceComputedUnknowns rewrites unknown computed attributes to
// null so the model can be persisted into state before the read-back fills
// them with the cloud-side values.
func normalizeEtcdInstanceComputedUnknowns(m *EtcdInstanceResourceModel) {
	if m.Name.IsUnknown() {
		m.Name = types.StringNull()
	}

	if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}

	if m.DeletionProtection.IsUnknown() {
		m.DeletionProtection = types.BoolNull()
	}

	if m.Status.IsUnknown() {
		m.Status = types.StringNull()
	}

	if m.Endpoint.IsUnknown() {
		m.Endpoint = types.StringNull()
	}

	if m.Members.IsUnknown() {
		m.Members = types.ListNull(types.ObjectType{AttrTypes: etcdMemberAttrTypes()})
	}
}

// etcdInstanceAttributeChanged reports whether any attribute covered by
// ModifyEtcdAttribute differs between plan and state. An unknown planned value
// is not a change.
func etcdInstanceAttributeChanged(plan, state *EtcdInstanceResourceModel) bool {
	if !plan.Name.IsUnknown() && !plan.Name.Equal(state.Name) {
		return true
	}

	if !plan.Description.IsUnknown() && !plan.Description.Equal(state.Description) {
		return true
	}

	if !plan.SubnetIds.IsUnknown() && !plan.SubnetIds.Equal(state.SubnetIds) {
		return true
	}

	if !plan.Password.IsUnknown() && !plan.Password.Equal(state.Password) {
		return true
	}

	if !plan.EnableAuth.IsUnknown() && !plan.EnableAuth.Equal(state.EnableAuth) {
		return true
	}

	if !plan.EnableDeleteCos.IsUnknown() && !plan.EnableDeleteCos.Equal(state.EnableDeleteCos) {
		return true
	}

	return false
}

// etcdInstanceConfigurationChanged reports whether any attribute covered by
// ModifyEtcdConfiguration differs between plan and state. An unknown planned
// value is not a change.
func etcdInstanceConfigurationChanged(plan, state *EtcdInstanceResourceModel) bool {
	if !plan.AutoCompactionSettings.IsUnknown() && !plan.AutoCompactionSettings.Equal(state.AutoCompactionSettings) {
		return true
	}

	if !plan.MonitorSettings.IsUnknown() && !plan.MonitorSettings.Equal(state.MonitorSettings) {
		return true
	}

	if !plan.ChargeType.IsUnknown() && !plan.ChargeType.Equal(state.ChargeType) {
		return true
	}

	if !plan.Cpu.IsUnknown() && !plan.Cpu.Equal(state.Cpu) {
		return true
	}

	if !plan.Mem.IsUnknown() && !plan.Mem.Equal(state.Mem) {
		return true
	}

	if !plan.ChargePrepaid.IsUnknown() && !plan.ChargePrepaid.Equal(state.ChargePrepaid) {
		return true
	}

	return false
}
