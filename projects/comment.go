package projects

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	twapi "github.com/teamwork/twapi-go-sdk"
)

var (
	_ twapi.HTTPRequester = (*CommentCreateRequest)(nil)
	_ twapi.HTTPResponser = (*CommentCreateResponse)(nil)
	_ twapi.HTTPRequester = (*CommentUpdateRequest)(nil)
	_ twapi.HTTPResponser = (*CommentUpdateResponse)(nil)
	_ twapi.HTTPRequester = (*CommentDeleteRequest)(nil)
	_ twapi.HTTPResponser = (*CommentDeleteResponse)(nil)
	_ twapi.HTTPRequester = (*CommentGetRequest)(nil)
	_ twapi.HTTPResponser = (*CommentGetResponse)(nil)
	_ twapi.HTTPRequester = (*CommentListRequest)(nil)
	_ twapi.HTTPResponser = (*CommentListResponse)(nil)
)

// Comment is a way for users to communicate and collaborate directly within
// tasks, milestones, files, or other project items. Comments allow team members
// to provide updates, ask questions, give feedback, or share relevant
// information in a centralized and contextual manner. They support rich text
// formatting, file attachments, and @mentions to notify specific users or
// teams, helping keep discussions organized and easily accessible within the
// project. Comments are visible to all users with access to the item, promoting
// transparency and keeping everyone aligned.
//
// More information can be found at:
// https://support.teamwork.com/projects/getting-started/comments-overview
//
// sparsefields:gen
type Comment struct {
	// ID is the unique identifier of the comment.
	ID int64 `json:"id"`

	// Body is the body of the comment.
	Body string `json:"body"`

	// HTMLBody is the HTML representation of the comment body.
	HTMLBody string `json:"htmlBody"`

	// ContentType is the content type of the comment body. It can be "TEXT" or
	// "HTML".
	ContentType string `json:"contentType"`

	// Object is the relationship to the object (task, milestone, project) that
	// this comment is associated with.
	Object *twapi.Relationship `json:"object"`

	// Project is the relationship to the project that this comment belongs to.
	Project twapi.Relationship `json:"project"`

	// PostedBy is the ID of the user who posted the comment.
	PostedBy *int64 `json:"postedBy"`

	// PostedAt is the date and time when the comment was posted.
	PostedAt *time.Time `json:"postedDateTime"`

	// LastEditedBy is the ID of the user who last edited the comment, if it was
	// edited.
	LastEditedBy *int64 `json:"lastEditedBy"`

	// EditedAt is the date and time when the comment was last edited, if it was
	// edited.
	EditedAt *time.Time `json:"dateLastEdited"`

	// Deleted indicates whether the comment has been deleted.
	Deleted bool `json:"deleted"`

	// DeletedBy is the ID of the user who deleted the comment, if it was deleted.
	DeletedBy *int64 `json:"deletedBy"`

	// DeletedAt is the date and time when the comment was deleted, if it was
	// deleted.
	DeletedAt *time.Time `json:"dateDeleted"`

	// Files is the list of files attached to this comment, each referencing a
	// file by ID. Read one with FileGet or fetch its content with FileDownload.
	Files []twapi.Relationship `json:"files"`

	// IsPrivate is 0 when everyone who can see the commented item can see the
	// comment, 1 when only its access list can, and 2 when it takes the privacy
	// of the commented item.
	IsPrivate int64 `json:"isPrivate"`

	// LockdownID identifies the access list of a private comment, 0 when there
	// is none. Read the list with LockdownGet.
	LockdownID int64 `json:"lockdownID"`
}

