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

// refreshTioneNotebookModel copies cloud-owned fields into the model for READ
// (refresh / import): the cloud truth is recorded, drift becomes visible. It
// is NEVER called from the apply path.
func refreshTioneNotebookModel(ctx context.Context, m *TioneNotebookResourceModel, item *tionev20211111.NotebookDetail) diag.Diagnostics {
	var diags diag.Diagnostics
	if item == nil {
		return diags
	}

	m.Name = fwHelper.StringValueOrPrev(item.Name, m.Name)
	m.ChargeType = fwHelper.StringValueOrPrev(item.ChargeType, m.ChargeType)
	m.ResourceConf = flattenTioneNotebookResourceResourceConf(ctx, item.ResourceConf, m.ResourceConf, &diags)
	m.LogEnable = fwHelper.BoolValueOrPrev(item.LogEnable, m.LogEnable)
	// root_access / direct_internet_access are Required booleans the cloud
	// forces to true regardless of the configuration: keep the user-known
	// value so the next plan does not show a perpetual diff.
	if m.RootAccess.IsNull() || m.RootAccess.IsUnknown() {
		m.RootAccess = fwHelper.BoolValueOrPrev(item.RootAccess, m.RootAccess)
	}
	if m.DirectInternetAccess.IsNull() || m.DirectInternetAccess.IsUnknown() {
		m.DirectInternetAccess = fwHelper.BoolValueOrPrev(item.DirectInternetAccess, m.DirectInternetAccess)
	}
	m.AutoStopping = fwHelper.BoolValueOrPrev(item.AutoStopping, m.AutoStopping)
	// Optional strings: the cloud echoes "" for an unset field, which must
	// stay null so an unset config does not diff (vpc_id / subnet_id would
	// even force a replacement on every plan).
	m.ResourceGroupId = fwHelper.StringValueOrPrevEmptyAsNull(item.ResourceGroupId, m.ResourceGroupId)
	m.VpcId = fwHelper.StringValueOrPrevEmptyAsNull(item.VpcId, m.VpcId)
	m.SubnetId = fwHelper.StringValueOrPrevEmptyAsNull(item.SubnetId, m.SubnetId)
	m.VolumeSourceType = fwHelper.StringValueOrPrevEmptyAsNull(item.VolumeSourceType, m.VolumeSourceType)
	m.VolumeSizeInGB = fwHelper.Int64ValueFromUintOrPrev(item.VolumeSizeInGB, m.VolumeSizeInGB)
	m.VolumeSourceCFS = flattenTioneNotebookCFSConfig(ctx, item.VolumeSourceCFS, m.VolumeSourceCFS, &diags)
	m.LogConfig = flattenTioneNotebookLogConfig(ctx, item.LogConfig, m.LogConfig, &diags)
	m.LifecycleScriptId = fwHelper.StringValueOrPrevEmptyAsNull(item.LifecycleScriptId, m.LifecycleScriptId)
	m.DefaultCodeRepoId = fwHelper.StringValueOrPrevEmptyAsNull(item.DefaultCodeRepoId, m.DefaultCodeRepoId)
	m.AdditionalCodeRepoIds = fwHelper.ListFromPointersOrPrev[string](ctx, types.StringType, item.AdditionalCodeRepoIds, m.AdditionalCodeRepoIds, &diags)
	m.AutomaticStopTime = fwHelper.Int64ValueOrPrev(item.AutomaticStopTime, m.AutomaticStopTime)
	m.Tags = flattenTioneNotebookResourceTags(ctx, item.Tags, m.Tags, &diags)
	m.DataConfigs = flattenTioneNotebookDataConfigs(ctx, item.DataConfigs, m.DataConfigs, &diags)
	m.ImageInfo = flattenTioneNotebookImageInfo(ctx, item.ImageInfo, m.ImageInfo, &diags)
	// The cloud derives a top-level ImageType ("CUSTOM") from image_info even
	// when the attribute is unset, so an unset value is never refreshed: it
	// stays user-set only, otherwise the next plan would show a perpetual diff.
	if !m.ImageType.IsNull() && !m.ImageType.IsUnknown() {
		m.ImageType = fwHelper.StringValueOrPrevEmptyAsNull(item.ImageType, m.ImageType)
	}
	m.SSHConfig = flattenTioneNotebookResourceSSHConfig(ctx, item.SSHConfig, m.SSHConfig, &diags)
	m.VolumeSourceGooseFS = flattenTioneNotebookGooseFS(ctx, item.VolumeSourceGooseFS, m.VolumeSourceGooseFS, &diags)
	m.Description = fwHelper.StringValueOrPrevEmptyAsNull(item.Description, m.Description)
	m.Status = fwHelper.StringPointerValueOrNull(item.Status)

	return diags
}

