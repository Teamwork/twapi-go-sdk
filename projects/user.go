package projects

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	twapi "github.com/teamwork/twapi-go-sdk"
)

var (
	_ twapi.HTTPRequester = (*UserCreateRequest)(nil)
	_ twapi.HTTPResponser = (*UserCreateResponse)(nil)
	_ twapi.HTTPRequester = (*UserBulkCreateRequest)(nil)
	_ twapi.HTTPResponser = (*UserBulkCreateResponse)(nil)
	_ twapi.HTTPRequester = (*UserUpdateRequest)(nil)
	_ twapi.HTTPResponser = (*UserUpdateResponse)(nil)
	_ twapi.HTTPRequester = (*UserDeleteRequest)(nil)
	_ twapi.HTTPResponser = (*UserDeleteResponse)(nil)
	_ twapi.HTTPRequester = (*UserGetRequest)(nil)
	_ twapi.HTTPResponser = (*UserGetResponse)(nil)
	_ twapi.HTTPRequester = (*UserGetMeRequest)(nil)
	_ twapi.HTTPResponser = (*UserGetMeResponse)(nil)
	_ twapi.HTTPRequester = (*UserListRequest)(nil)
	_ twapi.HTTPResponser = (*UserListResponse)(nil)
)

// UserType identifies the type of a user.
type UserType string

// Supported user types. Only types currently surfaced by the SDK are
// exposed.
const (
	UserTypeAccount      UserType = "account"
	UserTypeCollaborator UserType = "collaborator"
	UserTypeContact      UserType = "contact"
)

// User is an individual who has access to one or more projects within a
// Teamwork site, typically as a team member, collaborator, or administrator.
// Users can be assigned tasks, participate in discussions, log time, share
// files, and interact with other members depending on their permission levels.
// Each user has a unique profile that defines their role, visibility, and
// access to features and project data. Users can belong to clients/companies or
// teams within the system, and their permissions can be customized to control
// what actions they can perform or what information they can see.
//
// More information can be found at:
// https://support.teamwork.com/projects/getting-started/people-overview
//
// sparsefields:gen
type User struct {
	// ID is the unique identifier of the user.
	ID int64 `json:"id"`

	// FirstName is the first name of the user.
	FirstName string `json:"firstName"`

	// LastName is the last name of the user.
	LastName string `json:"lastName"`

	// Title is the title of the user (e.g. "Senior Developer").
	Title *string `json:"title"`

	// Email is the email address of the user.
	Email string `json:"email"`

	// Admin indicates whether the user is an administrator.
	Admin bool `json:"isAdmin"`

	// Type is the type of user. Possible values are "account", "collaborator" or "contact".
	Type string `json:"type"`

	// Cost is the hourly cost, to your company, to employ this user.
	Cost *twapi.Money `json:"userCost"`

	// Rate is the individual's hourly rate. This is what you charge for someone's
	// time on a project.
	Rate *twapi.Money `json:"userRate"`

	// Company is the client/company the user belongs to.
	Company twapi.Relationship `json:"company"`

	// JobRoles are the job roles assigned to the user.
	JobRoles []twapi.Relationship `json:"jobRoles,omitempty"`

	// Skills are the skills assigned to the user.
	Skills []twapi.Relationship `json:"skills,omitempty"`

	// WorkingHour is the working hour scheme assigned to the user.
	WorkingHour *twapi.Relationship `json:"workingHour"`

	// LengthOfDay is the number of working hours in a day for the user.
	//
	// Deprecated: This field is deprecated and will be removed in future
	// versions. Use the WorkingHour relationship to retrieve detailed working
	// hour information.
	LengthOfDay float64 `json:"lengthOfDay"`

	// Deleted indicates whether the user has been deleted.
	Deleted bool `json:"deleted"`

	// CreatedBy is the user who created this user.
	CreatedBy *twapi.Relationship `json:"createdBy"`

	// CreatedAt is the date and time when the user was created.
	CreatedAt time.Time `json:"createdAt"`

	// UpdatedBy is the user who last updated this user.
	UpdatedBy *twapi.Relationship `json:"updatedBy"`

	// UpdatedAt is the date and time when the user was last updated.
	UpdatedAt *time.Time `json:"updatedAt"`

	// Profile is the user's public notes, as stored. It is only returned when
	// the request sets FullProfile in its filters.
	Profile *string `json:"profileText,omitempty"`

	// PrivateNotes is the user's private notes, as stored. It is only returned
	// when the request sets FullProfile in its filters, and only to members of
	// the site owner's company.
	PrivateNotes *string `json:"privateNotesText,omitempty"`
}