// CommentSideload contains minimal information about a comment, used for
// sideloading in other API responses.
//
// sparsefields:gen
type CommentSideload struct {
	// ID is the unique identifier of the comment.
	ID int64 `json:"id"`

	// Body is the body of the comment.
	Body string `json:"title"`

	// Object is the relationship to the object (task, milestone, project) that
	// this comment is associated with.
	Object twapi.Relationship `json:"object"`

	// Project is the relationship to the project that this comment belongs to.
	Project twapi.Relationship `json:"project"`

	// PostedBy is the ID of the user who posted the comment.
	PostedBy *twapi.Relationship `json:"postedBy"`

	// PostedAt is the date and time when the comment was posted.
	PostedAt *time.Time `json:"postedDateTime"`
}

// CommentUpdateRequestPath contains the path parameters for creating a
// comment.
type CommentCreateRequestPath struct {
	// FileVersionID is the unique identifier of the file version where the
	// comment will be created. Each file can have multiple versions, and the
	// comments are associated with a specific version.
	FileVersionID int64

	// MilestoneID is the unique identifier of the milestone where the comment
	// will be created.
	MilestoneID int64

	// NotebookID is the unique identifier of the notebook where the comment will
	// be created.
	NotebookID int64

	// TaskID is the unique identifier of the task where the comment will be
	// created.
	TaskID int64

	// LinkID is the unique identifier of the link where the comment will be
	// created.
	LinkID int64
}

// commentNotifier is an interface that represents the different options for
// notifying users when a comment is created or updated. It is implemented by
// CommentNotifyAll, CommentNotifyFollowers, and CommentNotifyGroup.
type commentNotifier interface {
	commentNotifier()
}

// CommentNotifyAll is a comment notifier that notifies all users from the
// project.
type CommentNotifyAll struct{}

// NewCommentNotifyAll creates a new CommentNotifyAll notifier.
func NewCommentNotifyAll() CommentNotifyAll {
	return CommentNotifyAll{}
}

// commentNotifier is a marker method to indicate that CommentNotifyAll
// implements the commentNotifier interface.
func (CommentNotifyAll) commentNotifier() {}

// MarshalJSON encodes the CommentNotifyAll as a string "ALL", which is the
// value expected by the API to notify all users.
func (CommentNotifyAll) MarshalJSON() ([]byte, error) {
	return []byte(`"ALL"`), nil
}

// CommentNotifyFollowers is a comment notifier that notifies only the followers
// of the comment's object (task, milestone, etc.).
type CommentNotifyFollowers struct{}

// NewCommentNotifyFollowers creates a new CommentNotifyFollowers notifier.
func NewCommentNotifyFollowers() CommentNotifyFollowers {
	return CommentNotifyFollowers{}
}

// commentNotifier is a marker method to indicate that CommentNotifyFollowers
// implements the commentNotifier interface.
func (CommentNotifyFollowers) commentNotifier() {}

// MarshalJSON encodes the CommentNotifyFollowers as a boolean true, which is
// the value expected by the API to notify only followers.
func (CommentNotifyFollowers) MarshalJSON() ([]byte, error) {
	return []byte(`true`), nil
}

// CommentNotifyGroup is a comment notifier that notifies a specific group of
// users, teams and/or companies.
type CommentNotifyGroup LegacyUserGroups

// NewCommentNotifyGroup creates a new CommentNotifyGroup notifier with the
// provided group of users, teams and/or companies.
func NewCommentNotifyGroup(groups LegacyUserGroups) CommentNotifyGroup {
	return CommentNotifyGroup(groups)
}

// commentNotifier is a marker method to indicate that CommentNotifyGroup
// implements the commentNotifier interface.
func (CommentNotifyGroup) commentNotifier() {}

// MarshalJSON encodes the CommentNotifyGroup as a string containing the encoded
// group of users, teams and/or companies, which is the value expected by the
// API to notify a specific group.
func (c CommentNotifyGroup) MarshalJSON() ([]byte, error) {
	return LegacyUserGroups(c).MarshalJSON()
}

