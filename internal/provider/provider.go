// Package provider implements the Terraform provider for UGREEN NAS
// devices running UGOS Pro, backed by the ugreen-go SDK.
package provider

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/lareira/ugreen-go/client"
)

// Ensure UgreenProvider satisfies the provider interfaces.
var _ provider.Provider = &UgreenProvider{}

// UgreenProvider is the Terraform provider implementation.
type UgreenProvider struct {
	version string
}

// UgreenProviderModel maps the provider block to Go types.
type UgreenProviderModel struct {
	Host                   types.String `tfsdk:"host"`
	Username               types.String `tfsdk:"username"`
	Password               types.String `tfsdk:"password"`
	InsecureSkipVerify     types.Bool   `tfsdk:"insecure_skip_verify"`
	CertificateFingerprint types.String `tfsdk:"certificate_fingerprint"`
}

// New returns the provider factory used by the plugin server and tests.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &UgreenProvider{version: version}
	}
}

// Metadata sets the provider type name and version.
func (p *UgreenProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "ugreen"
	resp.Version = p.version
}

// Schema declares the provider configuration: the NAS endpoint and the
// credentials used for every operation. Each attribute falls back to the
// matching UGREEN_* environment variable, so the same variables drive the
// ugreen CLI and the ugreen-mcp server.
func (p *UgreenProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage a UGREEN NAS (UGOS Pro) through its undocumented web API. " +
			"The API is reverse-engineered and unsupported by UGREEN: firmware updates can change it.",
		Attributes: map[string]schema.Attribute{
			"host": schema.StringAttribute{
				Optional: true,
				Description: "NAS host or base URL, e.g. `192.0.2.20` or `https://nas.local:9443`. " +
					"Defaults to `UGREEN_HOST`.",
			},
			"username": schema.StringAttribute{
				Optional: true,
				Description: "NAS account to authenticate as. " +
					"Defaults to `UGREEN_USER` (or `UGREEN_USERNAME`).",
			},
			"password": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				Description: "Password of the NAS account. The SDK seals it per request. " +
					"Defaults to `UGREEN_PASSWORD`.",
			},
			"insecure_skip_verify": schema.BoolAttribute{
				Optional: true,
				Description: "Skip TLS certificate verification, for a self-signed NAS certificate. " +
					"A `certificate_fingerprint` is stricter and wins over this. Defaults to `UGREEN_INSECURE`.",
			},
			"certificate_fingerprint": schema.StringAttribute{
				Optional: true,
				Description: "Pin the NAS leaf certificate by its SHA-256 fingerprint (hex, colons optional). " +
					"A mismatch fails the connection instead of falling back. Defaults to `UGREEN_CERT_FINGERPRINT`.",
			},
		},
	}
}

// Configure builds the shared SDK client and logs in once per provider
// instance. The client re-authenticates automatically on session expiry
// (UGOS code 1024), single-flight, so resources do not handle re-login.
func (p *UgreenProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data UgreenProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	host := firstNonEmpty(data.Host.ValueString(), os.Getenv("UGREEN_HOST"))
	username := firstNonEmpty(data.Username.ValueString(), os.Getenv("UGREEN_USER"), os.Getenv("UGREEN_USERNAME"))
	password := firstNonEmpty(data.Password.ValueString(), os.Getenv("UGREEN_PASSWORD"))
	insecure := data.InsecureSkipVerify.ValueBool()
	if data.InsecureSkipVerify.IsNull() {
		insecure = envBool("UGREEN_INSECURE")
	}
	fingerprint := firstNonEmpty(data.CertificateFingerprint.ValueString(), os.Getenv("UGREEN_CERT_FINGERPRINT"))

	missing := false
	for _, field := range []struct{ attr, value string }{
		{"host", host},
		{"username", username},
		{"password", password},
	} {
		if field.value == "" {
			missing = true
			resp.Diagnostics.AddAttributeError(
				path.Root(field.attr),
				"Missing "+field.attr,
				fmt.Sprintf("Set the %s attribute in the provider block or the matching UGREEN_* environment variable.", field.attr),
			)
		}
	}
	if missing {
		return
	}

	opts := []client.Option{}
	if fp := normalizeFingerprint(fingerprint); fp != "" {
		opts = append(opts, client.WithPinnedFingerprint(fp))
	} else if insecure {
		opts = append(opts, client.WithInsecureSkipVerify())
	}

	c, err := client.New(host, opts...)
	if err != nil {
		resp.Diagnostics.AddError("Invalid provider configuration", err.Error())
		return
	}
	if _, err := c.Login(ctx, username, password); err != nil {
		resp.Diagnostics.AddError("Unable to authenticate with the NAS", client.ErrorString(err))
		return
	}

	resp.DataSourceData = c
	resp.ResourceData = c
}

// DataSources returns the provider's data sources.
func (p *UgreenProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewUsersDataSource,
	}
}

// Resources returns the provider's resources.
func (p *UgreenProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewUserResource,
	}
}

// firstNonEmpty returns the first non-empty, trimmed value.
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

// envBool reads a boolean environment variable; anything but "1", "true",
// or "yes" (case-insensitive) is false.
func envBool(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes":
		return true
	}
	return false
}

// normalizeFingerprint strips the separators people copy from the CLI or
// a browser so "AA:BB:…" and "aabb…" both reach the SDK as 64 hex chars.
func normalizeFingerprint(fp string) string {
	fp = strings.ToLower(fp)
	fp = strings.NewReplacer(":", "", " ", "", "-", "").Replace(fp)
	return fp
}
