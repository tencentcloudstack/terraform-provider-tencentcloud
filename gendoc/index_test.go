package main

import (
	"reflect"
	"testing"
)

const successDoc = `
Provider Data Sources
  tencentcloud_availability_zones

Auto Scaling(AS)
  Data Source
    tencentcloud_as_scaling_configs
    tencentcloud_as_scaling_groups


  Resource
    tencentcloud_as_scaling_config
    tencentcloud_as_scaling_group


Cloud Access Management(CAM)
  Data Source
    tencentcloud_cam_group_memberships
    tencentcloud_cam_group_policy_attachments


  Resource
    tencentcloud_cam_role
    tencentcloud_cam_role_policy_attachment

`

func TestGetIndex(t *testing.T) {
	type args struct {
		doc string
	}
	tests := []struct {
		name    string
		args    args
		want    []Product
		wantErr bool
	}{
		{
			name: "success",
			args: args{
				doc: successDoc,
			},
			want: []Product{
				{
					Name: "Provider Data Sources",
					DataSources: []string{
						"tencentcloud_availability_zones",
					},
				},
				{
					Name: "Auto Scaling(AS)",
					DataSources: []string{
						"tencentcloud_as_scaling_configs",
						"tencentcloud_as_scaling_groups",
					},
					Resources: []string{
						"tencentcloud_as_scaling_config",
						"tencentcloud_as_scaling_group",
					},
				},
				{
					Name: "Cloud Access Management(CAM)",
					DataSources: []string{
						"tencentcloud_cam_group_memberships",
						"tencentcloud_cam_group_policy_attachments",
					},
					Resources: []string{
						"tencentcloud_cam_role",
						"tencentcloud_cam_role_policy_attachment",
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetIndex(tt.args.doc)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetIndex() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetIndex() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInIndex(t *testing.T) {
	prods := []Product{
		{
			Name:      "TDSQL Boundless(tdmysql)",
			Resources: []string{"tencentcloud_tdmysql_db_instance"},
			Actions:   []string{"tencentcloud_tdmysql_action"},
		},
	}

	cases := []struct {
		name  string
		dtype fwDocType
		want  bool
	}{
		{"listed resource", fwResource, true},
		{"listed action", fwAction, true},
		{"removed resource", fwResource, false},
		{"resource name under another type", fwDataSrc, false},
		{"removed action", fwAction, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			lookup := "tencentcloud_tdmysql_db_instance"
			if c.dtype == fwAction {
				lookup = "tencentcloud_tdmysql_action"
			}
			if c.name == "removed resource" {
				lookup = "tencentcloud_tdmysql_clone_instance"
			}
			if c.name == "removed action" {
				lookup = "tencentcloud_tdmysql_clone_instance"
			}
			if got := inIndex(prods, lookup, c.dtype); got != c.want {
				t.Errorf("inIndex(%q, %s) = %v, want %v", lookup, c.dtype, got, c.want)
			}
		})
	}
}
