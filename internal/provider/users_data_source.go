package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/lareira/ugreen-go/client"
	"github.com/lareira/ugreen-go/users"
)

// Ensure UsersDataSource satisfies the data source interfaces.
var _ datasource.DataSource = &UsersDataSource{}

// UsersDataSource lists the NAS's local accounts.
type UsersDataSource struct {
	client *client.Client
}

// usersDataSourceModel maps the ugreen_users data source to Go types.
type usersDataSourceModel struct {
	Users []userSummaryModel `tfsdk:"users"`
}

// userSummaryModel is one row of the listing.
type userSummaryModel struct {
	UID            types.Int64  `tfsdk:"uid"`
	Username       types.String `tfsdk:"username"`
	Nickname       types.String `tfsdk:"nickname"`
	Description    types.String `tfsdk:"description"`
	Role           types.String `tfsdk:"role"`
	Email          types.String `tfsdk:"email"`
	EnableHomeDir  types.Bool   `tfsdk:"enable_home_dir"`
	DirectoryQuota types.Int64  `tfsdk:"directory_quota"`
	Groups         types.Set    `tfsdk:"groups"`
}

// NewUsersDataSource returns the ugreen_users data source.
func NewUsersDataSource() datasource.DataSource {
	return &UsersDataSource{}
}

// Metadata sets the data source type name.
func (d *UsersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_users"
}

// Schema describes the listing: one computed row per local account.
func (d *UsersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists the local user accounts on the NAS, as the Control Panel's User Management page shows them.",
		Attributes: map[string]schema.Attribute{
			"users": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"uid":             schema.Int64Attribute{Computed: true, Description: "Account uid."},
						"username":        schema.StringAttribute{Computed: true, Description: "Login name."},
						"nickname":        schema.StringAttribute{Computed: true, Description: "Display name."},
						"description":     schema.StringAttribute{Computed: true, Description: "Free-form description."},
						"role":            schema.StringAttribute{Computed: true, Description: "`admin` or `users`."},
						"email":           schema.StringAttribute{Computed: true, Description: "Email address, possibly masked by the NAS."},
						"enable_home_dir": schema.BoolAttribute{Computed: true, Description: "Whether the account has a personal folder."},
						"directory_quota": schema.Int64Attribute{Computed: true, Description: "Personal folder quota in the NAS's unit; 0 means unlimited."},
						"groups": schema.SetAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Groups the account belongs to, including the role's built-in group.",
						},
					},
				},
			},
		},
	}
}

// Configure receives the logged-in client from the provider.
func (d *UsersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected data source configure type",
			fmt.Sprintf("expected *client.Client, got %T", req.ProviderData))
		return
	}
	d.client = c
}

// Read lists the accounts.
func (d *UsersDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	accounts, err := users.List(ctx, d.client)
	if err != nil {
		resp.Diagnostics.AddError("Unable to list the NAS users", client.ErrorString(err))
		return
	}

	state := usersDataSourceModel{Users: make([]userSummaryModel, 0, len(accounts))}
	for _, u := range accounts {
		state.Users = append(state.Users, userSummaryModel{
			UID:            types.Int64Value(int64(u.UID)),
			Username:       types.StringValue(u.Username),
			Nickname:       types.StringValue(u.Nickname),
			Description:    stringOrNull(u.Description),
			Role:           types.StringValue(u.Role),
			Email:          types.StringValue(u.Email),
			EnableHomeDir:  types.BoolValue(u.EnableHomeDir),
			DirectoryQuota: types.Int64Value(u.DirQuota),
			Groups:         groupsValue(u.GroupNames()),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