// UserMe represents an special type for the logged user.
type UserMe struct {
	User

	// SiteOwner indicates whether the user is the account owner. The site owner
	// has full control over the account and its settings.
	SiteOwner bool `json:"siteOwner"`

	// InOwnerCompany indicates whether the user is in the owner company. Users in
	// owner companies typically have different permissions.
	InOwnerCompany bool `json:"inOwnerCompany"`
}

// UserCreateRequest represents the request body for creating a new
// user.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/people/post-people-json
type UserCreateRequest struct {
	// FirstName is the first name of the user.
	FirstName string `json:"first-name"`

	// LastName is the last name of the user.
	LastName string `json:"last-name"`

	// Title is the title of the user (e.g. "Senior Developer").
	Title *string `json:"title,omitempty"`

	// Email is the email address of the user.
	Email string `json:"email-address"`

	// Admin indicates whether the user is an administrator. By default it is
	// false.
	Admin *bool `json:"administrator,omitempty"`

	// Type is the type of user. Possible values are "account", "collaborator" or
	// "contact". By default it is "account".
	Type *string `json:"user-type,omitempty"`

	// Company is the client/company the user belongs to. By default is the same
	// from the logged user creating the new user.
	CompanyID *int64 `json:"company-id,omitempty"`

	// Profile is the user's public notes, in Markdown. Everyone who can see the
	// user can read it.
	Profile *string `json:"profile,omitempty"`

	// PrivateNotes is the user's private notes, in Markdown. Only people in the
	// site owner's company can read them.
	PrivateNotes *string `json:"privateNotes,omitempty"`
}

// NewUserCreateRequest creates a new UserCreateRequest with the
// provided name in a specific project.
func NewUserCreateRequest(firstName, lastName, email string) UserCreateRequest {
	return UserCreateRequest{
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
	}
}

