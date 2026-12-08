package cam_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	tccam "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/services/cam"
)

// camUserV2Schema renders the resource schema once for the assertions below.
func camUserV2Schema(t *testing.T) schema.Schema {
	t.Helper()

	r := tccam.NewCamUserV2Resource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %v", resp.Diagnostics)
	}
	return resp.Schema
}

// TestCamUserV2Resource_Metadata validates the resource type name, which must
// stay in sync with the tencentcloud/framework/registry.go key.
func TestCamUserV2Resource_Metadata(t *testing.T) {
	r := tccam.NewCamUserV2Resource()

	resp := &resource.MetadataResponse{}
	r.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "tencentcloud"}, resp)

	if resp.TypeName != "tencentcloud_cam_user_v2" {
		t.Errorf("Metadata.TypeName = %q, want %q", resp.TypeName, "tencentcloud_cam_user_v2")
	}
}

// TestCamUserV2Resource_Schema_WriteOnlyPassword pins the write-only contract:
// password_wo must be Optional + Sensitive + WriteOnly and must NOT be Computed,
// because the framework rejects a write-only attribute that is also computed.
func TestCamUserV2Resource_Schema_WriteOnlyPassword(t *testing.T) {
	sch := camUserV2Schema(t)

	attr, ok := sch.Attributes["password_wo"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("password_wo is not a StringAttribute, got %T", sch.Attributes["password_wo"])
	}

	if !attr.Optional {
		t.Error("password_wo must be Optional")
	}
	if !attr.Sensitive {
		t.Error("password_wo must be Sensitive")
	}
	if !attr.WriteOnly {
		t.Error("password_wo must be WriteOnly: the whole point of the v2 resource")
	}
	if attr.Computed {
		t.Error("password_wo must not be Computed: WriteOnly + Computed is rejected by the framework")
	}
	if attr.Required {
		t.Error("password_wo must not be Required")
	}
	if attr.Default != nil {
		t.Error("password_wo must not have a default: Default + WriteOnly is rejected by the framework")
	}
}

// TestCamUserV2Resource_Schema_NoUnsupportedWriteOnlyUsage asserts that no other
// attribute is write-only and that the rotation counter and encryption outputs
// keep their declared shape.
func TestCamUserV2Resource_Schema_NoUnsupportedWriteOnlyUsage(t *testing.T) {
	sch := camUserV2Schema(t)

	for name, a := range sch.Attributes {
		sa, ok := a.(schema.StringAttribute)
		if !ok {
			continue
		}
		if sa.WriteOnly && name != "password_wo" {
			t.Errorf("attribute %q is unexpectedly write-only", name)
		}
	}

	if v, ok := sch.Attributes["password_wo_version"].(schema.Int64Attribute); !ok || !v.Optional {
		t.Errorf("password_wo_version must be an optional Int64 attribute, got %T", sch.Attributes["password_wo_version"])
	}

	if v, ok := sch.Attributes["password"].(schema.StringAttribute); !ok || !v.Optional || !v.Computed || !v.Sensitive {
		t.Errorf("password must be an Optional+Computed Sensitive StringAttribute, got %T", sch.Attributes["password"])
	}

	for _, name := range []string{"secret_id", "secret_key"} {
		v, ok := sch.Attributes[name].(schema.StringAttribute)
		if !ok || !v.Computed || !v.Sensitive {
			t.Errorf("%s must be a Computed Sensitive StringAttribute, got %T", name, sch.Attributes[name])
		}
		if v.WriteOnly {
			t.Errorf("%s must not be write-only: it is a create-time OUTPUT, not an input", name)
		}
	}

	for _, name := range []string{"encrypted_secret_key", "key_fingerprint"} {
		if v, ok := sch.Attributes[name].(schema.StringAttribute); !ok || !v.Computed {
			t.Errorf("%s must be a Computed StringAttribute, got %T", name, sch.Attributes[name])
		}
	}

	if v, ok := sch.Attributes["pgp_key"].(schema.StringAttribute); !ok || !v.Optional {
		t.Errorf("pgp_key must be an optional StringAttribute, got %T", sch.Attributes["pgp_key"])
	}
}

// TestCamUserV2Resource_Schema_NoWriteOnlyInStateShape guards against a
// write-only attribute leaking into the type Terraform round-trips in
// plan/state: the framework nullifies it, so it must be present but nullable.
func TestCamUserV2Resource_Schema_NoWriteOnlyInStateShape(t *testing.T) {
	sch := camUserV2Schema(t)

	objType, ok := sch.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is not an object type")
	}

	pwType, ok := objType.AttributeTypes["password_wo"]
	if !ok {
		t.Fatal("password_wo missing from the object type")
	}
	if !pwType.Is(tftypes.String) {
		t.Errorf("password_wo type = %s, want string", pwType)
	}
}

// TestCamUserV2Resource_ConfigValidators ensures the password / password_wo
// conflict guard is registered.
func TestCamUserV2Resource_ConfigValidators(t *testing.T) {
	r := tccam.NewCamUserV2Resource()

	withValidators, ok := r.(resource.ResourceWithConfigValidators)
	if !ok {
		t.Fatal("CamUserV2Resource must implement resource.ResourceWithConfigValidators")
	}

	validators := withValidators.ConfigValidators(context.Background())
	if len(validators) == 0 {
		t.Fatal("expected at least one config validator (password / password_wo conflict)")
	}
}
