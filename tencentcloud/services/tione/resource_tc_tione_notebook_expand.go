package tione

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
)

// expandTioneNotebookResourceConf converts the ResourceConf model into the SDK
// object.
func expandTioneNotebookResourceConf(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.ResourceConf {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookResourceConfModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.ResourceConf{}
	out.Cpu = fwHelper.Uint64PointerFromValue(model.Cpu)
	out.Memory = fwHelper.Uint64PointerFromValue(model.Memory)
	out.Gpu = fwHelper.Uint64PointerFromValue(model.Gpu)
	out.GpuType = fwHelper.StringPointerFromValue(model.GpuType)
	out.InstanceType = fwHelper.StringPointerFromValue(model.InstanceType)
	out.SpecTemplateId = fwHelper.StringPointerFromValue(model.SpecTemplateId)

	return out
}

// expandTioneNotebookCFSConfig converts the CFSConfig model into the SDK
// object.
func expandTioneNotebookCFSConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.CFSConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookCFSConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.CFSConfig{}
	out.Id = fwHelper.StringPointerFromValue(model.Id)
	out.Path = fwHelper.StringPointerFromValue(model.Path)
	out.MountType = fwHelper.StringPointerFromValue(model.MountType)
	out.Protocol = fwHelper.StringPointerFromValue(model.Protocol)
	out.IsPresetStorage = fwHelper.BoolPointerFromValue(model.IsPresetStorage)

	return out
}

// expandTioneNotebookLogConfig converts the LogConfig model into the SDK
// object.
func expandTioneNotebookLogConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.LogConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookLogConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.LogConfig{}
	out.LogsetId = fwHelper.StringPointerFromValue(model.LogsetId)
	out.TopicId = fwHelper.StringPointerFromValue(model.TopicId)

	return out
}

// expandTioneNotebookTags converts the tag list into the SDK slice.
func expandTioneNotebookTags(ctx context.Context, v types.List, diags *diag.Diagnostics) []*tionev20211111.Tag {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []TioneNotebookTagModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	out := make([]*tionev20211111.Tag, 0, len(models))
	for _, model := range models {
		item := &tionev20211111.Tag{}
		item.TagKey = fwHelper.StringPointerFromValue(model.TagKey)
		item.TagValue = fwHelper.StringPointerFromValue(model.TagValue)
		out = append(out, item)
	}

	return out
}

// expandTioneNotebookDataConfigs converts the data config list into the SDK
// slice.
func expandTioneNotebookDataConfigs(ctx context.Context, v types.List, diags *diag.Diagnostics) []*tionev20211111.DataConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []TioneNotebookDataConfigModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	out := make([]*tionev20211111.DataConfig, 0, len(models))
	for _, model := range models {
		item := &tionev20211111.DataConfig{}
		item.MappingPath = fwHelper.StringPointerFromValue(model.MappingPath)
		item.DataSourceUsage = fwHelper.StringPointerFromValue(model.DataSourceUsage)
		item.DataSourceType = fwHelper.StringPointerFromValue(model.DataSourceType)
		item.DataSetSource = expandTioneNotebookDataSetConfig(ctx, model.DataSetSource, diags)
		item.COSSource = expandTioneNotebookCosPathInfo(ctx, model.COSSource, diags)
		item.CFSSource = expandTioneNotebookCFSConfig(ctx, model.CFSSource, diags)
		item.HDFSSource = expandTioneNotebookHDFSConfig(ctx, model.HDFSSource, diags)
		item.GooseFSSource = expandTioneNotebookGooseFS(ctx, model.GooseFSSource, diags)
		item.CFSTurboSource = expandTioneNotebookCFSTurbo(ctx, model.CFSTurboSource, diags)
		item.LocalDiskSource = expandTioneNotebookLocalDisk(ctx, model.LocalDiskSource, diags)
		item.CBSSource = expandTioneNotebookCBSConfig(ctx, model.CBSSource, diags)
		item.HostPathSource = expandTioneNotebookHostPath(ctx, model.HostPathSource, diags)
		item.PublicDataSource = expandTioneNotebookPublicDataSourceFS(ctx, model.PublicDataSource, diags)
		item.PreloadFileSource = expandTioneNotebookPreloadFileSource(ctx, model.PreloadFileSource, diags)
		item.GooseFSxClientClusterId = fwHelper.StringPointerFromValue(model.GooseFSxClientClusterId)
		item.ReadOnly = fwHelper.BoolPointerFromValue(model.ReadOnly)
		out = append(out, item)
	}

	return out
}