// applyTioneNotebookReadBack merges the post-write read-back into the PLANNED
// model for Create and Update: a KNOWN planned value stays verbatim, an
// UNKNOWN planned value adopts the cloud value (or a typed null when the cloud
// omits it) and is never persisted as unknown.
func applyTioneNotebookReadBack(ctx context.Context, m *TioneNotebookResourceModel, item *tionev20211111.NotebookDetail, diags *diag.Diagnostics) {
	if item == nil {
		return
	}

	// DescribeNotebook does not echo the workspace id, so an unknown planned
	// ti_project_id (config omitted) resolves to null, never to unknown.
	if m.TiProjectId.IsUnknown() {
		m.TiProjectId = types.StringNull()
	}
	if m.Name.IsUnknown() {
		m.Name = fwHelper.StringPointerValueOrNull(item.Name)
	}
	if m.ChargeType.IsUnknown() {
		m.ChargeType = fwHelper.StringPointerValueOrNull(item.ChargeType)
	}
	m.ResourceConf = applyTioneNotebookResourceConfReadBack(ctx, item.ResourceConf, m.ResourceConf, diags)
	if m.LogEnable.IsUnknown() {
		m.LogEnable = fwHelper.BoolValueOrNull(item.LogEnable)
	}
	if m.RootAccess.IsUnknown() {
		m.RootAccess = fwHelper.BoolValueOrNull(item.RootAccess)
	}
	if m.AutoStopping.IsUnknown() {
		m.AutoStopping = fwHelper.BoolValueOrNull(item.AutoStopping)
	}
	if m.DirectInternetAccess.IsUnknown() {
		m.DirectInternetAccess = fwHelper.BoolValueOrNull(item.DirectInternetAccess)
	}
	if m.ResourceGroupId.IsUnknown() {
		m.ResourceGroupId = fwHelper.StringPointerValueOrNull(item.ResourceGroupId)
	}
	if m.VpcId.IsUnknown() {
		m.VpcId = fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(item.VpcId))
	}
	if m.SubnetId.IsUnknown() {
		m.SubnetId = fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(item.SubnetId))
	}
	if m.VolumeSourceType.IsUnknown() {
		m.VolumeSourceType = fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(item.VolumeSourceType))
	}
	if m.VolumeSizeInGB.IsUnknown() {
		m.VolumeSizeInGB = fwHelper.Int64ValueFromUint(item.VolumeSizeInGB)
	}
	m.VolumeSourceCFS = applyTioneNotebookCFSConfigReadBack(ctx, item.VolumeSourceCFS, m.VolumeSourceCFS, diags)
	m.LogConfig = applyTioneNotebookLogConfigReadBack(ctx, item.LogConfig, m.LogConfig, diags)
	if m.LifecycleScriptId.IsUnknown() {
		m.LifecycleScriptId = fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(item.LifecycleScriptId))
	}
	if m.DefaultCodeRepoId.IsUnknown() {
		m.DefaultCodeRepoId = fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(item.DefaultCodeRepoId))
	}
	if m.AdditionalCodeRepoIds.IsUnknown() {
		m.AdditionalCodeRepoIds = fwHelper.ListFromPointers[string](ctx, types.StringType, item.AdditionalCodeRepoIds, diags)
	}
	if m.AutomaticStopTime.IsUnknown() {
		m.AutomaticStopTime = fwHelper.Int64ValueOrNull(item.AutomaticStopTime)
	}
	if m.Tags.IsUnknown() {
		m.Tags = flattenTioneNotebookResourceTags(ctx, item.Tags, types.ListNull(types.ObjectType{AttrTypes: TioneNotebookTagAttrTypes}), diags)
	}
	m.DataConfigs = applyTioneNotebookDataConfigsReadBack(ctx, item.DataConfigs, m.DataConfigs, diags)
	m.ImageInfo = applyTioneNotebookImageInfoReadBack(ctx, item.ImageInfo, m.ImageInfo, diags)
	if m.ImageType.IsUnknown() {
		m.ImageType = fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(item.ImageType))
	}
	m.SSHConfig = applyTioneNotebookSSHConfigReadBack(ctx, item.SSHConfig, m.SSHConfig, diags)
	m.VolumeSourceGooseFS = applyTioneNotebookGooseFSReadBack(ctx, item.VolumeSourceGooseFS, m.VolumeSourceGooseFS, diags)
	m.Envs = applyTioneNotebookEnvsReadBack(ctx, m.Envs)
	if m.Description.IsUnknown() {
		m.Description = fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(item.Description))
	}
	if m.DesiredState.IsUnknown() {
		m.DesiredState = types.StringNull()
	}
	if m.Status.IsUnknown() {
		m.Status = fwHelper.StringPointerValueOrNull(item.Status)
	}
}