// CommentCreateRequest represents the request body for creating a new
// comment.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/comments/post-resource-resource-id-comments-json
type CommentCreateRequest struct {
	// Path contains the path parameters for the request.
	Path CommentCreateRequestPath `json:"-"`

	// Body is the body of the comment. It can contain plain text or HTML.
	Body string `json:"body"`

	// ContentType is the content type of the comment body. It can be "TEXT" or
	// "HTML". If not provided, it defaults to "TEXT".
	ContentType *string `json:"contentType,omitempty"`

	// NotifyCurrentUser indicates whether the user creating the comment should be
	// notified about the new comment. If not provided, it defaults to false.
	NotifyCurrentUser *bool `json:"notifyCurrentUser,omitempty"`

	// Notify is the comment notifier that specifies who should be notified about
	// the new comment. It can be a CommentNotifyAll, CommentNotifyFollowers, or
	// CommentNotifyGroup. If not provided, no notifications will be sent.
	Notify commentNotifier `json:"notify,omitempty"`

	// ParseMentions set to true makes the API read @mentions in Body: a person's
	// first name and the start of their last name with no spaces (@JohnS), or an
	// HTML link to /app/people/{id} with data-mention="true". Mentioned project
	// members are notified and follow the item, in addition to Notify. If not
	// provided, mentions are plain text.
	ParseMentions *bool `json:"parseMentions,omitempty"`

	// FileIDs are the identifiers of files that already exist in the project and
	// will be attached to the comment. A file from another project is rejected.
	FileIDs LegacyNumericList `json:"fileIds,omitempty"`

	// PendingFileAttachments are files uploaded with PendingFileCreate that will
	// be attached to the comment. Attaching consumes the references.
	PendingFileAttachments []PendingFileRef `json:"pendingFileAttachments,omitempty"`

	// Private set to true limits who can see the comment to GrantAccessTo. A
	// comment on a private item takes its parent's privacy and ignores this.
	Private *bool `json:"private,omitempty"`

	// GrantAccessTo is who can see the comment when Private is true; it is ignored
	// otherwise. Users must be on the project. Omitted, a private comment is
	// private to the owner company. The create route reads this key in camelCase,
	// unlike the update route. JobRoleIDs is not accepted.
	GrantAccessTo *LegacyUserGroups `json:"grantAccessTo,omitempty"`
}

// NewCommentCreateRequestInFileVersion creates a new CommentCreateRequest with
// the provided file version ID.
func NewCommentCreateRequestInFileVersion(fileVersionID int64, body string) CommentCreateRequest {
	return CommentCreateRequest{
		Path: CommentCreateRequestPath{
			FileVersionID: fileVersionID,
		},
		Body: body,
	}
}

// NewCommentCreateRequestInMilestone creates a new CommentCreateRequest with
// the provided milestone ID.
func NewCommentCreateRequestInMilestone(milestoneID int64, body string) CommentCreateRequest {
	return CommentCreateRequest{
		Path: CommentCreateRequestPath{
			MilestoneID: milestoneID,
		},
		Body: body,
	}
}

// NewCommentCreateRequestInNotebook creates a new CommentCreateRequest with
// the provided notebook ID.
func NewCommentCreateRequestInNotebook(notebookID int64, body string) CommentCreateRequest {
	return CommentCreateRequest{
		Path: CommentCreateRequestPath{
			NotebookID: notebookID,
		},
		Body: body,
	}
}

// NewCommentCreateRequestInTask creates a new CommentCreateRequest with the
// provided task ID.
func NewCommentCreateRequestInTask(taskID int64, body string) CommentCreateRequest {
	return CommentCreateRequest{
		Path: CommentCreateRequestPath{
			TaskID: taskID,
		},
		Body: body,
	}
}

// NewCommentCreateRequestInLink creates a new CommentCreateRequest with the
// provided link ID.
func NewCommentCreateRequestInLink(linkID int64, body string) CommentCreateRequest {
	return CommentCreateRequest{
		Path: CommentCreateRequestPath{
			LinkID: linkID,
		},
		Body: body,
	}
}

