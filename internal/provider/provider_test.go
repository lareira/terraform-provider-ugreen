package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestProviderMetadata(t *testing.T) {
	var resp provider.MetadataResponse
	New("1.2.3")().Metadata(context.Background(), provider.MetadataRequest{}, &resp)

	if resp.TypeName != "ugreen" {
		t.Errorf("TypeName = %q, want ugreen", resp.TypeName)
	}
	if resp.Version != "1.2.3" {
		t.Errorf("Version = %q, want 1.2.3", resp.Version)
	}
}

func TestProviderSurfaces(t *testing.T) {
	p := New("test")()

	resources := p.Resources(context.Background())
	if len(resources) != 1 || resources[0]() == nil {
		t.Fatalf("resources = %d, want 1 non-nil factory", len(resources))
	}
	dataSources := p.DataSources(context.Background())
	if len(dataSources) != 1 || dataSources[0]() == nil {
		t.Fatalf("data sources = %d, want 1 non-nil factory", len(dataSources))
	}

	var _ resource.Resource = resources[0]()
	var _ datasource.DataSource = dataSources[0]()
}

func TestProviderSchemaAttributes(t *testing.T) {
	var resp provider.SchemaResponse
	New("test")().Schema(context.Background(), provider.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", resp.Diagnostics)
	}
	for _, attr := range []string{"host", "username", "password", "insecure_skip_verify", "certificate_fingerprint"} {
		if _, ok := resp.Schema.Attributes[attr]; !ok {
			t.Errorf("provider schema is missing %q", attr)
		}
	}
}

func TestUserResourceSchema(t *testing.T) {
	r := NewUserResource()
	var resp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", resp.Diagnostics)
	}
	required := map[string]bool{
		"id": true, "uid": true, "username": true, "password": true, "email": true,
		"description": true, "role": true, "enable_home_dir": true,
		"deny_change_password": true, "directory_quota": true,
		"directory_quota_unit": true, "expire_time": true, "groups": true,
	}
	for name := range required {
		if _, ok := resp.Schema.Attributes[name]; !ok {
			t.Errorf("ugreen_user schema is missing %q", name)
		}
	}
}
