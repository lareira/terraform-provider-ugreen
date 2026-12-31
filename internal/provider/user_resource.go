package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/lareira/ugreen-go/client"
	"github.com/lareira/ugreen-go/users"
)

// Ensure UserResource satisfies the resource interfaces.
var _ resource.Resource = &UserResource{}
var _ resource.ResourceWithImportState = &UserResource{}

// UserResource manages one local UGOS account.
type UserResource struct {
	client *client.Client
}

// userResourceModel maps the ugreen_user resource to Go types.
type userResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	UID                types.Int64  `tfsdk:"uid"`
	Username           types.String `tfsdk:"username"`
	Password           types.String `tfsdk:"password"`
	Email              types.String `tfsdk:"email"`
	Description        types.String `tfsdk:"description"`
	Role               types.String `tfsdk:"role"`
	EnableHomeDir      types.Bool   `tfsdk:"enable_home_dir"`
	DenyChangePassword types.Bool   `tfsdk:"deny_change_password"`
	DirectoryQuota     types.Int64  `tfsdk:"directory_quota"`
	DirectoryQuotaUnit types.String `tfsdk:"directory_quota_unit"`
	ExpireTime         types.Int64  `tfsdk:"expire_time"`
	Groups             types.Set    `tfsdk:"groups"`
}

// NewUserResource returns the ugreen_user resource.
func NewUserResource() resource.Resource {
	return &UserResource{}
}

// Metadata sets the resource type name.
func (r *UserResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

// Schema describes the account fields the NAS API exposes.
func (r *UserResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a local UGOS user account. Destroying the resource deletes the account; the " +
			"API does not remove its personal folder or files.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "The account uid, as a string (Terraform's resource id).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"uid": schema.Int64Attribute{
				Computed:      true,
				Description:   "The account uid assigned by the NAS.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"username": schema.StringAttribute{
				Required:      true,
				Description:   "Login name. The API cannot rename an account, so changing this replaces it.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"password": schema.StringAttribute{
				Optional:  true,
				Computed:  true,
				Sensitive: true,
				Description: "Account password. Required on create; leave it unset on update to keep the current " +
					"password. The SDK seals it per request and runs the NAS password-policy validator first.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"email": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "Email address. The NAS masks other accounts' addresses on read; when it does, the " +
					"configured value stays in state so no spurious diff appears.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"description": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "Free-form description.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"role": schema.StringAttribute{
				Optional:    true,
				Default:     stringdefault.StaticString(users.RoleUser),
				Description: "Account role: `admin` or `users` (the default).",
				Validators:  []validator.String{stringvalidator.OneOf(users.RoleAdmin, users.RoleUser)},
			},
			"enable_home_dir": schema.BoolAttribute{
				Optional:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Create the account's personal folder.",
			},
			"deny_change_password": schema.BoolAttribute{
				Optional:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Forbid the account from changing its own password.",
			},
			"directory_quota": schema.Int64Attribute{
				Optional:    true,
				Default:     int64default.StaticInt64(0),
				Description: "Personal folder quota, in `directory_quota_unit` units. 0 means unlimited.",
			},
			"directory_quota_unit": schema.StringAttribute{
				Optional:    true,
				Default:     stringdefault.StaticString("GB"),
				Description: "Unit of `directory_quota`: `MB`, `GB` (the default), or `TB`.",
				Validators:  []validator.String{stringvalidator.OneOf("MB", "GB", "TB")},
			},
			"expire_time": schema.Int64Attribute{
				Optional:      true,
				Computed:      true,
				Description:   "Account expiry as Unix seconds; 0 or unset means it never expires.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"groups": schema.SetAttribute{
				Optional:      true,
				Computed:      true,
				ElementType:   types.StringType,
				Description:   "Groups the account belongs to. The NAS assigns the role's built-in group itself; those memberships are reported here as computed values.",
				PlanModifiers: []planmodifier.Set{setSubsetKeepsState()},
			},
		},
	}
}

// Configure receives the logged-in client from the provider.
func (r *UserResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected resource configure type",
			fmt.Sprintf("expected *client.Client, got %T", req.ProviderData))
		return
	}
	r.client = c
}

// Create creates the account and stores the uid the NAS assigns.
func (r *UserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan userResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.Password.IsUnknown() || plan.Password.IsNull() || plan.Password.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(path.Root("password"), "Missing password",
			"A password is required when creating an account.")
		return
	}

	create := users.CreateRequest{
		Username:      plan.Username.ValueString(),
		Password:      plan.Password.ValueString(),
		Email:         plan.Email.ValueString(),
		Description:   plan.Description.ValueString(),
		Role:          plan.Role.ValueString(),
		Groups:        groupNames(plan.Groups),
		EnableHomeDir: plan.EnableHomeDir.ValueBool(),
		DenyChangePwd: plan.DenyChangePassword.ValueBool(),
		DirQuota:      plan.DirectoryQuota.ValueInt64(),
		Unit:          quotaUnit(plan.DirectoryQuotaUnit.ValueString()),
	}
	uid, err := users.Create(ctx, r.client, create)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create the NAS user", client.ErrorString(err))
		return
	}

	plan.ID = types.StringValue(strconv.Itoa(uid))
	plan.UID = types.Int64Value(int64(uid))
	refreshed, exists, err := r.refresh(ctx, uid, plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read the created NAS user", client.ErrorString(err))
		return
	}
	if !exists {
		resp.Diagnostics.AddError("Created NAS user not found",
			"The NAS accepted the create request but the account was not returned by the user endpoint.")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &refreshed)...)
}