// normalizeTioneNotebookComputedUnknowns rewrites unknown computed attributes
// to null so the model can be persisted into state before the read-back fills
// them with the cloud-side values.
func normalizeTioneNotebookComputedUnknowns(ctx context.Context, m *TioneNotebookResourceModel) {
	if m.ResourceConf.IsUnknown() {
		m.ResourceConf = types.ObjectNull(TioneNotebookResourceConfAttrTypes)
	} else {
		normalizeTioneNotebookResourceConfLeaves(m.ResourceConf, &m.ResourceConf)
	}
	if m.TiProjectId.IsUnknown() {
		m.TiProjectId = types.StringNull()
	}
	if m.VolumeSizeInGB.IsUnknown() {
		m.VolumeSizeInGB = types.Int64Null()
	}
	if m.VolumeSourceCFS.IsUnknown() {
		m.VolumeSourceCFS = types.ObjectNull(TioneNotebookCFSConfigAttrTypes)
	}
	if m.Tags.IsUnknown() {
		m.Tags = types.ListNull(types.ObjectType{AttrTypes: TioneNotebookTagAttrTypes})
	}
	if m.DataConfigs.IsUnknown() {
		m.DataConfigs = types.ListNull(types.ObjectType{AttrTypes: TioneNotebookDataConfigAttrTypes})
	}
	if m.DesiredState.IsUnknown() {
		m.DesiredState = types.StringNull()
	}
	if m.Status.IsUnknown() {
		m.Status = types.StringNull()
	}
}

// normalizeTioneNotebookResourceConfLeaves rewrites unknown Optional+Computed
// leaves of an already configured ResourceConf object to null.
func normalizeTioneNotebookResourceConfLeaves(v types.Object, out *types.Object) {
	if v.IsNull() || v.IsUnknown() {
		return
	}

	var model TioneNotebookResourceConfModel
	diags := v.As(context.Background(), &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})
	if diags.HasError() {
		return
	}

	if model.Cpu.IsUnknown() {
		model.Cpu = types.Int64Null()
	}
	if model.Memory.IsUnknown() {
		model.Memory = types.Int64Null()
	}
	if model.Gpu.IsUnknown() {
		model.Gpu = types.Int64Null()
	}
	if model.GpuType.IsUnknown() {
		model.GpuType = types.StringNull()
	}
	if model.InstanceType.IsUnknown() {
		model.InstanceType = types.StringNull()
	}
	if model.SpecTemplateId.IsUnknown() {
		model.SpecTemplateId = types.StringNull()
	}

	obj, d := types.ObjectValueFrom(context.Background(), TioneNotebookResourceConfAttrTypes, model)
	if !d.HasError() {
		*out = obj
	}
}

// flattenTioneNotebookCFSConfig converts the SDK CFSConfig into the model
// object; a nil cloud value keeps prev (or null).
func flattenTioneNotebookCFSConfig(ctx context.Context, cloud *tionev20211111.CFSConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookCFSConfigAttrTypes)
		}

		return prev
	}

	var prevModel TioneNotebookCFSConfigModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &prevModel, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
		if diags.HasError() {
			return types.ObjectNull(TioneNotebookCFSConfigAttrTypes)
		}
	}

	out, d := types.ObjectValue(TioneNotebookCFSConfigAttrTypes, map[string]attr.Value{
		"id":                fwHelper.StringValueOrPrev(cloud.Id, prevModel.Id),
		"path":              fwHelper.StringValueOrPrev(cloud.Path, prevModel.Path),
		"mount_type":        fwHelper.StringValueOrPrevEmptyAsNull(cloud.MountType, prevModel.MountType),
		"protocol":          fwHelper.StringValueOrPrevEmptyAsNull(cloud.Protocol, prevModel.Protocol),
		"is_preset_storage": fwHelper.BoolValueOrPrev(cloud.IsPresetStorage, prevModel.IsPresetStorage),
	})
	diags.Append(d...)
	if diags.HasError() {
		return types.ObjectNull(TioneNotebookCFSConfigAttrTypes)
	}

	return out
}

// flattenTioneNotebookLogConfig converts the SDK LogConfig into the model
// object; a nil cloud value keeps prev (or null).
func flattenTioneNotebookLogConfig(ctx context.Context, cloud *tionev20211111.LogConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	// The cloud echoes an all-empty LogConfig for an unset configuration.
	if cloud != nil && fwHelper.StringOrEmpty(cloud.LogsetId) == "" && fwHelper.StringOrEmpty(cloud.TopicId) == "" {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookLogConfigAttrTypes)
		}

		return prev
	}

	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookLogConfigAttrTypes)
		}

		return prev
	}

	var prevModel TioneNotebookLogConfigModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &prevModel, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
		if diags.HasError() {
			return types.ObjectNull(TioneNotebookLogConfigAttrTypes)
		}
	}

	out, d := types.ObjectValue(TioneNotebookLogConfigAttrTypes, map[string]attr.Value{
		"logset_id": fwHelper.StringValueOrPrev(cloud.LogsetId, prevModel.LogsetId),
		"topic_id":  fwHelper.StringValueOrPrev(cloud.TopicId, prevModel.TopicId),
	})
	diags.Append(d...)
	if diags.HasError() {
		return types.ObjectNull(TioneNotebookLogConfigAttrTypes)
	}

	return out
}