// HTTPRequest creates an HTTP request for the UserCreateRequest.
func (u UserCreateRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/people.json"

	payload := struct {
		User UserCreateRequest `json:"person"`
	}{User: u}

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(payload); err != nil {
		return nil, fmt.Errorf("failed to encode create user request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uri, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// UserCreateResponse represents the response body for creating a new
// user.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/people/post-people-json
type UserCreateResponse struct {
	// ID is the unique identifier of the created user.
	ID LegacyNumber `json:"id"`
}

// HandleHTTPResponse handles the HTTP response for the UserCreateResponse.
// If some unexpected HTTP status code is returned by the API, a twapi.HTTPError
// is returned.
func (u *UserCreateResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusCreated {
		return twapi.NewHTTPError(resp, "failed to create user")
	}
	if err := json.NewDecoder(resp.Body).Decode(u); err != nil {
		return fmt.Errorf("failed to decode create user response: %w", err)
	}
	if u.ID == 0 {
		return fmt.Errorf("create user response does not contain a valid identifier")
	}
	return nil
}

// UserCreate creates a new user using the provided request and returns
// the response.
func UserCreate(
	ctx context.Context,
	engine *twapi.Engine,
	req UserCreateRequest,
) (*UserCreateResponse, error) {
	return twapi.Execute[UserCreateRequest, *UserCreateResponse](ctx, engine, req)
}

// UserBulkCreateRequestUser is one user to create in a UserBulkCreateRequest.
type UserBulkCreateRequestUser struct {
	// FirstName is the first name of the user.
	FirstName string `json:"firstName"`

	// LastName is the last name of the user.
	LastName string `json:"lastName"`

	// Email is the email address of the user.
	Email string `json:"email"`

	// Title is the title of the user (e.g. "Senior Developer").
	Title *string `json:"title,omitempty"`

	// Admin indicates whether the user is an administrator. By default it is
	// false.
	Admin *bool `json:"isAdmin,omitempty"`

	// Type is the type of user. Use the UserType constants. By default it is
	// "account".
	Type *UserType `json:"userType,omitempty"`

	// CompanyID is the client/company the user belongs to. By default it is the
	// company of the logged user creating the new user.
	CompanyID *int64 `json:"companyId,omitempty"`

	// Profile is the user's public notes, in Markdown. Everyone who can see the
	// user can read it.
	Profile *string `json:"profile,omitempty"`

	// PrivateNotes is the user's private notes, in Markdown. Only people in the
	// site owner's company can read them. The API ignores the value, without an
	// error, unless the caller is in the site owner's company.
	PrivateNotes *string `json:"privateNotes,omitempty"`

	// SendInvite sends the user an invitation email when true. The field is
	// always sent, so the zero value creates the user without emailing them.
	// The API invites every user whose entry omits the field, which is why it
	// is not optional here.
	SendInvite bool `json:"sendInvite"`
}

// UserBulkCreateRequest represents the request body for creating many users
// in a single call, through POST /projects/api/v3/people/bulk.json.
type UserBulkCreateRequest struct {
	// Users is the list of users to create. The index of each entry is the
	// index the API uses to report a failure.
	Users []UserBulkCreateRequestUser `json:"people"`

	// PartialSuccess controls what happens when some entries cannot be
	// created. When true, the valid entries are created and each failure is
	// reported by index in UserBulkCreateResponse.Failed. When false, one bad
	// entry aborts the whole request and nothing is created. Set it explicitly
	// rather than relying on the API's default for an unset value.
	PartialSuccess *bool `json:"-"`
}

// NewUserBulkCreateRequest creates a new UserBulkCreateRequest for the
// provided users, with partial success enabled. No invitation email is sent
// unless an entry sets SendInvite.
func NewUserBulkCreateRequest(users []UserBulkCreateRequestUser) UserBulkCreateRequest {
	return UserBulkCreateRequest{
		Users:          users,
		PartialSuccess: new(true),
	}
}

// HTTPRequest creates an HTTP request for the UserBulkCreateRequest.
func (u UserBulkCreateRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	if len(u.Users) == 0 {
		return nil, fmt.Errorf("at least one user is required to bulk create users")
	}
	uri := server + "/projects/api/v3/people/bulk.json"

	type options struct {
		PartialSuccess *bool `json:"partialSuccess,omitempty"`
	}
	payload := struct {
		Users   []UserBulkCreateRequestUser `json:"people"`
		Options *options                    `json:"options,omitempty"`
	}{Users: u.Users}
	if u.PartialSuccess != nil {
		payload.Options = &options{PartialSuccess: u.PartialSuccess}
	}

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(payload); err != nil {
		return nil, fmt.Errorf("failed to encode bulk create users request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uri, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// UserBulkCreateFailure reports an entry of a UserBulkCreateRequest that was
// not created.
type UserBulkCreateFailure struct {
	// Index is the position of the entry in UserBulkCreateRequest.Users.
	Index int `json:"index"`

	// Errors are the reasons the entry was not created.
	Errors []twapi.V3Error `json:"errors"`
}

// UserBulkCreateResponse represents the response body for creating many
// users in a single call.
type UserBulkCreateResponse struct {
	// Users are the created users, in the order of their entries in the
	// request. Entries reported in Failed are skipped.
	Users []User `json:"people"`

	// Failed lists the entries that were not created, by request index. It is
	// only populated when partial success is enabled.
	Failed []UserBulkCreateFailure `json:"failed"`
}

// HandleHTTPResponse handles the HTTP response for the UserBulkCreateResponse.
// The API answers 201 when at least one user was created. When nothing was
// created it answers with an error status, returned as a twapi.HTTPError;
// UserBulkCreateFailures extracts the failed entries from it.
func (u *UserBulkCreateResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusCreated {
		return twapi.NewHTTPError(resp, "failed to bulk create users")
	}
	if err := json.NewDecoder(resp.Body).Decode(u); err != nil {
		return fmt.Errorf("failed to decode bulk create users response: %w", err)
	}
	return nil
}

// UserBulkCreateFailures extracts the failed entries from an error returned by
// UserBulkCreate when nothing was created. Each error the API reports for an
// entry carries the entry's index in meta.index; errors are grouped by that
// index, in the order the API returned them. It returns nil when err is not an
// API error or does not reference any entry.
func UserBulkCreateFailures(err error) []UserBulkCreateFailure {
	var httpErr *twapi.HTTPError
	if !errors.As(err, &httpErr) {
		return nil
	}
	var body struct {
		Errors []twapi.V3Error `json:"errors"`
	}
	if json.Unmarshal([]byte(httpErr.Details), &body) != nil {
		return nil
	}

	var failures []UserBulkCreateFailure
	position := make(map[int]int)
	for _, e := range body.Errors {
		rawIndex, ok := e.Meta["index"].(float64)
		if !ok {
			continue
		}
		index := int(rawIndex)
		if _, seen := position[index]; !seen {
			position[index] = len(failures)
			failures = append(failures, UserBulkCreateFailure{Index: index})
		}
		failures[position[index]].Errors = append(failures[position[index]].Errors, e)
	}
	return failures
}

// UserBulkCreate creates many users in a single API call. Invitation emails
// are only sent for entries that set SendInvite.
func UserBulkCreate(
	ctx context.Context,
	engine *twapi.Engine,
	req UserBulkCreateRequest,
) (*UserBulkCreateResponse, error) {
	return twapi.Execute[UserBulkCreateRequest, *UserBulkCreateResponse](ctx, engine, req)
}

// UserUpdateRequestPath contains the path parameters for updating a user.
type UserUpdateRequestPath struct {
	// ID is the unique identifier of the user to be updated.
	ID int64
}

// UserUpdateRequest represents the request body for updating a user. Besides
// the identifier, all other fields are optional. When a field is not provided,
// it will not be modified.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/people/put-people-id-json
type UserUpdateRequest struct {
	// Path contains the path parameters for the request.
	Path UserUpdateRequestPath `json:"-"`

	// FirstName is the first name of the user.
	FirstName *string `json:"first-name,omitempty"`

	// LastName is the last name of the user.
	LastName *string `json:"last-name,omitempty"`

	// Title is the title of the user (e.g. "Senior Developer").
	Title *string `json:"title,omitempty"`

	// Email is the email address of the user.
	Email *string `json:"email-address,omitempty"`

	// Admin indicates whether the user is an administrator. By default it is
	// false.
	Admin *bool `json:"administrator,omitempty"`

	// Type is the type of user. Possible values are "account", "collaborator" or
	// "contact". By default it is "account".
	Type *string `json:"user-type,omitempty"`

	// Company is the client/company the user belongs to. By default is the same
	// from the logged user creating the new user.
	CompanyID *int64 `json:"company-id,omitempty"`

	// SendInvite emails the user an invitation after the update, also when an
	// earlier one was accepted. Contacts are never invited, and the update
	// still succeeds.
	SendInvite *bool `json:"sendInvite,omitempty"`

	// Profile is the user's public notes, in Markdown. Everyone who can see the
	// user can read it. An empty string clears it.
	Profile *string `json:"profile,omitempty"`

	// PrivateNotes is the user's private notes, in Markdown. Only people in the
	// site owner's company can read them. The API ignores the value, without an
	// error, unless the caller is a site administrator, can manage people or is
	// in the site owner's company. An empty string clears the notes.
	PrivateNotes *string `json:"privateNotes,omitempty"`
}

// NewUserUpdateRequest creates a new UserUpdateRequest with the
// provided user ID. The ID is required to update a user.
func NewUserUpdateRequest(userID int64) UserUpdateRequest {
	return UserUpdateRequest{
		Path: UserUpdateRequestPath{
			ID: userID,
		},
	}
}

// HTTPRequest creates an HTTP request for the UserUpdateRequest.
func (u UserUpdateRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/people/" + strconv.FormatInt(u.Path.ID, 10) + ".json"

	payload := struct {
		User UserUpdateRequest `json:"person"`
	}{User: u}

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(payload); err != nil {
		return nil, fmt.Errorf("failed to encode update user request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uri, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// UserUpdateResponse represents the response body for updating a user.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/people/put-people-id-json
type UserUpdateResponse struct{}

// HandleHTTPResponse handles the HTTP response for the UserUpdateResponse.
// If some unexpected HTTP status code is returned by the API, a twapi.HTTPError
// is returned.
func (u *UserUpdateResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to update user")
	}
	if err := json.NewDecoder(resp.Body).Decode(u); err != nil {
		return fmt.Errorf("failed to decode update user response: %w", err)
	}
	return nil
}

// UserUpdate updates a user using the provided request and returns the
// response.
func UserUpdate(
	ctx context.Context,
	engine *twapi.Engine,
	req UserUpdateRequest,
) (*UserUpdateResponse, error) {
	return twapi.Execute[UserUpdateRequest, *UserUpdateResponse](ctx, engine, req)
}

// UserDeleteRequestPath contains the path parameters for deleting a user.
type UserDeleteRequestPath struct {
	// ID is the unique identifier of the user to be deleted.
	ID int64
}

// UserDeleteRequest represents the request body for deleting a user.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/people/delete-people-id-json
type UserDeleteRequest struct {
	// Path contains the path parameters for the request.
	Path UserDeleteRequestPath
}

// NewUserDeleteRequest creates a new UserDeleteRequest with the
// provided user ID.
func NewUserDeleteRequest(userID int64) UserDeleteRequest {
	return UserDeleteRequest{
		Path: UserDeleteRequestPath{
			ID: userID,
		},
	}
}

// HTTPRequest creates an HTTP request for the UserDeleteRequest.
func (u UserDeleteRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/people/" + strconv.FormatInt(u.Path.ID, 10) + ".json"

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, uri, nil)
	if err != nil {
		return nil, err
	}

	return req, nil
}

// UserDeleteResponse represents the response body for deleting a user.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/people/delete-people-id-json
type UserDeleteResponse struct{}

// HandleHTTPResponse handles the HTTP response for the UserDeleteResponse.
// If some unexpected HTTP status code is returned by the API, a twapi.HTTPError
// is returned.
func (u *UserDeleteResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to delete user")
	}
	if err := json.NewDecoder(resp.Body).Decode(u); err != nil {
		return fmt.Errorf("failed to decode delete user response: %w", err)
	}
	return nil
}

// UserDelete deletes a user using the provided request and returns the
// response.
func UserDelete(
	ctx context.Context,
	engine *twapi.Engine,
	req UserDeleteRequest,
) (*UserDeleteResponse, error) {
	return twapi.Execute[UserDeleteRequest, *UserDeleteResponse](ctx, engine, req)
}

// UserGetRequestPath contains the path parameters for loading a single user.
type UserGetRequestPath struct {
	// ID is the unique identifier of the user to be retrieved.
	ID int64 `json:"id"`
}

// UserGetRequestFilters contains the filters for loading a single user.
type UserGetRequestFilters struct {
	// FullProfile also returns the user's profile and, to members of the site
	// owner's company only, their private notes.
	FullProfile bool
}

func (u UserGetRequestFilters) apply(query url.Values) {
	if u.FullProfile {
		query.Set("fullProfile", "true")
	}
}

// UserGetRequest represents the request body for loading a single user.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/person/get-projects-api-v3-people-person-id-json
type UserGetRequest struct {
	// Path contains the path parameters for the request.
	Path UserGetRequestPath

	// Filters contains the filters for loading a single user.
	Filters UserGetRequestFilters

	// Fields restricts the attributes returned for the user. Each slot of
	// UserGetFields is a separate `fields[entity]=…` selection; populated
	// slots restrict the response, empty slots return the API default. Use the
	// generated UserField constants to ensure values match real attributes.
	Fields UserGetFields
}

// NewUserGetRequest creates a new UserGetRequest with the provided
// user ID. The ID is required to load a user.
func NewUserGetRequest(userID int64) UserGetRequest {
	return UserGetRequest{
		Path: UserGetRequestPath{
			ID: userID,
		},
	}
}

// HTTPRequest creates an HTTP request for the UserGetRequest.
func (u UserGetRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/projects/api/v3/people/" + strconv.FormatInt(u.Path.ID, 10) + ".json"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}

	query := req.URL.Query()
	u.Filters.apply(query)
	u.Fields.apply(query)
	req.URL.RawQuery = query.Encode()

	return req, nil
}

// UserGetResponse contains all the information related to a user.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/person/get-projects-api-v3-people-person-id-json
//
// sparsefields:get
type UserGetResponse struct {
	// Unlike most single-entity endpoints, this one does not accept the plural
	// entity key: `fields[people]` only filters the list envelope, while the
	// singular payload is filtered by `fields[person]`.
	//
	// sparsefields:key=person
	User User `json:"person"`
}

// HandleHTTPResponse handles the HTTP response for the UserGetResponse. If some
// unexpected HTTP status code is returned by the API, a twapi.HTTPError is
// returned.
func (u *UserGetResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to retrieve user")
	}

	if err := json.NewDecoder(resp.Body).Decode(u); err != nil {
		return fmt.Errorf("failed to decode retrieve user response: %w", err)
	}
	return nil
}

// UserGet retrieves a single user using the provided request and returns the
// response.
func UserGet(
	ctx context.Context,
	engine *twapi.Engine,
	req UserGetRequest,
) (*UserGetResponse, error) {
	return twapi.Execute[UserGetRequest, *UserGetResponse](ctx, engine, req)
}

// UserGetMeRequest represents the request body for loading the logged user.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/people/get-projects-api-v3-me-json
type UserGetMeRequest struct {
}

// NewUserGetMeRequest creates a new UserGetMeRequest.
func NewUserGetMeRequest() UserGetMeRequest {
	return UserGetMeRequest{}
}

// HTTPRequest creates an HTTP request for the UserGetMeRequest.
func (u UserGetMeRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/projects/api/v3/me.json"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}

	return req, nil
}

// UserGetMeResponse contains all the information related to the logged user.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/people/get-projects-api-v3-me-json
type UserGetMeResponse struct {
	User UserMe `json:"person"`
}

// HandleHTTPResponse handles the HTTP response for the UserGetMeResponse. If
// some unexpected HTTP status code is returned by the API, a twapi.HTTPError is
// returned.
func (u *UserGetMeResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to retrieve user")
	}

	if err := json.NewDecoder(resp.Body).Decode(u); err != nil {
		return fmt.Errorf("failed to decode retrieve user response: %w", err)
	}
	return nil
}

// UserGetMe retrieves the logged user using the provided request and returns
// the response.
func UserGetMe(
	ctx context.Context,
	engine *twapi.Engine,
	req UserGetMeRequest,
) (*UserGetMeResponse, error) {
	return twapi.Execute[UserGetMeRequest, *UserGetMeResponse](ctx, engine, req)
}

// UserListRequestPath contains the path parameters for loading multiple users.
type UserListRequestPath struct {
	// ProjectID is the unique identifier of the project whose members are to be
	// retrieved.
	ProjectID int64
}

// UserOrderBy identifies the attributes a user list can be ordered by.
type UserOrderBy string

// Supported user order-by values.
const (
	UserOrderByName                UserOrderBy = "name"
	UserOrderByNameCaseInsensitive UserOrderBy = "namecaseinsensitive"
	UserOrderByCompany             UserOrderBy = "company"
	UserOrderByID                  UserOrderBy = "id"
)

// UserListRequestFilters contains the filters for loading multiple
// users.
type UserListRequestFilters struct {
	// SearchTerm is an optional search term to filter users by name or e-mail.
	SearchTerm string

	// OrderBy is the field to sort the results by. Use the UserOrderBy
	// constants. The endpoint defaults to name.
	OrderBy UserOrderBy

	// OrderMode is the direction to sort the results in. See twapi.OrderMode for
	// the supported values. The endpoint defaults to ascending.
	OrderMode twapi.OrderMode

	// Type is an optional filter to load only users of a specific type. Use
	// the UserType constants.
	Type UserType

	// FullProfile also returns each user's profile and, to members of the site
	// owner's company only, their private notes.
	FullProfile bool

	// Page is the page number to retrieve. Defaults to 1.
	Page int64

	// PageSize is the number of users to retrieve per page. Defaults to 50.
	PageSize int64

	// CountMode selects whether the API computes the exact number of users
	// matching the filters, reported in Meta.Page.Count. Defaults to
	// twapi.ListCountModeDefault, which leaves the decision to the API.
	CountMode twapi.ListCountMode

	// Fields restricts the attributes returned for the user and each of its
	// sideloads. Each slot of UserListFields is a separate `fields[entity]=…`
	// selection; populated slots restrict the response, empty slots return the
	// API default. Use the generated UserField constants to ensure values match
	// real attributes.
	Fields UserListFields
}

func (u UserListRequestFilters) apply(req *http.Request) {
	query := req.URL.Query()
	if u.SearchTerm != "" {
		query.Set("searchTerm", u.SearchTerm)
	}
	if u.Type != "" {
		query.Set("userType", string(u.Type))
	}
	if u.FullProfile {
		query.Set("fullProfile", "true")
	}
	if u.OrderBy != "" {
		query.Set("orderBy", string(u.OrderBy))
	}
	if u.OrderMode != "" {
		query.Set("orderMode", string(u.OrderMode))
	}
	if u.Page > 0 {
		query.Set("page", strconv.FormatInt(u.Page, 10))
	}
	if u.PageSize > 0 {
		query.Set("pageSize", strconv.FormatInt(u.PageSize, 10))
	}
	u.Fields.apply(query)
	u.CountMode.Apply(query)
	req.URL.RawQuery = query.Encode()
}

// UserListRequest represents the request body for loading multiple users.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/people/get-projects-api-v3-people-json
// https://apidocs.teamwork.com/docs/teamwork/v3/people/get-projects-api-v3-projects-project-id-people-json
type UserListRequest struct {
	// Path contains the path parameters for the request.
	Path UserListRequestPath

	// Filters contains the filters for loading multiple users.
	Filters UserListRequestFilters
}

// NewUserListRequest creates a new UserListRequest with default values.
func NewUserListRequest() UserListRequest {
	return UserListRequest{
		Filters: UserListRequestFilters{
			Page:     1,
			PageSize: 50,
		},
	}
}

// HTTPRequest creates an HTTP request for the UserListRequest.
func (u UserListRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	var uri string
	switch {
	case u.Path.ProjectID > 0:
		uri = fmt.Sprintf("%s/projects/api/v3/projects/%d/people.json", server, u.Path.ProjectID)
	default:
		uri = server + "/projects/api/v3/people.json"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}
	u.Filters.apply(req)

	return req, nil
}

// UserListResponse contains information by multiple users matching the request
// filters.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/people/get-projects-api-v3-people-json
// https://apidocs.teamwork.com/docs/teamwork/v3/people/get-projects-api-v3-projects-project-id-people-json
//
// sparsefields:list
type UserListResponse struct {
	request UserListRequest

	Meta  twapi.ListMeta `json:"meta"`
	Users []User         `json:"people"`
}

// HandleHTTPResponse handles the HTTP response for the UserListResponse. If
// some unexpected HTTP status code is returned by the API, a twapi.HTTPError is
// returned.
func (u *UserListResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to list users")
	}

	if err := json.NewDecoder(resp.Body).Decode(u); err != nil {
		return fmt.Errorf("failed to decode list users response: %w", err)
	}
	return nil
}

// SetRequest sets the request used to load this response. This is used for
// pagination purposes, so the Iterate method can return the next page.
func (u *UserListResponse) SetRequest(req UserListRequest) {
	u.request = req
	u.Meta.ResolveCount(req.Filters.CountMode)
}

// Iterate returns the request set to the next page, if available. If there are
// no more pages, a nil request is returned.
func (u *UserListResponse) Iterate() *UserListRequest {
	if !u.Meta.Page.HasMore {
		return nil
	}
	req := u.request
	req.Filters.Page++
	return &req
}

// UserList retrieves multiple users using the provided request and returns the
// response.
func UserList(
	ctx context.Context,
	engine *twapi.Engine,
	req UserListRequest,
) (*UserListResponse, error) {
	return twapi.Execute[UserListRequest, *UserListResponse](ctx, engine, req)
}
