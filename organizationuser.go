// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package llamacloudadmin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/run-llama/llamacloud-admin-go/internal/apijson"
	"github.com/run-llama/llamacloud-admin-go/internal/apiquery"
	shimjson "github.com/run-llama/llamacloud-admin-go/internal/encoding/json"
	"github.com/run-llama/llamacloud-admin-go/internal/requestconfig"
	"github.com/run-llama/llamacloud-admin-go/option"
	"github.com/run-llama/llamacloud-admin-go/packages/pagination"
	"github.com/run-llama/llamacloud-admin-go/packages/param"
	"github.com/run-llama/llamacloud-admin-go/packages/respjson"
)

// OrganizationUserService contains methods and other services that help with
// interacting with the llama-cloud-admin API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOrganizationUserService] method instead.
type OrganizationUserService struct {
	options []option.RequestOption
}

// NewOrganizationUserService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewOrganizationUserService(opts ...option.RequestOption) (r OrganizationUserService) {
	r = OrganizationUserService{}
	r.options = opts
	return
}

// Remove users from an organization.
func (r *OrganizationUserService) Delete(ctx context.Context, memberUserID string, params OrganizationUserDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if params.OrganizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return err
	}
	if memberUserID == "" {
		err = errors.New("missing required member_user_id parameter")
		return err
	}
	path := fmt.Sprintf("api/v1/organizations/%s/users/%s", params.OrganizationID, url.PathEscape(memberUserID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, params, nil, opts...)
	return err
}