// flattenTioneNotebookResourceTags converts the SDK tag slice into the model list.
// A nil cloud value keeps prev (or null); an empty non-nil slice is an empty
// list.
func flattenTioneNotebookResourceTags(ctx context.Context, cloud []*tionev20211111.Tag, prev types.List, diags *diag.Diagnostics) types.List {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ListNull(types.ObjectType{AttrTypes: TioneNotebookTagAttrTypes})
		}

		return prev
	}

	models := make([]TioneNotebookTagModel, 0, len(cloud))
	for _, tag := range cloud {
		if tag == nil {
			continue
		}

		models = append(models, TioneNotebookTagModel{
			TagKey:   fwHelper.StringPointerValueOrNull(tag.TagKey),
			TagValue: fwHelper.StringPointerValueOrNull(tag.TagValue),
		})
	}

	out, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneNotebookTagAttrTypes}, models)
	diags.Append(d...)
	if diags.HasError() {
		return types.ListNull(types.ObjectType{AttrTypes: TioneNotebookTagAttrTypes})
	}

	return out
}

// flattenTioneNotebookDataConfigs converts the SDK data config slice into the
// model list. A nil cloud value keeps prev (or null).
func flattenTioneNotebookDataConfigs(ctx context.Context, cloud []*tionev20211111.DataConfig, prev types.List, diags *diag.Diagnostics) types.List {
	// The cloud auto-fills the system disk as a single CLOUD_PREMIUM entry
	// when data_configs is not configured: keep it unset in that case.
	if (prev.IsNull() || prev.IsUnknown()) && tioneNotebookIsAutoFilledDataConfigs(cloud) {
		return types.ListNull(types.ObjectType{AttrTypes: TioneNotebookDataConfigAttrTypes})
	}

	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ListNull(types.ObjectType{AttrTypes: TioneNotebookDataConfigAttrTypes})
		}

		return prev
	}

	models := make([]TioneNotebookDataConfigModel, 0, len(cloud))
	for _, config := range cloud {
		if config == nil {
			continue
		}

		models = append(models, TioneNotebookDataConfigModel{
			MappingPath:             fwHelper.StringPointerValueOrNull(config.MappingPath),
			DataSourceUsage:         fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(config.DataSourceUsage)),
			DataSourceType:          fwHelper.StringPointerValueOrNull(config.DataSourceType),
			DataSetSource:           flattenTioneNotebookDataSetConfig(ctx, config.DataSetSource, types.ObjectNull(TioneNotebookDataSetConfigAttrTypes)),
			COSSource:               flattenTioneNotebookCosPathInfo(ctx, config.COSSource, types.ObjectNull(TioneNotebookCosPathInfoAttrTypes), diags),
			CFSSource:               flattenTioneNotebookCFSConfig(ctx, config.CFSSource, types.ObjectNull(TioneNotebookCFSConfigAttrTypes), diags),
			HDFSSource:              flattenTioneNotebookHDFSConfig(ctx, config.HDFSSource, types.ObjectNull(TioneNotebookHDFSConfigAttrTypes)),
			GooseFSSource:           flattenTioneNotebookGooseFS(ctx, config.GooseFSSource, types.ObjectNull(TioneNotebookGooseFSAttrTypes), diags),
			CFSTurboSource:          flattenTioneNotebookCFSTurbo(ctx, config.CFSTurboSource, types.ObjectNull(TioneNotebookCFSTurboAttrTypes)),
			LocalDiskSource:         flattenTioneNotebookLocalDisk(ctx, config.LocalDiskSource, types.ObjectNull(TioneNotebookLocalDiskAttrTypes)),
			CBSSource:               flattenTioneNotebookCBSConfig(ctx, config.CBSSource, types.ObjectNull(TioneNotebookCBSConfigAttrTypes)),
			HostPathSource:          flattenTioneNotebookHostPath(ctx, config.HostPathSource, types.ObjectNull(TioneNotebookHostPathAttrTypes)),
			PublicDataSource:        flattenTioneNotebookPublicDataSourceFS(ctx, config.PublicDataSource, types.ObjectNull(TioneNotebookPublicDataSourceFSAttrTypes)),
			PreloadFileSource:       flattenTioneNotebookPreloadFileSource(ctx, config.PreloadFileSource, types.ObjectNull(TioneNotebookPreloadFileSourceAttrTypes)),
			GooseFSxClientClusterId: fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(config.GooseFSxClientClusterId)),
			ReadOnly:                fwHelper.BoolValueOrNull(config.ReadOnly),
		})
	}

	out, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: TioneNotebookDataConfigAttrTypes}, models)
	diags.Append(d...)
	if diags.HasError() {
		return types.ListNull(types.ObjectType{AttrTypes: TioneNotebookDataConfigAttrTypes})
	}

	return out
}

// flattenTioneNotebookDataSetConfig converts the SDK DataSetConfig into the
// model object (null when the cloud omits it).
func flattenTioneNotebookDataSetConfig(ctx context.Context, cloud *tionev20211111.DataSetConfig, prev types.Object) types.Object {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookDataSetConfigAttrTypes)
		}

		return prev
	}

	out, _ := types.ObjectValue(TioneNotebookDataSetConfigAttrTypes, map[string]attr.Value{
		"id": fwHelper.StringPointerValueOrNull(cloud.Id),
	})

	return out
}