// HTTPRequest creates an HTTP request for the CommentCreateRequest.
func (t CommentCreateRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	var uri string
	switch {
	case t.Path.FileVersionID > 0:
		uri = fmt.Sprintf("%s/fileversions/%d/comments.json", server, t.Path.FileVersionID)
	case t.Path.MilestoneID > 0:
		uri = fmt.Sprintf("%s/milestones/%d/comments.json", server, t.Path.MilestoneID)
	case t.Path.NotebookID > 0:
		uri = fmt.Sprintf("%s/notebooks/%d/comments.json", server, t.Path.NotebookID)
	case t.Path.TaskID > 0:
		uri = fmt.Sprintf("%s/tasks/%d/comments.json", server, t.Path.TaskID)
	case t.Path.LinkID > 0:
		uri = fmt.Sprintf("%s/links/%d/comments.json", server, t.Path.LinkID)
	default:
		return nil, fmt.Errorf("no valid path provided for creating comment")
	}

	payload := struct {
		Comment CommentCreateRequest `json:"comment"`
	}{Comment: t}

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(payload); err != nil {
		return nil, fmt.Errorf("failed to encode create comment request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uri, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// CommentCreateResponse represents the response body for creating a new
// comment.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/comments/post-resource-resource-id-comments-json
type CommentCreateResponse struct {
	// ID is the unique identifier of the created comment.
	ID LegacyNumber `json:"id"`
}

// HandleHTTPResponse handles the HTTP response for the CommentCreateResponse.
// If some unexpected HTTP status code is returned by the API, a twapi.HTTPError
// is returned.
func (t *CommentCreateResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusCreated {
		return twapi.NewHTTPError(resp, "failed to create comment")
	}
	if err := json.NewDecoder(resp.Body).Decode(t); err != nil {
		return fmt.Errorf("failed to decode create comment response: %w", err)
	}
	if t.ID == 0 {
		return fmt.Errorf("create comment response does not contain a valid identifier")
	}
	return nil
}

// CommentCreate creates a new comment using the provided request and returns
// the response.
func CommentCreate(
	ctx context.Context,
	engine *twapi.Engine,
	req CommentCreateRequest,
) (*CommentCreateResponse, error) {
	return twapi.Execute[CommentCreateRequest, *CommentCreateResponse](ctx, engine, req)
}

// CommentUpdateRequestPath contains the path parameters for updating a comment.
type CommentUpdateRequestPath struct {
	// ID is the unique identifier of the comment to be updated.
	ID int64
}

// CommentUpdateRequest represents the request body for updating a comment.
// Besides the identifier, all other fields are optional. When a field is not
// provided, it will not be modified.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/comments/put-comments-id-json
type CommentUpdateRequest struct {
	// Path contains the path parameters for the request.
	Path CommentUpdateRequestPath `json:"-"`

	// Body is the body of the comment. It can contain plain text or HTML.
	Body string `json:"body"`

	// ContentType is the content type of the comment body. It can be "TEXT" or
	// "HTML". If not provided, it defaults to "TEXT".
	//
	// The update route spells this key with a hyphen while the create route
	// spells it camelCase. Sending the camelCase key here is silently ignored,
	// and the body is stored as TEXT with its markup escaped.
	ContentType *string `json:"content-type,omitempty"`

	// NotifyCurrentUser indicates whether the user creating the comment should be
	// notified about the new comment. If not provided, it defaults to false.
	NotifyCurrentUser *bool `json:"notify-current-user,omitempty"`

	// Notify is the comment notifier that specifies who should be notified about
	// the new comment. It can be a CommentNotifyAll, CommentNotifyFollowers, or
	// CommentNotifyGroup. If not provided, no notifications will be sent.
	Notify commentNotifier `json:"notify,omitempty"`

	// ParseMentions set to true makes the API read @mentions in Body: a person's
	// first name and the start of their last name with no spaces (@JohnS), or an
	// HTML link to /app/people/{id} with data-mention="true". Mentioned project
	// members are notified and follow the item, in addition to Notify. If not
	// provided, mentions are plain text.
	ParseMentions *bool `json:"parseMentions,omitempty"`

	// FileIDs are the identifiers of files that already exist in the project and
	// will be attached to the comment. Attaching is additive: files already
	// attached to the comment are left alone. A file from another project is
	// rejected.
	//
	// The update route takes a comma-separated string only, which is how
	// LegacyNumericList encodes. An empty value removes every attached file, so
	// the key is omitted when there is nothing to attach.
	FileIDs LegacyNumericList `json:"fileIds,omitempty"`

	// PendingFileAttachments are files uploaded with PendingFileCreate that will
	// be attached to the comment. Attaching consumes the references, and is
	// additive: files already attached to the comment are left alone.
	PendingFileAttachments []PendingFileRef `json:"pendingFileAttachments,omitempty"`

	// Private set to true limits who can see the comment to GrantAccessTo; false
	// makes it visible to everyone on the project. A comment that inherits its
	// parent's privacy ignores this.
	Private *bool `json:"private,omitempty"`

	// GrantAccessTo is who can see the comment when Private is true; it is ignored
	// otherwise. Users must be on the project. Send it whenever Private is true:
	// the endpoint rejects Private true without a list. JobRoleIDs is not
	// accepted.
	GrantAccessTo *LegacyUserGroups `json:"grant-access-to,omitempty"`
}

// NewCommentUpdateRequest creates a new CommentUpdateRequest with the
// provided comment ID. The ID is required to update a comment.
func NewCommentUpdateRequest(commentID int64) CommentUpdateRequest {
	return CommentUpdateRequest{
		Path: CommentUpdateRequestPath{
			ID: commentID,
		},
	}
}

// HTTPRequest creates an HTTP request for the CommentUpdateRequest.
func (t CommentUpdateRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/comments/" + strconv.FormatInt(t.Path.ID, 10) + ".json"

	payload := struct {
		Comment CommentUpdateRequest `json:"comment"`
	}{Comment: t}

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(payload); err != nil {
		return nil, fmt.Errorf("failed to encode update comment request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uri, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// CommentUpdateResponse represents the response body for updating a comment.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/comments/put-comments-id-json
type CommentUpdateResponse struct{}

// HandleHTTPResponse handles the HTTP response for the CommentUpdateResponse.
// If some unexpected HTTP status code is returned by the API, a twapi.HTTPError
// is returned.
func (t *CommentUpdateResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to update comment")
	}
	if err := json.NewDecoder(resp.Body).Decode(t); err != nil {
		return fmt.Errorf("failed to decode update comment response: %w", err)
	}
	return nil
}

// CommentUpdate updates a comment using the provided request and returns the
// response.
func CommentUpdate(
	ctx context.Context,
	engine *twapi.Engine,
	req CommentUpdateRequest,
) (*CommentUpdateResponse, error) {
	return twapi.Execute[CommentUpdateRequest, *CommentUpdateResponse](ctx, engine, req)
}

// CommentDeleteRequestPath contains the path parameters for deleting a comment.
type CommentDeleteRequestPath struct {
	// ID is the unique identifier of the comment to be deleted.
	ID int64
}

// CommentDeleteRequest represents the request body for deleting a comment.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/comments/delete-comments-id-json
type CommentDeleteRequest struct {
	// Path contains the path parameters for the request.
	Path CommentDeleteRequestPath
}

// NewCommentDeleteRequest creates a new CommentDeleteRequest with the
// provided comment ID.
func NewCommentDeleteRequest(commentID int64) CommentDeleteRequest {
	return CommentDeleteRequest{
		Path: CommentDeleteRequestPath{
			ID: commentID,
		},
	}
}

// HTTPRequest creates an HTTP request for the CommentDeleteRequest.
func (t CommentDeleteRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/comments/" + strconv.FormatInt(t.Path.ID, 10) + ".json"

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, uri, nil)
	if err != nil {
		return nil, err
	}

	return req, nil
}

// CommentDeleteResponse represents the response body for deleting a comment.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/comments/delete-comments-id-json
type CommentDeleteResponse struct{}

// HandleHTTPResponse handles the HTTP response for the CommentDeleteResponse.
// If some unexpected HTTP status code is returned by the API, a twapi.HTTPError
// is returned.
func (t *CommentDeleteResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to delete comment")
	}
	if err := json.NewDecoder(resp.Body).Decode(t); err != nil {
		return fmt.Errorf("failed to decode delete comment response: %w", err)
	}
	return nil
}

// CommentDelete deletes a comment using the provided request and returns the
// response.
func CommentDelete(
	ctx context.Context,
	engine *twapi.Engine,
	req CommentDeleteRequest,
) (*CommentDeleteResponse, error) {
	return twapi.Execute[CommentDeleteRequest, *CommentDeleteResponse](ctx, engine, req)
}

// CommentGetRequestPath contains the path parameters for loading a single
// comment.
type CommentGetRequestPath struct {
	// ID is the unique identifier of the comment to be retrieved.
	ID int64 `json:"id"`
}

// CommentGetRequest represents the request body for loading a single comment.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/comments/get-projects-api-v3-comments-id-json
type CommentGetRequest struct {
	// Path contains the path parameters for the request.
	Path CommentGetRequestPath

	// Fields restricts the attributes returned for the comment. Each slot of
	// CommentGetFields is a separate `fields[entity]=…` selection; populated
	// slots restrict the response, empty slots return the API default. Use the
	// generated CommentField constants to ensure values match real attributes.
	Fields CommentGetFields
}

// NewCommentGetRequest creates a new CommentGetRequest with the provided
// comment ID. The ID is required to load a comment.
func NewCommentGetRequest(commentID int64) CommentGetRequest {
	return CommentGetRequest{
		Path: CommentGetRequestPath{
			ID: commentID,
		},
	}
}

// HTTPRequest creates an HTTP request for the CommentGetRequest.
func (t CommentGetRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/projects/api/v3/comments/" + strconv.FormatInt(t.Path.ID, 10) + ".json"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}

	query := req.URL.Query()
	t.Fields.apply(query)
	req.URL.RawQuery = query.Encode()

	return req, nil
}

// CommentGetResponse contains all the information related to a comment.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/comments/get-projects-api-v3-comments-id-json
//
// sparsefields:get
type CommentGetResponse struct {
	Comment Comment `json:"comments"`
}

// HandleHTTPResponse handles the HTTP response for the CommentGetResponse. If
// some unexpected HTTP status code is returned by the API, a twapi.HTTPError is
// returned.
func (t *CommentGetResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to retrieve comment")
	}

	if err := json.NewDecoder(resp.Body).Decode(t); err != nil {
		return fmt.Errorf("failed to decode retrieve comment response: %w", err)
	}
	return nil
}

// CommentGet retrieves a single comment using the provided request and returns
// the response.
func CommentGet(
	ctx context.Context,
	engine *twapi.Engine,
	req CommentGetRequest,
) (*CommentGetResponse, error) {
	return twapi.Execute[CommentGetRequest, *CommentGetResponse](ctx, engine, req)
}

// CommentListRequestPath contains the path parameters for loading multiple
// comments.
type CommentListRequestPath struct {
	// FileVersionID is the unique identifier of the file version whose comments
	// are to be retrieved. Each file can have multiple versions, and the comments
	// are associated with a specific version.
	FileVersionID int64

	// MilestoneID is the unique identifier of the milestone whose comments are to
	// be retrieved.
	MilestoneID int64

	// NotebookID is the unique identifier of the notebook whose comments are to
	// be retrieved.
	NotebookID int64

	// TaskID is the unique identifier of the task whose comments are to be
	// retrieved.
	TaskID int64

	// LinkID is the unique identifier of the link whose comments are to be
	// retrieved.
	LinkID int64
}

// CommentOrderBy identifies the attributes a comment list can be ordered by.
//
// The notebook and link comment routes take no query parameters at all, so
// ordering only applies to the other comment routes. CommentOrderByID is
// documented for /projects/api/v3/comments.json only.
type CommentOrderBy string

// Supported comment order-by values.
const (
	CommentOrderByAll     CommentOrderBy = "all"
	CommentOrderByDate    CommentOrderBy = "date"
	CommentOrderByProject CommentOrderBy = "project"
	CommentOrderByUser    CommentOrderBy = "user"
	CommentOrderByType    CommentOrderBy = "type"
	CommentOrderByID      CommentOrderBy = "id"
)

// CommentListRequestFilters contains the filters for loading multiple comments.
type CommentListRequestFilters struct {
	// SearchTerm is an optional search term to filter comments by name, description
	// or commentlist's name.
	SearchTerm string

	// OrderBy is the field to sort the results by. Use the CommentOrderBy
	// constants. The endpoint defaults to date.
	OrderBy CommentOrderBy

	// OrderMode is the direction to sort the results in. See twapi.OrderMode for
	// the supported values. The endpoint defaults to ascending.
	OrderMode twapi.OrderMode

	// UserIDs is an optional list of user IDs to filter comments by users.
	UserIDs []int64

	// UpdatedAfter is an optional filter to retrieve only comments last edited
	// after the specified date and time. The boundary is exclusive: a comment
	// edited exactly on it does not match.
	UpdatedAfter time.Time

	// Page is the page number to retrieve. Defaults to 1.
	Page int64

	// PageSize is the number of comments to retrieve per page. Defaults to 50.
	PageSize int64

	// CountMode selects whether the API computes the exact number of comments
	// matching the filters, reported in Meta.Page.Count. Defaults to
	// twapi.ListCountModeDefault, which leaves the decision to the API.
	CountMode twapi.ListCountMode

	// Fields restricts the attributes returned for the comment and each of its
	// sideloads. Each slot of CommentListFields is a separate `fields[entity]=…`
	// selection; populated slots restrict the response, empty slots return the
	// API default. Use the generated CommentField constants to ensure values
	// match real attributes.
	Fields CommentListFields
}

func (t CommentListRequestFilters) apply(req *http.Request) {
	query := req.URL.Query()
	if t.SearchTerm != "" {
		query.Set("searchTerm", t.SearchTerm)
	}
	if len(t.UserIDs) > 0 {
		tagIDs := make([]string, len(t.UserIDs))
		for i, id := range t.UserIDs {
			tagIDs[i] = strconv.FormatInt(id, 10)
		}
		query.Set("userIds", strings.Join(tagIDs, ","))
	}
	if !t.UpdatedAfter.IsZero() {
		query.Set("updatedAfter", t.UpdatedAfter.Format(time.RFC3339))
	}
	if t.OrderBy != "" {
		query.Set("orderBy", string(t.OrderBy))
	}
	if t.OrderMode != "" {
		query.Set("orderMode", string(t.OrderMode))
	}
	if t.Page > 0 {
		query.Set("page", strconv.FormatInt(t.Page, 10))
	}
	if t.PageSize > 0 {
		query.Set("pageSize", strconv.FormatInt(t.PageSize, 10))
	}
	t.Fields.apply(query)
	t.CountMode.Apply(query)
	req.URL.RawQuery = query.Encode()
}

// CommentListRequest represents the request body for loading multiple comments.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/comments/get-projects-api-v3-comments-json
// https://apidocs.teamwork.com/docs/teamwork/v3/file-version-comments/get-projects-api-v3-fileversions-id-comments-json
// https://apidocs.teamwork.com/docs/teamwork/v3/milestone-comments/get-projects-api-v3-milestones-milestone-id-comments-json
// https://apidocs.teamwork.com/docs/teamwork/v3/notebook-comments/get-projects-api-v3-notebooks-notebook-id-comments-json
// https://apidocs.teamwork.com/docs/teamwork/v3/task-comments/get-projects-api-v3-tasks-task-id-comments-json
// https://apidocs.teamwork.com/docs/teamwork/v3/link-comments/get-projects-api-v3-links-link-id-comments-json
//
//nolint:lll
type CommentListRequest struct {
	// Path contains the path parameters for the request.
	Path CommentListRequestPath

	// Filters contains the filters for loading multiple comments.
	Filters CommentListRequestFilters
}

// NewCommentListRequest creates a new CommentListRequest with default values.
func NewCommentListRequest() CommentListRequest {
	return CommentListRequest{
		Filters: CommentListRequestFilters{
			Page:     1,
			PageSize: 50,
		},
	}
}

// HTTPRequest creates an HTTP request for the CommentListRequest.
func (t CommentListRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	var uri string
	switch {
	case t.Path.FileVersionID > 0:
		uri = fmt.Sprintf("%s/projects/api/v3/fileversions/%d/comments.json", server, t.Path.FileVersionID)
	case t.Path.MilestoneID > 0:
		uri = fmt.Sprintf("%s/projects/api/v3/milestones/%d/comments.json", server, t.Path.MilestoneID)
	case t.Path.NotebookID > 0:
		uri = fmt.Sprintf("%s/projects/api/v3/notebooks/%d/comments.json", server, t.Path.NotebookID)
	case t.Path.TaskID > 0:
		uri = fmt.Sprintf("%s/projects/api/v3/tasks/%d/comments.json", server, t.Path.TaskID)
	case t.Path.LinkID > 0:
		uri = fmt.Sprintf("%s/projects/api/v3/links/%d/comments.json", server, t.Path.LinkID)
	default:
		uri = server + "/projects/api/v3/comments.json"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}
	t.Filters.apply(req)

	return req, nil
}

// CommentListResponse contains information by multiple comments matching the request
// filters.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/file-version-comments/get-projects-api-v3-fileversions-id-comments-json
// https://apidocs.teamwork.com/docs/teamwork/v3/milestone-comments/get-projects-api-v3-milestones-milestone-id-comments-json
// https://apidocs.teamwork.com/docs/teamwork/v3/notebook-comments/get-projects-api-v3-notebooks-notebook-id-comments-json
// https://apidocs.teamwork.com/docs/teamwork/v3/task-comments/get-projects-api-v3-tasks-task-id-comments-json
// https://apidocs.teamwork.com/docs/teamwork/v3/link-comments/get-projects-api-v3-links-link-id-comments-json
//
// sparsefields:list
//
//nolint:lll
type CommentListResponse struct {
	request CommentListRequest

	Meta     twapi.ListMeta `json:"meta"`
	Comments []Comment      `json:"comments"`
}

// HandleHTTPResponse handles the HTTP response for the CommentListResponse. If
// some unexpected HTTP status code is returned by the API, a twapi.HTTPError is
// returned.
func (t *CommentListResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to list comments")
	}

	if err := json.NewDecoder(resp.Body).Decode(t); err != nil {
		return fmt.Errorf("failed to decode list comments response: %w", err)
	}
	return nil
}

// SetRequest sets the request used to load this response. This is used for
// pagination purposes, so the Iterate method can return the next page.
func (t *CommentListResponse) SetRequest(req CommentListRequest) {
	t.request = req
	t.Meta.ResolveCount(req.Filters.CountMode)
}

// Iterate returns the request set to the next page, if available. If there
// are no more pages, a nil request is returned.
func (t *CommentListResponse) Iterate() *CommentListRequest {
	if !t.Meta.Page.HasMore {
		return nil
	}
	req := t.request
	req.Filters.Page++
	return &req
}

// CommentList retrieves multiple comments using the provided request and
// returns the response.
func CommentList(
	ctx context.Context,
	engine *twapi.Engine,
	req CommentListRequest,
) (*CommentListResponse, error) {
	return twapi.Execute[CommentListRequest, *CommentListResponse](ctx, engine, req)
}