// Read refreshes the account from the NAS.
func (r *UserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state userResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	uid, err := strconv.Atoi(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid account id", err.Error())
		return
	}
	refreshed, exists, err := r.refresh(ctx, uid, state)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read the NAS user", client.ErrorString(err))
		return
	}
	if !exists {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &refreshed)...)
}

// Update applies a read-modify-write edit: the NAS endpoint replaces the
// whole account, so the current values are read back first and only the
// managed fields are overlaid.
func (r *UserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan userResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	uid, err := strconv.Atoi(plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid account id", err.Error())
		return
	}

	current, err := users.Get(ctx, r.client, uid)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read the NAS user", client.ErrorString(err))
		return
	}
	update := users.UpdateRequestFromUser(*current)
	update.Username = plan.Username.ValueString()
	update.Role = plan.Role.ValueString()
	update.EnableHomeDir = plan.EnableHomeDir.ValueBool()
	update.DenyChangePwd = plan.DenyChangePassword.ValueBool()
	update.DirQuota = plan.DirectoryQuota.ValueInt64()
	update.Unit = quotaUnit(plan.DirectoryQuotaUnit.ValueString())
	if !plan.Groups.IsUnknown() && !plan.Groups.IsNull() {
		var groups []string
		resp.Diagnostics.Append(plan.Groups.ElementsAs(ctx, &groups, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		update.Groups = groups
	}
	if !plan.Email.IsUnknown() && !plan.Email.IsNull() {
		update.Email = plan.Email.ValueString()
	}
	if !plan.Description.IsUnknown() && !plan.Description.IsNull() {
		update.Description = plan.Description.ValueString()
	}
	if !plan.Password.IsUnknown() && !plan.Password.IsNull() {
		update.Password = plan.Password.ValueString()
	}
	if !plan.ExpireTime.IsUnknown() && !plan.ExpireTime.IsNull() {
		update.ExpireTime = plan.ExpireTime.ValueInt64()
	}

	if err := users.Update(ctx, r.client, uid, update); err != nil {
		resp.Diagnostics.AddError("Unable to update the NAS user", client.ErrorString(err))
		return
	}
	refreshed, exists, err := r.refresh(ctx, uid, plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read the updated NAS user", client.ErrorString(err))
		return
	}
	if !exists {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &refreshed)...)
}

// Delete removes the account. The SDK seals the login password into the
// password-protected delete request.
func (r *UserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state userResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	uid, err := strconv.Atoi(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid account id", err.Error())
		return
	}
	if err := users.Delete(ctx, r.client, uid); err != nil {
		var notFound *client.NotFoundError
		if errors.As(err, &notFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Unable to delete the NAS user", client.ErrorString(err))
		return
	}
	resp.State.RemoveResource(ctx)
}

// ImportState imports an account by uid, e.g. `terraform import ugreen_user.bob 1000`.
func (r *UserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	uid, err := strconv.Atoi(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import id",
			"Use the account uid, e.g. `terraform import ugreen_user.bob 1000`.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(strconv.Itoa(uid)))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("uid"), types.Int64Value(int64(uid)))...)
}

// refresh reads the account and maps it onto the model. A missing account
// reports exists=false so the caller can drop it from state.
func (r *UserResource) refresh(ctx context.Context, uid int, prior userResourceModel) (userResourceModel, bool, error) {
	u, err := users.Get(ctx, r.client, uid)
	if err != nil {
		var notFound *client.NotFoundError
		if errors.As(err, &notFound) {
			return prior, false, nil
		}
		return prior, true, err
	}
	return userToModel(*u, prior), true, nil
}

// userToModel maps an account onto the resource model. The NAS never returns
// the password, so the configured value is kept; a masked email keeps the
// configured value too (see preferredEmail).
func userToModel(u users.User, prior userResourceModel) userResourceModel {
	m := prior
	m.ID = types.StringValue(strconv.Itoa(u.UID))
	m.UID = types.Int64Value(int64(u.UID))
	m.Username = types.StringValue(u.Username)
	m.Email = preferredEmail(types.StringValue(u.Email), prior.Email)
	m.Description = stringOrNull(u.Description)
	m.Role = types.StringValue(u.Role)
	m.EnableHomeDir = types.BoolValue(u.EnableHomeDir)
	m.DenyChangePassword = types.BoolValue(u.DenyChangePwd)
	m.DirectoryQuota = types.Int64Value(u.DirQuota)
	m.DirectoryQuotaUnit = types.StringValue(quotaUnitName(u.Unit))
	m.ExpireTime = types.Int64Value(u.ExpireTime)
	m.Groups = groupsValue(u.GroupNames())
	return m
}

// groupNames extracts the planned group names in order.
func groupNames(set types.Set) []string {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}
	out := make([]string, 0, len(set.Elements()))
	for _, elem := range set.Elements() {
		if s, ok := elem.(types.String); ok && !s.IsNull() && !s.IsUnknown() {
			out = append(out, s.ValueString())
		}
	}
	return out
}

// groupsValue maps group names to a Terraform set.
func groupsValue(names []string) types.Set {
	if names == nil {
		names = []string{}
	}
	set, _ := types.SetValueFrom(context.Background(), types.StringType, names)
	return set
}