// flattenTioneNotebookCosPathInfo converts the SDK CosPathInfo into the model
// object (null when the cloud omits it).
func flattenTioneNotebookCosPathInfo(ctx context.Context, cloud *tionev20211111.CosPathInfo, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookCosPathInfoAttrTypes)
		}

		return prev
	}

	paths := fwHelper.ListFromPointers[string](ctx, types.StringType, cloud.Paths, diags)

	out, _ := types.ObjectValue(TioneNotebookCosPathInfoAttrTypes, map[string]attr.Value{
		"bucket":       fwHelper.StringPointerValueOrNull(cloud.Bucket),
		"region":       fwHelper.StringPointerValueOrNull(cloud.Region),
		"paths":        paths,
		"mount_params": fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.MountParams)),
	})

	return out
}

// flattenTioneNotebookHDFSConfig converts the SDK HDFSConfig into the model
// object (null when the cloud omits it).
func flattenTioneNotebookHDFSConfig(ctx context.Context, cloud *tionev20211111.HDFSConfig, prev types.Object) types.Object {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookHDFSConfigAttrTypes)
		}

		return prev
	}

	out, _ := types.ObjectValue(TioneNotebookHDFSConfigAttrTypes, map[string]attr.Value{
		"id":   fwHelper.StringPointerValueOrNull(cloud.Id),
		"path": fwHelper.StringPointerValueOrNull(cloud.Path),
	})

	return out
}

// flattenTioneNotebookGooseFS converts the SDK GooseFS into the model object
// (null when the cloud omits it).
func flattenTioneNotebookGooseFS(ctx context.Context, cloud *tionev20211111.GooseFS, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookGooseFSAttrTypes)
		}

		return prev
	}

	out, d := types.ObjectValue(TioneNotebookGooseFSAttrTypes, map[string]attr.Value{
		"id":            fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.Id)),
		"type":          fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.Type)),
		"path":          fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.Path)),
		"name_space":    fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.NameSpace)),
		"mount_options": fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.MountOptions)),
		"fuse_options":  fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.FuseOptions)),
	})
	diags.Append(d...)
	if diags.HasError() {
		return types.ObjectNull(TioneNotebookGooseFSAttrTypes)
	}

	return out
}

// flattenTioneNotebookCFSTurbo converts the SDK CFSTurbo into the model object
// (null when the cloud omits it).
func flattenTioneNotebookCFSTurbo(ctx context.Context, cloud *tionev20211111.CFSTurbo, prev types.Object) types.Object {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookCFSTurboAttrTypes)
		}

		return prev
	}

	out, _ := types.ObjectValue(TioneNotebookCFSTurboAttrTypes, map[string]attr.Value{
		"id":   fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.Id)),
		"path": fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.Path)),
	})

	return out
}

// flattenTioneNotebookLocalDisk converts the SDK LocalDisk into the model
// object (null when the cloud omits it).
func flattenTioneNotebookLocalDisk(ctx context.Context, cloud *tionev20211111.LocalDisk, prev types.Object) types.Object {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookLocalDiskAttrTypes)
		}

		return prev
	}

	out, _ := types.ObjectValue(TioneNotebookLocalDiskAttrTypes, map[string]attr.Value{
		"instance_id": fwHelper.StringPointerValueOrNull(cloud.InstanceId),
		"local_path":  fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.LocalPath)),
	})

	return out
}

// flattenTioneNotebookCBSConfig converts the SDK CBSConfig into the model
// object (null when the cloud omits it).
func flattenTioneNotebookCBSConfig(ctx context.Context, cloud *tionev20211111.CBSConfig, prev types.Object) types.Object {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookCBSConfigAttrTypes)
		}

		return prev
	}

	out, _ := types.ObjectValue(TioneNotebookCBSConfigAttrTypes, map[string]attr.Value{
		"volume_size_in_gb": fwHelper.Int64ValueOrNull(cloud.VolumeSizeInGB),
	})

	return out
}

// flattenTioneNotebookHostPath converts the SDK HostPath into the model object
// (null when the cloud omits it).
func flattenTioneNotebookHostPath(ctx context.Context, cloud *tionev20211111.HostPath, prev types.Object) types.Object {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookHostPathAttrTypes)
		}

		return prev
	}

	out, _ := types.ObjectValue(TioneNotebookHostPathAttrTypes, map[string]attr.Value{
		"path": fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.Path)),
	})

	return out
}

// flattenTioneNotebookPublicDataSourceFS converts the SDK PublicDataSourceFS
// into the model object (null when the cloud omits it).
func flattenTioneNotebookPublicDataSourceFS(ctx context.Context, cloud *tionev20211111.PublicDataSourceFS, prev types.Object) types.Object {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookPublicDataSourceFSAttrTypes)
		}

		return prev
	}

	out, _ := types.ObjectValue(TioneNotebookPublicDataSourceFSAttrTypes, map[string]attr.Value{
		"data_source_id": fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.DataSourceId)),
		"sub_path":       fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.SubPath)),
	})

	return out
}