// expandTioneNotebookDataSetConfig converts the DataSetConfig model into the
// SDK object.
func expandTioneNotebookDataSetConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.DataSetConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookDataSetConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.DataSetConfig{}
	out.Id = fwHelper.StringPointerFromValue(model.Id)

	return out
}

// expandTioneNotebookCosPathInfo converts the CosPathInfo model into the SDK
// object.
func expandTioneNotebookCosPathInfo(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.CosPathInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookCosPathInfoModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.CosPathInfo{}
	out.Bucket = fwHelper.StringPointerFromValue(model.Bucket)
	out.Region = fwHelper.StringPointerFromValue(model.Region)
	out.Paths = fwHelper.PointersFromList[string](ctx, model.Paths, diags)
	out.MountParams = fwHelper.StringPointerFromValue(model.MountParams)

	return out
}

// expandTioneNotebookHDFSConfig converts the HDFSConfig model into the SDK
// object.
func expandTioneNotebookHDFSConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.HDFSConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookHDFSConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.HDFSConfig{}
	out.Id = fwHelper.StringPointerFromValue(model.Id)
	out.Path = fwHelper.StringPointerFromValue(model.Path)

	return out
}

// expandTioneNotebookGooseFS converts the GooseFS model into the SDK object.
func expandTioneNotebookGooseFS(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.GooseFS {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookGooseFSModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.GooseFS{}
	out.Id = fwHelper.StringPointerFromValue(model.Id)
	out.Type = fwHelper.StringPointerFromValue(model.Type)
	out.Path = fwHelper.StringPointerFromValue(model.Path)
	out.NameSpace = fwHelper.StringPointerFromValue(model.NameSpace)
	out.MountOptions = fwHelper.StringPointerFromValue(model.MountOptions)
	out.FuseOptions = fwHelper.StringPointerFromValue(model.FuseOptions)

	return out
}

// expandTioneNotebookCFSTurbo converts the CFSTurbo model into the SDK object.
func expandTioneNotebookCFSTurbo(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.CFSTurbo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookCFSTurboModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.CFSTurbo{}
	out.Id = fwHelper.StringPointerFromValue(model.Id)
	out.Path = fwHelper.StringPointerFromValue(model.Path)

	return out
}

// expandTioneNotebookLocalDisk converts the LocalDisk model into the SDK
// object.
func expandTioneNotebookLocalDisk(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.LocalDisk {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookLocalDiskModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.LocalDisk{}
	out.InstanceId = fwHelper.StringPointerFromValue(model.InstanceId)
	out.LocalPath = fwHelper.StringPointerFromValue(model.LocalPath)

	return out
}

// expandTioneNotebookCBSConfig converts the CBSConfig model into the SDK
// object.
func expandTioneNotebookCBSConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.CBSConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookCBSConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.CBSConfig{}
	out.VolumeSizeInGB = fwHelper.Int64PointerFromValue(model.VolumeSizeInGB)

	return out
}

// expandTioneNotebookHostPath converts the HostPath model into the SDK object.
func expandTioneNotebookHostPath(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.HostPath {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookHostPathModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.HostPath{}
	out.Path = fwHelper.StringPointerFromValue(model.Path)

	return out
}

// expandTioneNotebookPublicDataSourceFS converts the PublicDataSourceFS model
// into the SDK object.
func expandTioneNotebookPublicDataSourceFS(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.PublicDataSourceFS {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookPublicDataSourceFSModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.PublicDataSourceFS{}
	out.DataSourceId = fwHelper.StringPointerFromValue(model.DataSourceId)
	out.SubPath = fwHelper.StringPointerFromValue(model.SubPath)

	return out
}

// expandTioneNotebookPreloadFileSource converts the PreloadFileSource model
// into the SDK object.
func expandTioneNotebookPreloadFileSource(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.PreloadFileSource {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookPreloadFileSourceModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.PreloadFileSource{}
	out.FileId = fwHelper.StringPointerFromValue(model.FileId)
	out.PreloadFileType = fwHelper.StringPointerFromValue(model.PreloadFileType)

	return out
}

// expandTioneNotebookImageInfo converts the ImageInfo model into the SDK
// object.
func expandTioneNotebookImageInfo(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.ImageInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookImageInfoModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.ImageInfo{}
	out.ImageType = fwHelper.StringPointerFromValue(model.ImageType)
	out.ImageUrl = fwHelper.StringPointerFromValue(model.ImageUrl)
	out.RegistryRegion = fwHelper.StringPointerFromValue(model.RegistryRegion)
	out.RegistryId = fwHelper.StringPointerFromValue(model.RegistryId)
	out.AllowSaveAllContent = fwHelper.BoolPointerFromValue(model.AllowSaveAllContent)
	out.ImageName = fwHelper.StringPointerFromValue(model.ImageName)
	out.SupportDataPipeline = fwHelper.BoolPointerFromValue(model.SupportDataPipeline)
	out.ImageSecret = expandTioneNotebookImageSecret(ctx, model.ImageSecret, diags)
	out.ImageId = fwHelper.StringPointerFromValue(model.ImageId)

	return out
}

// expandTioneNotebookImageSecret converts the ImageSecret model into the SDK
// object.
func expandTioneNotebookImageSecret(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.ImageSecret {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookImageSecretModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.ImageSecret{}
	out.KeyId = fwHelper.StringPointerFromValue(model.KeyId)
	out.Username = fwHelper.StringPointerFromValue(model.Username)
	out.Password = fwHelper.StringPointerFromValue(model.Password)
	out.SecretId = fwHelper.StringPointerFromValue(model.SecretId)

	return out
}

// expandTioneNotebookSSHConfig converts the SSHConfig model into the SDK
// object.
func expandTioneNotebookSSHConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.SSHConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookSSHConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.SSHConfig{}
	out.Enable = fwHelper.BoolPointerFromValue(model.Enable)
	out.PublicKey = fwHelper.StringPointerFromValue(model.PublicKey)
	out.Port = fwHelper.Int64PointerFromValue(model.Port)
	out.LoginCommand = fwHelper.StringPointerFromValue(model.LoginCommand)
	out.IsAddressChanged = fwHelper.BoolPointerFromValue(model.IsAddressChanged)
	out.PodSSHInfo = expandTioneNotebookPodSSHInfo(ctx, model.PodSSHInfo, diags)
	out.UserCredentialIdList = fwHelper.PointersFromList[string](ctx, model.UserCredentialIdList, diags)
	out.DisableSharedPublicAccess = fwHelper.BoolPointerFromValue(model.DisableSharedPublicAccess)

	return out
}

// expandTioneNotebookPodSSHInfo converts the PodSSHInfo model into the SDK
// object.
func expandTioneNotebookPodSSHInfo(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.PodSSHInfo {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookPodSSHInfoModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.PodSSHInfo{}
	out.Host = fwHelper.StringPointerFromValue(model.Host)
	out.Port = fwHelper.Int64PointerFromValue(model.Port)
	out.LoginCommand = fwHelper.StringPointerFromValue(model.LoginCommand)

	return out
}

// expandTioneNotebookEnvs converts the environment variable list into the SDK
// slice.
func expandTioneNotebookEnvs(ctx context.Context, v types.List, diags *diag.Diagnostics) []*tionev20211111.EnvVar {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var models []TioneNotebookEnvVarModel
	diags.Append(v.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	out := make([]*tionev20211111.EnvVar, 0, len(models))
	for _, model := range models {
		item := &tionev20211111.EnvVar{}
		item.Name = fwHelper.StringPointerFromValue(model.Name)
		item.Value = fwHelper.StringPointerFromValue(model.Value)
		item.IsPrivate = fwHelper.BoolPointerFromValue(model.IsPrivate)
		out = append(out, item)
	}

	return out
}

// expandTioneNotebookExposePortConfig converts the ExposePortConfig model into
// the SDK object.
func expandTioneNotebookExposePortConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.ExposePortConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookExposePortConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.ExposePortConfig{}
	out.Enable = fwHelper.BoolPointerFromValue(model.Enable)
	out.VpcId = fwHelper.StringPointerFromValue(model.VpcId)
	out.ClbId = fwHelper.StringPointerFromValue(model.ClbId)
	out.ClbHost = fwHelper.StringPointerFromValue(model.ClbHost)

	if !model.PortElements.IsNull() && !model.PortElements.IsUnknown() {
		var elements []TioneNotebookPortElementModel
		diags.Append(model.PortElements.ElementsAs(ctx, &elements, false)...)
		if diags.HasError() {
			return nil
		}

		out.PortElements = make([]*tionev20211111.PortElement, 0, len(elements))
		for _, element := range elements {
			item := &tionev20211111.PortElement{}
			item.Name = fwHelper.StringPointerFromValue(element.Name)
			item.ServiceListenPort = fwHelper.Int64PointerFromValue(element.ServiceListenPort)
			item.PublicVisitPort = fwHelper.Int64PointerFromValue(element.PublicVisitPort)
			item.BindStatus = fwHelper.StringPointerFromValue(element.BindStatus)
			item.Protocol = fwHelper.StringPointerFromValue(element.Protocol)
			item.UnbindClb = fwHelper.BoolPointerFromValue(element.UnbindClb)
			out.PortElements = append(out.PortElements, item)
		}
	}

	return out
}

// expandTioneNotebookSystemDiskConfig converts the SystemDiskConfig model into
// the SDK object.
func expandTioneNotebookSystemDiskConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.SystemDiskConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookSystemDiskConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.SystemDiskConfig{}
	out.SystemDiskType = fwHelper.Uint64PointerFromValue(model.SystemDiskType)
	out.CBSDisk = expandTioneNotebookCBSDisk(ctx, model.CBSDisk, diags)

	return out
}

// expandTioneNotebookCBSDisk converts the CBSDisk model into the SDK object.
func expandTioneNotebookCBSDisk(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.CBSDisk {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookCBSDiskModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.CBSDisk{}
	out.VolumeSizeInGB = fwHelper.Int64PointerFromValue(model.VolumeSizeInGB)
	out.DiskType = fwHelper.StringPointerFromValue(model.DiskType)

	return out
}

// expandTioneNotebookIsaacSimConfig converts the IsaacSimConfig model into the
// SDK object.
func expandTioneNotebookIsaacSimConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.IsaacSimConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookIsaacSimConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.IsaacSimConfig{}
	out.Enable = fwHelper.BoolPointerFromValue(model.Enable)
	out.AccessType = fwHelper.StringPointerFromValue(model.AccessType)

	return out
}

// expandTioneNotebookWorkerConfig converts the WorkerConfig model into the SDK
// object.
func expandTioneNotebookWorkerConfig(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.WorkerConfig {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookWorkerConfigModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.WorkerConfig{}
	out.Enable = fwHelper.BoolPointerFromValue(model.Enable)

	return out
}

// expandTioneNotebookResourceSupplyAttribute converts the
// ResourceSupplyAttribute model into the SDK object.
func expandTioneNotebookResourceSupplyAttribute(ctx context.Context, v types.Object, diags *diag.Diagnostics) *tionev20211111.ResourceSupplyAttribute {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	var model TioneNotebookResourceSupplyAttributeModel
	diags.Append(v.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
	if diags.HasError() {
		return nil
	}

	out := &tionev20211111.ResourceSupplyAttribute{}
	out.SupplyType = fwHelper.StringPointerFromValue(model.SupplyType)
	out.ClusterType = fwHelper.StringPointerFromValue(model.ClusterType)

	return out
}

// flattenTioneNotebookResourceResourceConf converts the SDK ResourceConf into the
// model object. prev keeps the known planned values on the apply path.
func flattenTioneNotebookResourceResourceConf(ctx context.Context, cloud *tionev20211111.ResourceConf, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookResourceConfAttrTypes)
		}

		return prev
	}

	var prevModel TioneNotebookResourceConfModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &prevModel, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
		if diags.HasError() {
			return types.ObjectNull(TioneNotebookResourceConfAttrTypes)
		}
	}

	out, d := types.ObjectValue(TioneNotebookResourceConfAttrTypes, map[string]attr.Value{
		"cpu":              fwHelper.Int64ValueFromUintOrPrev(cloud.Cpu, prevModel.Cpu),
		"memory":           fwHelper.Int64ValueFromUintOrPrev(cloud.Memory, prevModel.Memory),
		"gpu":              fwHelper.Int64ValueFromUintOrPrev(cloud.Gpu, prevModel.Gpu),
		"gpu_type":         fwHelper.StringValueOrPrevEmptyAsNull(cloud.GpuType, prevModel.GpuType),
		"instance_type":    fwHelper.StringValueOrPrev(cloud.InstanceType, prevModel.InstanceType),
		"spec_template_id": fwHelper.StringValueOrPrevEmptyAsNull(cloud.SpecTemplateId, prevModel.SpecTemplateId),
	})
	diags.Append(d...)
	if diags.HasError() {
		return types.ObjectNull(TioneNotebookResourceConfAttrTypes)
	}

	return out
}