// Add a user to an organization.
func (r *OrganizationUserService) Add(ctx context.Context, organizationID string, body OrganizationUserAddParams, opts ...option.RequestOption) (res *[]OrganizationMember, err error) {
	opts = slices.Concat(r.options, opts)
	if organizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v1/organizations/%s/users", organizationID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Add a user to a project.
//
// Deprecated: grant the member a project role with
// `POST /api/v2/organizations/{organization_id}/grants`, which takes the role
// explicitly. It returns 409 when they already hold a role on the project (change
// that grant with `PUT …/grants/{grant_id}`), 404 for someone not yet in the
// organization (add them first), and 400 for your own access.
//
// Deprecated: Use `client.organizations.grants.create()` with an explicit role; it
// returns 409 if they already hold a project role (update that grant instead)
func (r *OrganizationUserService) AddToProject(ctx context.Context, userID string, params OrganizationUserAddToProjectParams, opts ...option.RequestOption) (res *OrganizationUserAddToProjectResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if params.OrganizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	if userID == "" {
		err = errors.New("missing required user_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v1/organizations/%s/users/%s/projects", params.OrganizationID, url.PathEscape(userID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Assign a role to a user in an organization, optionally limited to some of its
// projects.
//
// Deprecated: to change one role, use
// `PUT /api/v2/organizations/{organization_id}/grants/{grant_id}` (or
// `POST …/grants` on a scope where they hold no role). To set everything a member
// holds, use `PUT …/users/{user_id}/access`, which replaces their project roles
// too, where this route with no `project_ids` kept them. Both take only `admin`
// and `viewer_v2`, and return 404 for someone with no access to the organization
// yet (add them first).
//
// Deprecated: Use `client.organizations.grants.update()` for a role they hold,
// `grants.create()` on a scope where they hold none, or `users.setAccess()` to
// replace everything they hold, project roles included
func (r *OrganizationUserService) AssignRole(ctx context.Context, organizationID string, body OrganizationUserAssignRoleParams, opts ...option.RequestOption) (res *UserOrganizationRole, err error) {
	opts = slices.Concat(r.options, opts)
	if organizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v1/organizations/%s/users/roles", organizationID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Get all users in an organization. Requires a role on the organization, and
// rejects project-scoped API keys.
//
// Deprecated: use `GET /api/v2/organizations/{organization_id}/users`, which is
// paginated. This one collapses grants to members in memory after reading up to
// 10,000 of them, so a large organization silently loses members.
//
// Deprecated: deprecated
func (r *OrganizationUserService) ListMembers(ctx context.Context, organizationID string, opts ...option.RequestOption) (res *[]OrganizationMember, err error) {
	opts = slices.Concat(r.options, opts)
	if organizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v1/organizations/%s/users", organizationID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List all projects for a user in an organization. Requires org admin, and rejects
// project-scoped API keys.
//
// Deprecated: use
// `GET /api/v2/organizations/{organization_id}/users/{user_id}/projects`, which is
// paginated. To list your own projects, use `GET /api/v2/projects`.
//
// Deprecated: Use `client.organizations.users.queryProjects()`, which requires org
// admin; to list your own projects, use `client.projects.list()`
func (r *OrganizationUserService) ListProjects(ctx context.Context, userID string, query OrganizationUserListProjectsParams, opts ...option.RequestOption) (res *[]OrganizationUserListProjectsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if query.OrganizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	if userID == "" {
		err = errors.New("missing required user_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v1/organizations/%s/users/%s/projects", query.OrganizationID, url.PathEscape(userID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List the projects a member of this organization can reach, newest first.
//
// Requires org admin, and rejects project-scoped API keys. To list your own
// projects, use `GET /api/v2/projects`.
func (r *OrganizationUserService) QueryProjects(ctx context.Context, userID string, params OrganizationUserQueryProjectsParams, opts ...option.RequestOption) (res *pagination.PaginatedCursor[Project], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.OrganizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	if userID == "" {
		err = errors.New("missing required user_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/organizations/%s/users/%s/projects", params.OrganizationID, url.PathEscape(userID))
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, params, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// List the projects a member of this organization can reach, newest first.
//
// Requires org admin, and rejects project-scoped API keys. To list your own
// projects, use `GET /api/v2/projects`.
func (r *OrganizationUserService) QueryProjectsAutoPaging(ctx context.Context, userID string, params OrganizationUserQueryProjectsParams, opts ...option.RequestOption) *pagination.PaginatedCursorAutoPager[Project] {
	return pagination.NewPaginatedCursorAutoPager(r.QueryProjects(ctx, userID, params, opts...))
}

// Remove a user from a project.
//
// Deprecated: find the member's grant on the project with
// `GET /api/v2/organizations/{organization_id}/grants?user_id=…&project_id=…`,
// then `DELETE …/grants/{grant_id}`. Deleting a member's last grant returns 409
// (remove the member instead), and your own grant returns 400.
//
// Deprecated: Find the grant with `client.organizations.grants.list()`, then call
// `grants.delete()`; deleting a member's last grant returns 409 (remove the member
// instead)
func (r *OrganizationUserService) RemoveFromProject(ctx context.Context, projectID string, body OrganizationUserRemoveFromProjectParams, opts ...option.RequestOption) (res *OrganizationUserRemoveFromProjectResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if body.OrganizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	if body.UserID == "" {
		err = errors.New("missing required user_id parameter")
		return nil, err
	}
	if projectID == "" {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v1/organizations/%s/users/%s/projects/%s", body.OrganizationID, url.PathEscape(body.UserID), projectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Set every role a member holds in the organization, replacing the ones they hold
// now.
//
// The changes apply together or not at all. Returns the member's grants
// afterwards. Needs the `admin` role on the organization: other members get 404,
// as if it didn't exist, and a project-scoped API key gets 403.
func (r *OrganizationUserService) SetAccess(ctx context.Context, userID string, params OrganizationUserSetAccessParams, opts ...option.RequestOption) (res *MemberAccess, err error) {
	opts = slices.Concat(r.options, opts)
	if params.OrganizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	if userID == "" {
		err = errors.New("missing required user_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/organizations/%s/users/%s/access", params.OrganizationID, url.PathEscape(userID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// The grants a member holds in an organization after their access was set.
type MemberAccess struct {
	// The member's grants, newest first: one per role in the request, so at most 1001.
	Grants []Grant `json:"grants" api:"required"`
	// The member's user ID.
	UserID string `json:"user_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Grants      respjson.Field
		UserID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MemberAccess) RawJSON() string { return r.JSON.raw }
func (r *MemberAccess) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationUserAddToProjectResponse = any

// Schema for a project.
type OrganizationUserListProjectsResponse struct {
	// Unique identifier
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// The Organization ID the project is under.
	OrganizationID string `json:"organization_id" api:"required" format:"uuid"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Whether this project is the default project for the user.
	IsDefault bool `json:"is_default"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		Name           respjson.Field
		OrganizationID respjson.Field
		CreatedAt      respjson.Field
		IsDefault      respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationUserListProjectsResponse) RawJSON() string { return r.JSON.raw }
func (r *OrganizationUserListProjectsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationUserRemoveFromProjectResponse = any

type OrganizationUserDeleteParams struct {
	OrganizationID string `path:"organization_id" api:"required" format:"uuid" json:"-"`
	Body           []string
	paramObj
}

func (r OrganizationUserDeleteParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *OrganizationUserDeleteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationUserAddParams struct {
	Body []OrganizationUserAddParamsBody
	paramObj
}

func (r OrganizationUserAddParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *OrganizationUserAddParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request to add a user to an organization.
//
// The property ProjectIDs is required.
type OrganizationUserAddParamsBody struct {
	// The project IDs to add the user to.
	ProjectIDs []string `json:"project_ids,omitzero" api:"required" format:"uuid"`
	// The user's email address.
	Email param.Opt[string] `json:"email,omitzero" format:"email"`
	// The role ID to assign to the user. Deprecated: use `role`, which names the role.
	RoleID param.Opt[string] `json:"role_id,omitzero" format:"uuid"`
	// The user's ID.
	UserID param.Opt[string] `json:"user_id,omitzero"`
	// The role to give the user, by name. Set this or `role_id`, not both.
	//
	// Any of "admin", "viewer_v2".
	Role string `json:"role,omitzero"`
	paramObj
}

func (r OrganizationUserAddParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow OrganizationUserAddParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrganizationUserAddParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OrganizationUserAddParamsBody](
		"role", "admin", "viewer_v2",
	)
}

type OrganizationUserAddToProjectParams struct {
	OrganizationID string            `path:"organization_id" api:"required" format:"uuid" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [OrganizationUserAddToProjectParams]'s query parameters as
// `url.Values`.
func (r OrganizationUserAddToProjectParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type OrganizationUserAssignRoleParams struct {
	// The organization's ID.
	OrganizationID string `json:"organization_id" api:"required" format:"uuid"`
	// The role's ID.
	RoleID string `json:"role_id" api:"required" format:"uuid"`
	// The user's ID.
	UserID string `json:"user_id" api:"required"`
	// Projects to limit the role to. Empty: organization-wide, per-project roles
	// removed. Omitted: organization-wide, per-project roles kept.
	ProjectIDs []string `json:"project_ids,omitzero" format:"uuid"`
	paramObj
}

func (r OrganizationUserAssignRoleParams) MarshalJSON() (data []byte, err error) {
	type shadow OrganizationUserAssignRoleParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrganizationUserAssignRoleParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationUserListProjectsParams struct {
	OrganizationID string `path:"organization_id" api:"required" format:"uuid" json:"-"`
	paramObj
}

type OrganizationUserQueryProjectsParams struct {
	OrganizationID string `path:"organization_id" api:"required" format:"uuid" json:"-"`
	// Filter by an exact project name.
	Name param.Opt[string] `query:"name,omitzero" json:"-"`
	// Cursor from the previous page's `next_page_token`.
	PageToken param.Opt[string] `query:"page_token,omitzero" json:"-"`
	// Include `total_size`, the count of matching items. Adds latency, so leave it off
	// unless you need it.
	IncludeTotal param.Opt[bool] `query:"include_total,omitzero" json:"-"`
	// Number of items per page
	PageSize param.Opt[int64] `query:"page_size,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [OrganizationUserQueryProjectsParams]'s query parameters as
// `url.Values`.
func (r OrganizationUserQueryProjectsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type OrganizationUserRemoveFromProjectParams struct {
	OrganizationID string `path:"organization_id" api:"required" format:"uuid" json:"-"`
	UserID         string `path:"user_id" api:"required" json:"-"`
	paramObj
}

type OrganizationUserSetAccessParams struct {
	OrganizationID string `path:"organization_id" api:"required" format:"uuid" json:"-"`
	// The member's role on the organization, which covers its projects as the role
	// allows. Omit it to give project roles only.
	//
	// Any of "admin", "viewer_v2".
	OrganizationRole OrganizationUserSetAccessParamsOrganizationRole `json:"organization_role,omitzero"`
	// The member's role on each project, beside any organization role.
	ProjectRoles []OrganizationUserSetAccessParamsProjectRole `json:"project_roles,omitzero"`
	paramObj
}

func (r OrganizationUserSetAccessParams) MarshalJSON() (data []byte, err error) {
	type shadow OrganizationUserSetAccessParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrganizationUserSetAccessParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The member's role on the organization, which covers its projects as the role
// allows. Omit it to give project roles only.
type OrganizationUserSetAccessParamsOrganizationRole string

const (
	OrganizationUserSetAccessParamsOrganizationRoleAdmin    OrganizationUserSetAccessParamsOrganizationRole = "admin"
	OrganizationUserSetAccessParamsOrganizationRoleViewerV2 OrganizationUserSetAccessParamsOrganizationRole = "viewer_v2"
)

// A member's role on one project.
//
// The properties ProjectID, Role are required.
type OrganizationUserSetAccessParamsProjectRole struct {
	// The project's ID.
	ProjectID string `json:"project_id" api:"required" format:"uuid"`
	// The role on that project.
	//
	// Any of "admin", "viewer_v2".
	Role string `json:"role,omitzero" api:"required"`
	paramObj
}

func (r OrganizationUserSetAccessParamsProjectRole) MarshalJSON() (data []byte, err error) {
	type shadow OrganizationUserSetAccessParamsProjectRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrganizationUserSetAccessParamsProjectRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OrganizationUserSetAccessParamsProjectRole](
		"role", "admin", "viewer_v2",
	)
}