// flattenTioneNotebookPreloadFileSource converts the SDK PreloadFileSource into
// the model object (null when the cloud omits it).
func flattenTioneNotebookPreloadFileSource(ctx context.Context, cloud *tionev20211111.PreloadFileSource, prev types.Object) types.Object {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookPreloadFileSourceAttrTypes)
		}

		return prev
	}

	out, _ := types.ObjectValue(TioneNotebookPreloadFileSourceAttrTypes, map[string]attr.Value{
		"file_id":           fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.FileId)),
		"preload_file_type": fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.PreloadFileType)),
	})

	return out
}

// flattenTioneNotebookImageInfo converts the SDK ImageInfo into the model
// object; a nil cloud value keeps prev (or null).
func flattenTioneNotebookImageInfo(ctx context.Context, cloud *tionev20211111.ImageInfo, prev types.Object, diags *diag.Diagnostics) types.Object {
	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookImageInfoAttrTypes)
		}

		return prev
	}

	var prevModel TioneNotebookImageInfoModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &prevModel, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
		if diags.HasError() {
			return types.ObjectNull(TioneNotebookImageInfoAttrTypes)
		}
	}

	var imageSecret types.Object
	if cloud.ImageSecret == nil {
		imageSecret = types.ObjectNull(TioneNotebookImageSecretAttrTypes)
	} else {
		imageSecret, _ = types.ObjectValue(TioneNotebookImageSecretAttrTypes, map[string]attr.Value{
			"key_id":    fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.ImageSecret.KeyId)),
			"username":  fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.ImageSecret.Username)),
			"password":  fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.ImageSecret.Password)),
			"secret_id": fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.ImageSecret.SecretId)),
		})
	}

	out, d := types.ObjectValue(TioneNotebookImageInfoAttrTypes, map[string]attr.Value{
		"image_type":             fwHelper.StringValueOrPrev(cloud.ImageType, prevModel.ImageType),
		"image_url":              fwHelper.StringValueOrPrev(cloud.ImageUrl, prevModel.ImageUrl),
		"registry_region":        fwHelper.StringValueOrPrevEmptyAsNull(cloud.RegistryRegion, prevModel.RegistryRegion),
		"registry_id":            fwHelper.StringValueOrPrevEmptyAsNull(cloud.RegistryId, prevModel.RegistryId),
		"allow_save_all_content": fwHelper.BoolValueOrPrev(cloud.AllowSaveAllContent, prevModel.AllowSaveAllContent),
		"image_name":             fwHelper.StringValueOrPrevEmptyAsNull(cloud.ImageName, prevModel.ImageName),
		"support_data_pipeline":  fwHelper.BoolValueOrPrev(cloud.SupportDataPipeline, prevModel.SupportDataPipeline),
		"image_secret":           imageSecret,
		"image_id":               fwHelper.StringValueOrPrevEmptyAsNull(cloud.ImageId, prevModel.ImageId),
	})
	diags.Append(d...)
	if diags.HasError() {
		return types.ObjectNull(TioneNotebookImageInfoAttrTypes)
	}

	return out
}

// flattenTioneNotebookResourceSSHConfig converts the SDK SSHConfig into the model
// object; a nil cloud value keeps prev (or null).
func flattenTioneNotebookResourceSSHConfig(ctx context.Context, cloud *tionev20211111.SSHConfig, prev types.Object, diags *diag.Diagnostics) types.Object {
	// The cloud echoes a disabled, key-less SSHConfig (pod address only) for
	// an unset configuration.
	if cloud != nil && !fwHelper.BoolValueOrNull(cloud.Enable).IsUnknown() && !fwHelper.BoolValueOrNull(cloud.Enable).ValueBool() &&
		fwHelper.StringOrEmpty(cloud.PublicKey) == "" && fwHelper.StringOrEmpty(cloud.LoginCommand) == "" &&
		(cloud.Port == nil || *cloud.Port == 0) && len(cloud.UserCredentialIdList) == 0 &&
		(cloud.DisableSharedPublicAccess == nil || !*cloud.DisableSharedPublicAccess) {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookSSHConfigAttrTypes)
		}

		return prev
	}

	if cloud == nil {
		if prev.IsNull() || prev.IsUnknown() {
			return types.ObjectNull(TioneNotebookSSHConfigAttrTypes)
		}

		return prev
	}

	var prevModel TioneNotebookSSHConfigModel
	if !prev.IsNull() && !prev.IsUnknown() {
		diags.Append(prev.As(ctx, &prevModel, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true})...)
		if diags.HasError() {
			return types.ObjectNull(TioneNotebookSSHConfigAttrTypes)
		}
	}

	podSSHInfo := types.ObjectNull(TioneNotebookPodSSHInfoAttrTypes)
	if cloud.PodSSHInfo != nil {
		podSSHInfo, _ = types.ObjectValue(TioneNotebookPodSSHInfoAttrTypes, map[string]attr.Value{
			"host":          fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.PodSSHInfo.Host)),
			"port":          fwHelper.Int64ValueOrNull(cloud.PodSSHInfo.Port),
			"login_command": fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.PodSSHInfo.LoginCommand)),
		})
	}

	out, d := types.ObjectValue(TioneNotebookSSHConfigAttrTypes, map[string]attr.Value{
		"enable":                       fwHelper.BoolValueOrPrev(cloud.Enable, prevModel.Enable),
		"public_key":                   fwHelper.StringValueOrPrevEmptyAsNull(cloud.PublicKey, prevModel.PublicKey),
		"port":                         fwHelper.Int64ValueOrPrev(cloud.Port, prevModel.Port),
		"login_command":                fwHelper.StringValueOrPrevEmptyAsNull(cloud.LoginCommand, prevModel.LoginCommand),
		"is_address_changed":           fwHelper.BoolValueOrPrev(cloud.IsAddressChanged, prevModel.IsAddressChanged),
		"pod_ssh_info":                 podSSHInfo,
		"user_credential_id_list":      fwHelper.ListFromPointersOrPrev[string](ctx, types.StringType, cloud.UserCredentialIdList, prevModel.UserCredentialIdList, diags),
		"disable_shared_public_access": fwHelper.BoolValueOrPrev(cloud.DisableSharedPublicAccess, prevModel.DisableSharedPublicAccess),
	})
	diags.Append(d...)
	if diags.HasError() {
		return types.ObjectNull(TioneNotebookSSHConfigAttrTypes)
	}

	return out
}

// applyTioneNotebookResourceConfReadBack merges the read-back ResourceConf into
// the planned object: known planned leaves stay verbatim, unknown leaves adopt
// the cloud value (or null).
func applyTioneNotebookResourceConfReadBack(ctx context.Context, cloud *tionev20211111.ResourceConf, plan types.Object, diags *diag.Diagnostics) types.Object {
	if plan.IsNull() {
		return plan
	}
	if plan.IsUnknown() {
		if cloud == nil {
			return types.ObjectNull(TioneNotebookResourceConfAttrTypes)
		}

		return flattenTioneNotebookResourceResourceConf(ctx, cloud, types.ObjectNull(TioneNotebookResourceConfAttrTypes), diags)
	}

	var model TioneNotebookResourceConfModel
	diags.Append(plan.As(ctx, &model, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: false, UnhandledUnknownAsEmpty: false})...)
	if diags.HasError() {
		return plan
	}

	if cloud != nil {
		if model.Cpu.IsUnknown() {
			model.Cpu = fwHelper.Int64ValueFromUint(cloud.Cpu)
		}
		if model.Memory.IsUnknown() {
			model.Memory = fwHelper.Int64ValueFromUint(cloud.Memory)
		}
		if model.Gpu.IsUnknown() {
			model.Gpu = fwHelper.Int64ValueFromUint(cloud.Gpu)
		}
		if model.GpuType.IsUnknown() {
			model.GpuType = fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.GpuType))
		}
		if model.InstanceType.IsUnknown() {
			model.InstanceType = fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.InstanceType))
		}
		if model.SpecTemplateId.IsUnknown() {
			model.SpecTemplateId = fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.SpecTemplateId))
		}
	}

	out, d := types.ObjectValueFrom(ctx, TioneNotebookResourceConfAttrTypes, model)
	diags.Append(d...)
	if diags.HasError() {
		return plan
	}

	return out
}

// applyTioneNotebookCFSConfigReadBack merges the read-back VolumeSourceCFS into
// the planned object.
func applyTioneNotebookCFSConfigReadBack(ctx context.Context, cloud *tionev20211111.CFSConfig, plan types.Object, diags *diag.Diagnostics) types.Object {
	if plan.IsNull() {
		return plan
	}
	if plan.IsUnknown() {
		if cloud == nil {
			return types.ObjectNull(TioneNotebookCFSConfigAttrTypes)
		}

		return flattenTioneNotebookCFSConfig(ctx, cloud, types.ObjectNull(TioneNotebookCFSConfigAttrTypes), diags)
	}

	var model TioneNotebookCFSConfigModel
	diags.Append(plan.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan
	}

	if cloud != nil {
		if model.MountType.IsUnknown() {
			model.MountType = fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.MountType))
		}
		if model.Protocol.IsUnknown() {
			model.Protocol = fwHelper.StringValueOrNull(fwHelper.StringOrEmpty(cloud.Protocol))
		}
		if model.IsPresetStorage.IsUnknown() {
			model.IsPresetStorage = fwHelper.BoolValueOrNull(cloud.IsPresetStorage)
		}
	} else {
		if model.MountType.IsUnknown() {
			model.MountType = types.StringNull()
		}
		if model.Protocol.IsUnknown() {
			model.Protocol = types.StringNull()
		}
		if model.IsPresetStorage.IsUnknown() {
			model.IsPresetStorage = types.BoolNull()
		}
	}

	out, d := types.ObjectValueFrom(ctx, TioneNotebookCFSConfigAttrTypes, model)
	diags.Append(d...)
	if diags.HasError() {
		return plan
	}

	return out
}

// applyTioneNotebookLogConfigReadBack merges the read-back LogConfig into the
// planned object.
func applyTioneNotebookLogConfigReadBack(ctx context.Context, cloud *tionev20211111.LogConfig, plan types.Object, diags *diag.Diagnostics) types.Object {
	if plan.IsNull() {
		return plan
	}
	if plan.IsUnknown() {
		if cloud == nil {
			return types.ObjectNull(TioneNotebookLogConfigAttrTypes)
		}

		return flattenTioneNotebookLogConfig(ctx, cloud, types.ObjectNull(TioneNotebookLogConfigAttrTypes), diags)
	}

	return plan
}

// applyTioneNotebookDataConfigsReadBack merges the read-back DataConfigs into
// the planned list: an unknown plan adopts the cloud value, a known plan is
// kept verbatim (its leaves are Optional only, so none is unknown).
func applyTioneNotebookDataConfigsReadBack(ctx context.Context, cloud []*tionev20211111.DataConfig, plan types.List, diags *diag.Diagnostics) types.List {
	if plan.IsUnknown() {
		if cloud == nil {
			return types.ListNull(types.ObjectType{AttrTypes: TioneNotebookDataConfigAttrTypes})
		}

		return flattenTioneNotebookDataConfigs(ctx, cloud, types.ListNull(types.ObjectType{AttrTypes: TioneNotebookDataConfigAttrTypes}), diags)
	}

	return plan
}

// applyTioneNotebookImageInfoReadBack merges the read-back ImageInfo into the
// planned object.
func applyTioneNotebookImageInfoReadBack(ctx context.Context, cloud *tionev20211111.ImageInfo, plan types.Object, diags *diag.Diagnostics) types.Object {
	if plan.IsNull() {
		return plan
	}
	if plan.IsUnknown() {
		if cloud == nil {
			return types.ObjectNull(TioneNotebookImageInfoAttrTypes)
		}

		return flattenTioneNotebookImageInfo(ctx, cloud, types.ObjectNull(TioneNotebookImageInfoAttrTypes), diags)
	}

	var model TioneNotebookImageInfoModel
	diags.Append(plan.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan
	}

	if model.ImageSecret.IsUnknown() {
		model.ImageSecret = types.ObjectNull(TioneNotebookImageSecretAttrTypes)
	}

	out, d := types.ObjectValueFrom(ctx, TioneNotebookImageInfoAttrTypes, model)
	diags.Append(d...)
	if diags.HasError() {
		return plan
	}

	return out
}

// applyTioneNotebookSSHConfigReadBack merges the read-back SSHConfig into the
// planned object.
func applyTioneNotebookSSHConfigReadBack(ctx context.Context, cloud *tionev20211111.SSHConfig, plan types.Object, diags *diag.Diagnostics) types.Object {
	if plan.IsNull() {
		return plan
	}
	if plan.IsUnknown() {
		if cloud == nil {
			return types.ObjectNull(TioneNotebookSSHConfigAttrTypes)
		}

		return flattenTioneNotebookResourceSSHConfig(ctx, cloud, types.ObjectNull(TioneNotebookSSHConfigAttrTypes), diags)
	}

	var model TioneNotebookSSHConfigModel
	diags.Append(plan.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return plan
	}

	if model.PodSSHInfo.IsUnknown() {
		model.PodSSHInfo = types.ObjectNull(TioneNotebookPodSSHInfoAttrTypes)
	}
	if model.UserCredentialIdList.IsUnknown() {
		model.UserCredentialIdList = types.ListNull(types.StringType)
	}

	out, d := types.ObjectValueFrom(ctx, TioneNotebookSSHConfigAttrTypes, model)
	diags.Append(d...)
	if diags.HasError() {
		return plan
	}

	return out
}

// applyTioneNotebookGooseFSReadBack merges the read-back VolumeSourceGooseFS
// into the planned object.
func applyTioneNotebookGooseFSReadBack(ctx context.Context, cloud *tionev20211111.GooseFS, plan types.Object, diags *diag.Diagnostics) types.Object {
	if plan.IsNull() {
		return plan
	}
	if plan.IsUnknown() {
		if cloud == nil {
			return types.ObjectNull(TioneNotebookGooseFSAttrTypes)
		}

		return flattenTioneNotebookGooseFS(ctx, cloud, types.ObjectNull(TioneNotebookGooseFSAttrTypes), diags)
	}

	return plan
}

// applyTioneNotebookEnvsReadBack normalizes an unknown planned Envs list to a
// typed null (envs are create/update-only and never read back).
func applyTioneNotebookEnvsReadBack(ctx context.Context, plan types.List) types.List {
	if plan.IsUnknown() {
		return types.ListNull(types.ObjectType{AttrTypes: TioneNotebookEnvVarAttrTypes})
	}

	return plan
}

// tioneNotebookIsAutoFilledDataConfigs reports whether the cloud data configs
// hold only the system-disk entry the cloud adds by default (the user never
// configures a CLOUD_PREMIUM CBS source through this resource).
func tioneNotebookIsAutoFilledDataConfigs(cloud []*tionev20211111.DataConfig) bool {
	if len(cloud) == 0 {
		return false
	}

	for _, config := range cloud {
		if config == nil || fwHelper.StringOrEmpty(config.DataSourceType) != "CLOUD_PREMIUM" || config.CBSSource == nil {
			return false
		}
		if fwHelper.StringOrEmpty(config.MappingPath) != "/home/tione/notebook" {
			return false
		}
	}

	return true
}
