package projects

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	twapi "github.com/teamwork/twapi-go-sdk"
)

var (
	_ twapi.HTTPRequester = (*TaskCreateRequest)(nil)
	_ twapi.HTTPResponser = (*TaskCreateResponse)(nil)
	_ twapi.HTTPRequester = (*TaskUpdateRequest)(nil)
	_ twapi.HTTPResponser = (*TaskUpdateResponse)(nil)
	_ twapi.HTTPRequester = (*TaskDeleteRequest)(nil)
	_ twapi.HTTPResponser = (*TaskDeleteResponse)(nil)
	_ twapi.HTTPRequester = (*TaskCompleteRequest)(nil)
	_ twapi.HTTPResponser = (*TaskCompleteResponse)(nil)
	_ twapi.HTTPRequester = (*TaskBulkCompleteRequest)(nil)
	_ twapi.HTTPResponser = (*TaskBulkCompleteResponse)(nil)
	_ twapi.HTTPRequester = (*TaskUncompleteRequest)(nil)
	_ twapi.HTTPResponser = (*TaskUncompleteResponse)(nil)
	_ twapi.HTTPRequester = (*TaskMoveRequest)(nil)
	_ twapi.HTTPResponser = (*TaskMoveResponse)(nil)
	_ twapi.HTTPRequester = (*TaskGetRequest)(nil)
	_ twapi.HTTPResponser = (*TaskGetResponse)(nil)
	_ twapi.HTTPRequester = (*TaskListRequest)(nil)
	_ twapi.HTTPResponser = (*TaskListResponse)(nil)
)

// TaskDescriptionContentType defines the content type of the task description.
type TaskDescriptionContentType string

const (
	// TaskDescriptionContentTypeText indicates the description is in plain text
	// format.
	TaskDescriptionContentTypeText TaskDescriptionContentType = "TEXT"
	// TaskDescriptionContentTypeHTML indicates the description is in HTML format.
	TaskDescriptionContentTypeHTML TaskDescriptionContentType = "HTML"
)

// Task represents an individual unit of work assigned to one or more team
// members within a project. Each task can include details such as a title,
// description, priority, estimated time, assignees, and due date, along with
// the ability to attach files, leave comments, track time, and set dependencies
// on other tasks. Tasks are organized within task lists, helping structure and
// sequence work logically. They serve as the building blocks of project
// management in Teamwork, allowing teams to collaborate, monitor progress, and
// ensure accountability throughout the project's lifecycle.
//
// More information can be found at:
// https://support.teamwork.com/projects/getting-started/tasks-overview
//
// sparsefields:gen
type Task struct {
	// ID is the unique identifier of the task.
	ID int64 `json:"id"`

	// Name is the name of the task.
	Name string `json:"name"`

	// Description is the description of the task.
	Description *string `json:"description"`

	// DescriptionContentType is the content type of the description. It can be
	// "TEXT" or "HTML".
	//
	// Deprecated: This field will be removed in a future release. The task is
	// always plain text or Markdown formatting.
	DescriptionContentType *TaskDescriptionContentType `json:"descriptionContentType"`

	// Priority is the priority of the task. It can be "none", "low", "medium" or
	// "high".
	Priority *string `json:"priority"`

	// Progress is the progress of the task, in percentage (0-100).
	Progress int64 `json:"progress"`

	// StartAt is the date when the task is scheduled to start.
	StartAt *twapi.Date `json:"startDate"`

	// DueAt is the date when the task is scheduled to be completed.
	DueAt *twapi.Date `json:"dueDate"`

	// EstimatedMinutes is the estimated time to complete the task, in minutes.
	EstimatedMinutes int64 `json:"estimateMinutes"`

	// Tasklist is the relationship to the tasklist containing this task.
	Tasklist twapi.Relationship `json:"tasklist"`

	// ParentTask is the relationship to the parent task, if this task is a
	// subtask.
	ParentTask *twapi.Relationship `json:"parentTask"`

	// Assignees is the list of users, teams or clients/companies assigned to this
	// task.
	Assignees []twapi.Relationship `json:"assignees"`

	// Tags is the list of tags associated with this task.
	Tags []twapi.Relationship `json:"tags"`

	// Attachments is the list of files attached to this task, each referencing
	// a file by ID. Files the caller cannot see are left out. Read one with
	// FileGet or fetch its content with FileDownload.
	Attachments []twapi.Relationship `json:"attachments"`

	// Predecessors is the list of tasks that must be completed before this task
	// can be started or completed. This is only populated when providing the
	// IncludeRelatedTasks filter in the request, and completed predecessors are
	// left out unless IncludeCompletedPredecessors is also set.
	Predecessors []twapi.Relationship `json:"predecessors"`

	// SubTaskIDs is the list of IDs of this task's subtasks. This is only
	// populated when providing the IncludeRelatedTasks filter in the request,
	// and that filter reports active subtasks only — completed subtasks are left
	// out unless IncludeCompletedPredecessors is also set, which despite its name
	// widens the whole related-task response rather than the predecessors alone.
	SubTaskIDs []int64 `json:"subTaskIds"`

	// WorkflowStages is the list of workflow stages associated with this task.
	WorkflowStages []TaskWorkflowStage `json:"workflowStages"`

	// CreatedBy is the ID of the user who created the task.
	CreatedBy *int64 `json:"createdBy"`

	// CreatedAt is the date and time when the task was created.
	CreatedAt *time.Time `json:"createdAt"`

	// UpdatedBy is the ID of the user who last updated the task.
	UpdatedBy *int64 `json:"updatedBy"`

	// UpdatedAt is the date and time when the task was last updated.
	UpdatedAt time.Time `json:"updatedAt"`

	// DeletedBy is the ID of the user who deleted the task, if it was deleted.
	DeletedBy *int64 `json:"deletedBy"`

	// DeletedAt is the date and time when the task was deleted, if it was
	// deleted.
	DeletedAt *time.Time `json:"deletedAt"`

	// CompletedBy is the ID of the user who completed the task, if it was
	// completed.
	CompletedBy *int64 `json:"completedBy,omitempty"`

	// CompletedAt is the date and time when the task was completed, if it was
	// completed.
	CompletedAt *time.Time `json:"completedAt,omitempty"`

	// Status is the status of the task. It can be "new", "reopened", "completed"
	// or "deleted".
	Status string `json:"status"`

	// IsPrivate is 0 when everyone on the project can see the task, 1 when only
	// its access list can, and 2 when it takes the privacy of its tasklist or
	// parent task.
	IsPrivate int64 `json:"isPrivate"`

	// Lockdown is the access list of a private task. Read the list with LockdownGet.
	Lockdown *twapi.Relationship `json:"lockdown"`
}

// TaskOptions contains extra behaviour parameters when creating or updating a
// task.
type TaskOptions struct {
	// Notify enables notifications for the task actions.
	Notify bool `json:"notify"`
	// CheckInvalidusers enables checking for invalid users when assigning the
	// task. If set to true, the API will return an error if any of the provided
	// assignees are invalid. If set to false, the API will ignore invalid
	// assignees and assign the task to valid ones.
	CheckInvalidUsers bool `json:"checkInvalidusers"`
	// UseDefaults indicates whether to use default values for unspecified fields
	// when creating or updating the task.
	UseDefaults bool `json:"useDefaults"`
}

// TaskPredecessorType defines the predecessor constraint type
type TaskPredecessorType string

const (
	// TaskPredecessorTypeStart must start before task.
	TaskPredecessorTypeStart TaskPredecessorType = "start"
	// TaskPredecessorTypeFinish must finish before task.
	TaskPredecessorTypeFinish TaskPredecessorType = "complete"
)

// TaskPredecessor represents a task predecessor with its type. This is used
// when creating or updating a task to set a dependency on another task. That
// means the task cannot be started or completed until the predecessor task is
// completed, depending on the type.
type TaskPredecessor struct {
	// ID is the unique identifier of the predecessor task.
	ID int64 `json:"id"`

	// Type is the type of predecessor constraint.
	Type TaskPredecessorType `json:"type"`
}

// TaskAttachmentFile references a file that already exists in the task's
// project, so that it is also attached to the task.
type TaskAttachmentFile struct {
	// ID is the unique identifier of the existing file.
	ID int64 `json:"id"`

	// CategoryID files the attachment under a specific file category. When it is
	// not provided the API files it under a category named "Task Attachments",
	// creating that category if the project does not have it yet.
	CategoryID *int64 `json:"categoryId,omitempty"`
}

// TaskAttachmentPendingFile references a file uploaded with PendingFileCreate
// that is not attached to anything yet. Attaching it consumes the reference.
type TaskAttachmentPendingFile struct {
	// Reference is the pending file reference from PendingFileCreate.
	Reference PendingFileRef `json:"reference"`

	// CategoryID files the attachment under a specific file category. When it is
	// not provided the API files it under a category named "Task Attachments",
	// creating that category if the project does not have it yet.
	CategoryID *int64 `json:"categoryId,omitempty"`
}

// TaskAttachments is the set of files to attach to a task. Attaching is always
// additive: files already attached to the task are left alone.
type TaskAttachments struct {
	// Files are files that already exist in the task's project.
	Files []TaskAttachmentFile `json:"files,omitempty"`

	// PendingFiles are files uploaded with PendingFileCreate.
	PendingFiles []TaskAttachmentPendingFile `json:"pendingFiles,omitempty"`
}

// IsZero reports whether no attachment was requested, so that the field is
// omitted from the request instead of being sent as an empty object.
func (t TaskAttachments) IsZero() bool {
	return len(t.Files) == 0 && len(t.PendingFiles) == 0
}

// TaskWorkflowStage reports which stage of a workflow a task sits in. It is the
// response shape, carried by Task.WorkflowStages; the request side is
// TaskWorkflows, whose fields differ.
type TaskWorkflowStage struct {
	// WorkflowID is the unique identifier of the workflow associated with the
	// task.
	WorkflowID *int64 `json:"workflowId"`

	// StageID is the unique identifier of the workflow stage associated with the
	// task. A task in the workflow's backlog reports 0.
	StageID *int64 `json:"stageId"`
}

// TaskWorkflows places a task in a stage of a workflow while creating or
// updating it, saving the follow-up request WorkflowStageTaskMove would cost.
//
// It reaches the endpoint as a "workflows" object beside "task", and both
// identifiers are needed: a stage without its workflow is ignored. The endpoints
// treat it differently, and neither says so in the response.
//
// On create, the task joins every workflow attached to its project, in the
// backlog. This moves it out of the backlog of the one workflow it names --
// silently doing nothing at all if that workflow is not attached to the project,
// so the workflow has to be one of the project's own.
//
// On update, the task must already be in the named workflow or the endpoint
// answers 404. Unlike the routes behind WorkflowStageTaskMove, neither endpoint
// asks for permission to edit the workflow; the task's own edit permission is
// what is checked.
type TaskWorkflows struct {
	// WorkflowID is the identifier of the workflow that owns the stage. Required
	// alongside StageID.
	WorkflowID *int64 `json:"workflowId,omitempty"`

	// StageID is the identifier of the stage to place the task in. Zero, or unset,
	// leaves the task in the backlog.
	StageID *int64 `json:"stageId,omitempty"`

	// PositionAfterTaskID is the identifier of the task after which this one is
	// placed within the stage. Unset appends it to the end.
	PositionAfterTaskID *int64 `json:"positionAfterTask,omitempty"`
}

// IsZero reports whether no workflow placement was requested, so that the field
// is omitted from the request instead of being sent as an empty object.
func (t TaskWorkflows) IsZero() bool {
	return t.WorkflowID == nil && t.StageID == nil && t.PositionAfterTaskID == nil
}

// TaskUpdateRequestPath contains the path parameters for creating a
// task.
type TaskCreateRequestPath struct {
	// TasklistID is the unique identifier of the tasklist that will contain the
	// task.
	TasklistID int64
}

// TaskCreateRequest represents the request body for creating a new
// task.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/post-projects-api-v3-tasklists-tasklist-id-tasks-json
type TaskCreateRequest struct {
	// Path contains the path parameters for the request.
	Path TaskCreateRequestPath `json:"-"`

	// Options contains extra behaviour parameters for creating a task, such as
	// enabling notifications for the task actions.
	Options TaskOptions `json:"-"`

	// Name is the name of the task
	Name string `json:"name"`

	// Description is an optional description of the task. It supports plain text
	// or Markdown formatting.
	Description *string `json:"description,omitempty"`

	// Priority is the priority of the task. It can be "none", "low", "medium" or
	// "high".
	Priority *string `json:"priority,omitempty"`

	// Progress is the progress of the task, in percentage (0-100).
	Progress *int64 `json:"progress,omitempty"`

	// StartAt is the date and time when the task is scheduled to start.
	StartAt *twapi.Date `json:"startAt,omitempty"`

	// DueAt is the date and time when the task is scheduled to be completed.
	DueAt *twapi.Date `json:"dueAt,omitempty"`

	// EstimatedMinutes is the estimated time to complete the task, in minutes.
	EstimatedMinutes *int64 `json:"estimatedMinutes,omitempty"`

	// ParentTaskID is the identifier of the parent task, if this task is a
	// subtask.
	ParentTaskID *int64 `json:"parentTaskId,omitempty"`

	// Assignees is the list of users, teams or clients/companies assigned to this
	// task.
	Assignees *UserGroups `json:"assignees,omitempty"`

	// TagIDs is the list of tag IDs associated with this task.
	TagIDs []int64 `json:"tagIds,omitempty"`

	// Predecessors is the list of task predecessors associated with this task.
	Predecessors []TaskPredecessor `json:"-"`

	// Attachments is the set of files to attach to the task: files that already
	// exist in the project, files uploaded with PendingFileCreate, or both.
	Attachments TaskAttachments `json:"-"`

	// Workflows places the task in a stage of one of its project's workflows.
	Workflows TaskWorkflows `json:"-"`

	// ChangeFollowers is the list of users, teams or clients/companies that will
	// receive notifications when the task is updated.
	ChangeFollowers UserGroups `json:"changeFollowers,omitzero"`

	// CommentFollowers is the list of users, teams or clients/companies that will
	// receive notifications when a comment is added to the task.
	CommentFollowers UserGroups `json:"commentFollowers,omitzero"`

	// CompleteFollowers is the list of users, teams or clients/companies that
	// will receive notifications when the task is completed.
	CompleteFollowers UserGroups `json:"completeFollowers,omitzero"`

	// Private set to true limits who can see the task to GrantAccessTo. A task
	// in a private tasklist, or a subtask of a private task, takes its parent's
	// privacy and ignores this.
	Private *bool `json:"private,omitempty"`

	// GrantAccessTo is who can see the task when Private is true. Users must be
	// on the project, and an invalid list falls back to the owner company.
	GrantAccessTo *UserGroups `json:"grantAccessTo,omitempty"`
}

// NewTaskCreateRequest creates a new TaskCreateRequest with the provided name
// in a specific tasklist.
func NewTaskCreateRequest(tasklistID int64, name string) TaskCreateRequest {
	return TaskCreateRequest{
		Path: TaskCreateRequestPath{
			TasklistID: tasklistID,
		},
		Name: name,
	}
}

// HTTPRequest creates an HTTP request for the TaskCreateRequest.
func (t TaskCreateRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := fmt.Sprintf("%s/projects/api/v3/tasklists/%d/tasks.json", server, t.Path.TasklistID)

	payload := struct {
		Task         TaskCreateRequest `json:"task"`
		Options      TaskOptions       `json:"taskOptions"`
		Predecessors []TaskPredecessor `json:"predecessors,omitempty"`
		Attachments  TaskAttachments   `json:"attachments,omitzero"`
		Workflows    TaskWorkflows     `json:"workflows,omitzero"`
	}{
		Task:         t,
		Options:      t.Options,
		Predecessors: t.Predecessors,
		Attachments:  t.Attachments,
		Workflows:    t.Workflows,
	}

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(payload); err != nil {
		return nil, fmt.Errorf("failed to encode create task request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uri, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// TaskCreateResponse represents the response body for creating a new task.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/post-projects-api-v3-tasklists-tasklist-id-tasks-json
type TaskCreateResponse struct {
	// Task is the created task.
	Task Task `json:"task"`
}

// HandleHTTPResponse handles the HTTP response for the TaskCreateResponse.
// If some unexpected HTTP status code is returned by the API, a twapi.HTTPError
// is returned.
func (t *TaskCreateResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusCreated {
		return twapi.NewHTTPError(resp, "failed to create task")
	}
	if err := json.NewDecoder(resp.Body).Decode(t); err != nil {
		return fmt.Errorf("failed to decode create task response: %w", err)
	}
	if t.Task.ID == 0 {
		return fmt.Errorf("create task response does not contain a valid identifier")
	}
	return nil
}

// TaskCreate creates a new task using the provided request and returns the
// response.
func TaskCreate(
	ctx context.Context,
	engine *twapi.Engine,
	req TaskCreateRequest,
) (*TaskCreateResponse, error) {
	return twapi.Execute[TaskCreateRequest, *TaskCreateResponse](ctx, engine, req)
}

// TaskUpdateRequestPath contains the path parameters for updating a task.
type TaskUpdateRequestPath struct {
	// ID is the unique identifier of the task to be updated.
	ID int64
}

// TaskUpdateRequest represents the request body for updating a task.
// Besides the identifier, all other fields are optional. When a field is not
// provided, it will not be modified.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/patch-projects-api-v3-tasks-task-id-json
type TaskUpdateRequest struct {
	// Path contains the path parameters for the request.
	Path TaskUpdateRequestPath `json:"-"`

	// Options contains extra behaviour parameters for updating a task, such as
	// enabling notifications for the task actions.
	Options TaskOptions `json:"-"`

	// Name is the name of the task
	Name *string `json:"name,omitempty"`

	// Description is an optional description of the task. It supports plain text
	// or Markdown formatting.
	Description *string `json:"description,omitempty"`

	// Priority is the priority of the task. It can be "none", "low", "medium" or
	// "high".
	Priority *string `json:"priority,omitempty"`

	// Progress is the progress of the task, in percentage (0-100).
	Progress *int64 `json:"progress,omitempty"`

	// StartAt is the date and time when the task is scheduled to start.
	StartAt *twapi.Date `json:"startAt,omitempty"`

	// DueAt is the date and time when the task is scheduled to be completed.
	DueAt *twapi.Date `json:"dueAt,omitempty"`

	// ClearStartAt removes the task's start date. It cannot be combined with
	// StartAt.
	ClearStartAt bool `json:"-"`

	// ClearDueAt removes the task's due date. It cannot be combined with DueAt.
	// The task then falls back to its milestone's due date, if it has one.
	ClearDueAt bool `json:"-"`

	// EstimatedMinutes is the estimated time to complete the task, in minutes.
	EstimatedMinutes *int64 `json:"estimatedMinutes,omitempty"`

	// TasklistID is the identifier of the tasklist that will contain the task. If
	// provided, the task and its subtasks are moved to this tasklist. The task
	// keeps its own parent only if that parent is already in the destination,
	// otherwise it becomes top-level. Use TaskMoveRequest to move a task to
	// another project.
	TasklistID *int64 `json:"tasklistId,omitempty"`

	// ParentTaskID is the identifier of the parent task, if this task is a
	// subtask. If provided, the task will be moved under this parent task, which
	// must share the task's tasklist. Nil leaves the link alone;
	// TaskDetachFromParent promotes the task to top level.
	ParentTaskID *int64 `json:"parentTaskId,omitempty"`

	// Assignees is the list of users, teams or clients/companies assigned to this
	// task.
	Assignees *UserGroups `json:"assignees,omitempty"`

	// TagIDs is the list of tag IDs associated with this task.
	TagIDs []int64 `json:"tagIds,omitempty"`

	// ClearTags removes every tag from the task. It cannot be combined with
	// TagIDs.
	ClearTags bool `json:"-"`

	// Predecessors is the list of task predecessors associated with this task.
	Predecessors []TaskPredecessor `json:"-"`

	// Attachments is the set of files to attach to the task: files that already
	// exist in the project, files uploaded with PendingFileCreate, or both. It is
	// additive, so files already attached to the task are left alone.
	Attachments TaskAttachments `json:"-"`

	// Workflows moves the task to a stage of a workflow it is already in.
	Workflows TaskWorkflows `json:"-"`

	// ChangeFollowers is the list of users, teams or clients/companies that will
	// receive notifications when the task is updated.
	ChangeFollowers *UserGroups `json:"changeFollowers,omitempty"`

	// CommentFollowers is the list of users, teams or clients/companies that will
	// receive notifications when a comment is added to the task.
	CommentFollowers *UserGroups `json:"commentFollowers,omitempty"`

	// CompleteFollowers is the list of users, teams or clients/companies that
	// will receive notifications when the task is completed.
	CompleteFollowers *UserGroups `json:"completeFollowers,omitempty"`

	// Private set to true limits who can see the task to GrantAccessTo; false
	// makes it visible to everyone on the project. A task in a private tasklist,
	// or a subtask of a private task, keeps its parent's privacy.
	Private *bool `json:"private,omitempty"`

	// GrantAccessTo is who can see the task when Private is true. It replaces
	// the current list; omitted, a private task keeps its list. Users must be
	// on the project, and an invalid list falls back to the owner company.
	GrantAccessTo *UserGroups `json:"grantAccessTo,omitempty"`
}

// NewTaskUpdateRequest creates a new TaskUpdateRequest with the
// provided task ID. The ID is required to update a task.
func NewTaskUpdateRequest(taskID int64) TaskUpdateRequest {
	return TaskUpdateRequest{
		Path: TaskUpdateRequestPath{
			ID: taskID,
		},
	}
}

// HTTPRequest creates an HTTP request for the TaskUpdateRequest.
func (t TaskUpdateRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/projects/api/v3/tasks/" + strconv.FormatInt(t.Path.ID, 10) + ".json"

	if t.ClearStartAt && t.StartAt != nil {
		return nil, errors.New("ClearStartAt cannot be combined with StartAt")
	}
	if t.ClearDueAt && t.DueAt != nil {
		return nil, errors.New("ClearDueAt cannot be combined with DueAt")
	}
	if t.ClearTags && len(t.TagIDs) > 0 {
		return nil, errors.New("ClearTags cannot be combined with TagIDs")
	}

	// The endpoint clears a date on an explicit null and leaves it alone when
	// the key is missing, which the *twapi.Date fields cannot express. It
	// removes every tag on an empty list, which omitempty drops from TagIDs.
	// These fields shadow them in the encoding.
	task := struct {
		TaskUpdateRequest
		StartAt json.RawMessage `json:"startAt,omitempty"`
		DueAt   json.RawMessage `json:"dueAt,omitempty"`
		TagIDs  *[]int64        `json:"tagIds,omitempty"`
	}{TaskUpdateRequest: t}
	switch {
	case t.ClearTags:
		task.TagIDs = &[]int64{}
	case len(t.TagIDs) > 0:
		task.TagIDs = &t.TagIDs
	}
	var err error
	if task.StartAt, err = nullableDate(t.StartAt, t.ClearStartAt); err != nil {
		return nil, fmt.Errorf("failed to encode start date: %w", err)
	}
	if task.DueAt, err = nullableDate(t.DueAt, t.ClearDueAt); err != nil {
		return nil, fmt.Errorf("failed to encode due date: %w", err)
	}

	payload := struct {
		Task         any               `json:"task"`
		Options      TaskOptions       `json:"taskOptions"`
		Predecessors []TaskPredecessor `json:"predecessors,omitempty"`
		Attachments  TaskAttachments   `json:"attachments,omitzero"`
		Workflows    TaskWorkflows     `json:"workflows,omitzero"`
	}{
		Task:         task,
		Options:      t.Options,
		Predecessors: t.Predecessors,
		Attachments:  t.Attachments,
		Workflows:    t.Workflows,
	}

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(payload); err != nil {
		return nil, fmt.Errorf("failed to encode update task request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uri, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// TaskUpdateResponse represents the response body for updating a task.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/patch-projects-api-v3-tasks-task-id-json
type TaskUpdateResponse struct {
	// Task is the updated task.
	Task Task `json:"task"`
}

// HandleHTTPResponse handles the HTTP response for the TaskUpdateResponse.
// If some unexpected HTTP status code is returned by the API, a twapi.HTTPError
// is returned.
func (t *TaskUpdateResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to update task")
	}
	if err := json.NewDecoder(resp.Body).Decode(t); err != nil {
		return fmt.Errorf("failed to decode update task response: %w", err)
	}
	return nil
}

// TaskUpdate updates a task using the provided request and returns the
// response.
func TaskUpdate(
	ctx context.Context,
	engine *twapi.Engine,
	req TaskUpdateRequest,
) (*TaskUpdateResponse, error) {
	return twapi.Execute[TaskUpdateRequest, *TaskUpdateResponse](ctx, engine, req)
}

// TaskDeleteRequestPath contains the path parameters for deleting a task.
type TaskDeleteRequestPath struct {
	// ID is the unique identifier of the task to be deleted.
	ID int64
}

// TaskDeleteRequest represents the request body for deleting a task.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/delete-projects-api-v3-tasks-task-id-json
type TaskDeleteRequest struct {
	// Path contains the path parameters for the request.
	Path TaskDeleteRequestPath
}

// NewTaskDeleteRequest creates a new TaskDeleteRequest with the
// provided task ID.
func NewTaskDeleteRequest(taskID int64) TaskDeleteRequest {
	return TaskDeleteRequest{
		Path: TaskDeleteRequestPath{
			ID: taskID,
		},
	}
}

// HTTPRequest creates an HTTP request for the TaskDeleteRequest.
func (t TaskDeleteRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/projects/api/v3/tasks/" + strconv.FormatInt(t.Path.ID, 10) + ".json"

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, uri, nil)
	if err != nil {
		return nil, err
	}

	return req, nil
}

// TaskDeleteResponse represents the response body for deleting a task.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/delete-projects-api-v3-tasks-task-id-json
type TaskDeleteResponse struct{}

// HandleHTTPResponse handles the HTTP response for the TaskDeleteResponse.
// If some unexpected HTTP status code is returned by the API, a twapi.HTTPError
// is returned.
func (t *TaskDeleteResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to delete task")
	}
	if err := json.NewDecoder(resp.Body).Decode(t); err != nil {
		return fmt.Errorf("failed to decode delete task response: %w", err)
	}
	return nil
}

// TaskDelete deletes a task using the provided request and returns the
// response.
func TaskDelete(
	ctx context.Context,
	engine *twapi.Engine,
	req TaskDeleteRequest,
) (*TaskDeleteResponse, error) {
	return twapi.Execute[TaskDeleteRequest, *TaskDeleteResponse](ctx, engine, req)
}

// TaskCompleteRequestPath contains the path parameters for completing a task.
type TaskCompleteRequestPath struct {
	// ID is the unique identifier of the task to be marked as complete.
	ID int64
}

// TaskCompleteRequest represents the request body for completing a task.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/tasks/put-tasks-id-complete-json
type TaskCompleteRequest struct {
	// Path contains the path parameters for the request.
	Path TaskCompleteRequestPath `json:"-"`
}

// NewTaskCompleteRequest creates a new TaskCompleteRequest with the provided
// task ID. The ID is required to complete a task.
func NewTaskCompleteRequest(taskID int64) TaskCompleteRequest {
	return TaskCompleteRequest{
		Path: TaskCompleteRequestPath{
			ID: taskID,
		},
	}
}

// HTTPRequest creates an HTTP request for the TaskCompleteRequest.
func (t TaskCompleteRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/tasks/" + strconv.FormatInt(t.Path.ID, 10) + "/complete.json"

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uri, nil)
	if err != nil {
		return nil, err
	}

	return req, nil
}

// TaskCompleteResponse represents the response body for completing a task.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/tasks/put-tasks-id-complete-json
type TaskCompleteResponse struct{}

// HandleHTTPResponse handles the HTTP response for the TaskCompleteResponse.
// If some unexpected HTTP status code is returned by the API, a twapi.HTTPError
// is returned.
func (t *TaskCompleteResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to complete task")
	}
	return nil
}

// TaskComplete marks a task as complete using the provided request and returns
// the response.
func TaskComplete(
	ctx context.Context,
	engine *twapi.Engine,
	req TaskCompleteRequest,
) (*TaskCompleteResponse, error) {
	return twapi.Execute[TaskCompleteRequest, *TaskCompleteResponse](ctx, engine, req)
}

// TaskBulkCompleteRequest represents the request body for completing many
// tasks in a single call.
//
// The tasks are completed one after the other, and a failing task does not
// stop the rest. The call reports one outcome for all of them, though: see
// TaskBulkCompleteResponse.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/tasks/put-tasks-complete-json
type TaskBulkCompleteRequest struct {
	// IDs is the list of task IDs to complete. The endpoint reads them as a
	// comma-separated list.
	IDs LegacyNumericList `json:"taskIds"`
}

// NewTaskBulkCompleteRequest creates a new TaskBulkCompleteRequest with the
// provided task IDs. At least one ID is required.
func NewTaskBulkCompleteRequest(taskIDs []int64) TaskBulkCompleteRequest {
	return TaskBulkCompleteRequest{
		IDs: taskIDs,
	}
}

// HTTPRequest creates an HTTP request for the TaskBulkCompleteRequest.
func (t TaskBulkCompleteRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	if len(t.IDs) == 0 {
		return nil, fmt.Errorf("at least one task ID is required to bulk complete tasks")
	}
	uri := server + "/tasks/complete.json"

	// no envelope on this endpoint, the parameters are read from the top level
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(t); err != nil {
		return nil, fmt.Errorf("failed to encode bulk complete tasks request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uri, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// TaskBulkCompleteResponse represents the response body for completing many
// tasks in a single call.
//
// A successful response means every requested task is now complete. When any
// task fails, the call returns a twapi.HTTPError describing the last failure
// only, while the other tasks are still completed; read them back to learn
// which ones were.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/tasks/put-tasks-complete-json
type TaskBulkCompleteResponse struct {
	// AffectedTaskIDs lists the tasks the completions touched, as reported by
	// the API. It may repeat entries.
	AffectedTaskIDs LegacyNumericList `json:"affectedTaskIds"`
}

// HandleHTTPResponse handles the HTTP response for the
// TaskBulkCompleteResponse. If some unexpected HTTP status code is returned by
// the API, a twapi.HTTPError is returned.
func (t *TaskBulkCompleteResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to bulk complete tasks")
	}
	if err := json.NewDecoder(resp.Body).Decode(t); err != nil {
		return fmt.Errorf("failed to decode bulk complete tasks response: %w", err)
	}
	return nil
}

// TaskBulkComplete marks many tasks as complete in a single API call.
func TaskBulkComplete(
	ctx context.Context,
	engine *twapi.Engine,
	req TaskBulkCompleteRequest,
) (*TaskBulkCompleteResponse, error) {
	return twapi.Execute[TaskBulkCompleteRequest, *TaskBulkCompleteResponse](ctx, engine, req)
}

// TaskUncompleteRequestPath contains the path parameters for reopening a task.
type TaskUncompleteRequestPath struct {
	// ID is the unique identifier of the task to be reopened.
	ID int64
}

// TaskUncompleteRequest represents the request body for reopening a completed
// task.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/tasks/put-tasks-id-uncomplete-json
type TaskUncompleteRequest struct {
	// Path contains the path parameters for the request.
	Path TaskUncompleteRequestPath `json:"-"`
}

// NewTaskUncompleteRequest creates a new TaskUncompleteRequest with the
// provided task ID. The ID is required to reopen a task.
func NewTaskUncompleteRequest(taskID int64) TaskUncompleteRequest {
	return TaskUncompleteRequest{
		Path: TaskUncompleteRequestPath{
			ID: taskID,
		},
	}
}

// HTTPRequest creates an HTTP request for the TaskUncompleteRequest.
func (t TaskUncompleteRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/tasks/" + strconv.FormatInt(t.Path.ID, 10) + "/uncomplete.json"

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uri, nil)
	if err != nil {
		return nil, err
	}

	return req, nil
}

// TaskUncompleteResponse represents the response body for reopening a task.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/tasks/put-tasks-id-uncomplete-json
type TaskUncompleteResponse struct{}

// HandleHTTPResponse handles the HTTP response for the TaskUncompleteResponse.
// If some unexpected HTTP status code is returned by the API, a twapi.HTTPError
// is returned.
func (t *TaskUncompleteResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to uncomplete task")
	}
	return nil
}

// TaskUncomplete reopens a completed task using the provided request and
// returns the response.
func TaskUncomplete(
	ctx context.Context,
	engine *twapi.Engine,
	req TaskUncompleteRequest,
) (*TaskUncompleteResponse, error) {
	return twapi.Execute[TaskUncompleteRequest, *TaskUncompleteResponse](ctx, engine, req)
}

// TaskDetachFromParent is the ParentTaskID value that detaches a subtask,
// promoting it to top level. Null does nothing.
const TaskDetachFromParent int64 = 0

// TaskMoveRequestPath contains the path parameters for moving a task.
type TaskMoveRequestPath struct {
	// ID is the unique identifier of the task to be moved.
	ID int64
}

// TaskMoveRequest represents the request body for moving a task to another
// tasklist.
//
// TaskUpdateRequest.TasklistID also moves a task, and carries the subtree just as
// this does. Use this one to move a task to a tasklist in another project, which
// the v3 endpoint rejects.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/tasks/put-tasks-id-move-json
type TaskMoveRequest struct {
	// Path contains the path parameters for the request.
	Path TaskMoveRequestPath `json:"-"`

	// TasklistID is the tasklist that will receive the task, along with its
	// subtasks. It may belong to another project. Zero means the Inbox list.
	TasklistID int64 `json:"taskListId"`

	// ParentTaskID sets the moved task's parent. Nil detaches, unlike elsewhere in
	// the SDK — pass the current parent to keep the task a subtask.
	ParentTaskID *int64 `json:"parentTaskId,omitempty"`

	// RemoveDependencies drops the task's dependencies instead of carrying them.
	RemoveDependencies bool `json:"removeDependencies,omitempty"`
}

// NewTaskMoveRequest creates a new TaskMoveRequest with the provided task and
// tasklist IDs. Both are required to move a task.
func NewTaskMoveRequest(taskID, tasklistID int64) TaskMoveRequest {
	return TaskMoveRequest{
		Path: TaskMoveRequestPath{
			ID: taskID,
		},
		TasklistID: tasklistID,
	}
}

// HTTPRequest creates an HTTP request for the TaskMoveRequest.
func (t TaskMoveRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/tasks/" + strconv.FormatInt(t.Path.ID, 10) + "/move.json"

	// no envelope on this endpoint, unlike task create and update
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(t); err != nil {
		return nil, fmt.Errorf("failed to encode move task request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uri, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// TaskMoveResponse represents the response body for moving a task to another
// tasklist.
//
// https://apidocs.teamwork.com/docs/teamwork/v1/tasks/put-tasks-id-move-json
type TaskMoveResponse struct {
	// AffectedTaskIDs is a partial list, with duplicates: the moved task and its
	// direct children, but not deeper descendants, which move all the same. Read
	// the subtree to learn what changed tasklist.
	AffectedTaskIDs LegacyNumericList `json:"affectedTaskIds"`

	// AffectedTasklistIDs is the tasklist the task left and the one it joined.
	AffectedTasklistIDs LegacyNumericList `json:"affectedTaskListIds"`

	// AffectedProjectIDs is set when the move crossed projects.
	AffectedProjectIDs LegacyNumericList `json:"affectedProjectIds"`
}

// HandleHTTPResponse handles the HTTP response for the TaskMoveResponse. If some
// unexpected HTTP status code is returned by the API, a twapi.HTTPError is
// returned.
func (t *TaskMoveResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to move task")
	}
	if err := json.NewDecoder(resp.Body).Decode(t); err != nil {
		return fmt.Errorf("failed to decode move task response: %w", err)
	}
	return nil
}

// TaskMove moves a task, together with every subtask beneath it, to another
// tasklist using the provided request and returns the response.
func TaskMove(
	ctx context.Context,
	engine *twapi.Engine,
	req TaskMoveRequest,
) (*TaskMoveResponse, error) {
	return twapi.Execute[TaskMoveRequest, *TaskMoveResponse](ctx, engine, req)
}

// TaskRequestSideload contains the possible sideload options when loading
// tasks.
type TaskRequestSideload string

// List of possible sideload options for TaskRequestSideload.
const (
	TaskRequestSideloadCustomFields      TaskRequestSideload = "customfields"
	TaskRequestSideloadCustomFieldValues TaskRequestSideload = "customfieldtasks"
	TaskRequestSideloadProjects          TaskRequestSideload = "projects"
	TaskRequestSideloadTasklists         TaskRequestSideload = "tasklists"
)

// TaskRequestFilters contains the filters for loading tasks.
type TaskRequestFilters struct {
	// IncludeRelatedTasks IDs of active subtasks, dependencies and predecessors.
	// This will populate fields like Predecessors field in the response.
	IncludeRelatedTasks bool

	// IncludeCompletedPredecessors indicates whether to include completed
	// predecessors.
	IncludeCompletedPredecessors bool

	// IncludeTasksWithoutDueDates indicates whether to include tasks without due
	// dates. By default tasks without due dates are included.
	IncludeTasksWithoutDueDates *bool

	// Include specifies related resources to include.
	Include []TaskRequestSideload
}

func (p TaskRequestFilters) apply(req *http.Request) {
	query := req.URL.Query()
	if p.IncludeRelatedTasks {
		query.Set("includeRelatedTasks", "true")
	}
	if p.IncludeCompletedPredecessors {
		query.Set("includeCompletedPredecessors", "true")
	}
	if p.IncludeTasksWithoutDueDates != nil {
		query.Set("includeTasksWithoutDueDates", strconv.FormatBool(*p.IncludeTasksWithoutDueDates))
	}
	if len(p.Include) > 0 {
		includes := make([]string, len(p.Include))
		for i, include := range p.Include {
			includes[i] = string(include)
		}
		query.Set("include", strings.Join(includes, ","))
	}
	req.URL.RawQuery = query.Encode()
}

// TaskGetRequestPath contains the path parameters for loading a single task.
type TaskGetRequestPath struct {
	// ID is the unique identifier of the task to be retrieved.
	ID int64 `json:"id"`
}

// TaskGetRequestFilters contains the filters for loading a single task.
type TaskGetRequestFilters struct {
	TaskRequestFilters

	// HideDeleted answers a deleted task with 404 instead of returning it. By
	// default this endpoint serves a deleted task with 200, unlike the list
	// endpoint, which never includes one — so a caller that only wants live
	// tasks has to ask for it. Only this endpoint reads the parameter.
	HideDeleted bool
}

func (t TaskGetRequestFilters) apply(req *http.Request) {
	t.TaskRequestFilters.apply(req)

	query := req.URL.Query()
	if t.HideDeleted {
		query.Set("hideDeleted", "true")
	}
	req.URL.RawQuery = query.Encode()
}

// TaskGetRequest represents the request body for loading a single task.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/get-projects-api-v3-tasks-task-id-json
type TaskGetRequest struct {
	// Path contains the path parameters for the request.
	Path TaskGetRequestPath

	// Filters contains the filters for loading a single task.
	Filters TaskGetRequestFilters

	// Fields restricts the attributes returned for the task and each of its
	// sideloads. Each slot of TaskGetFields is a separate `fields[entity]=…`
	// selection; populated slots restrict the response, empty slots return the
	// API default. Use the generated TaskField constants to ensure values
	// match real attributes.
	Fields TaskGetFields
}

// NewTaskGetRequest creates a new TaskGetRequest with the provided
// task ID. The ID is required to load a task.
func NewTaskGetRequest(taskID int64) TaskGetRequest {
	return TaskGetRequest{
		Path: TaskGetRequestPath{
			ID: taskID,
		},
	}
}

// HTTPRequest creates an HTTP request for the TaskGetRequest.
func (t TaskGetRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/projects/api/v3/tasks/" + strconv.FormatInt(t.Path.ID, 10) + ".json"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}
	t.Filters.apply(req)

	query := req.URL.Query()
	t.Fields.apply(query)
	req.URL.RawQuery = query.Encode()

	return req, nil
}

// TaskGetResponse contains all the information related to a task.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/get-projects-api-v3-tasks-task-id-json
//
// sparsefields:get
type TaskGetResponse struct {
	Task Task `json:"task"`

	// Included contains related objects included in the response.
	Included struct {
		// CustomFields contains the custom fields associated with the task.
		//
		// The key is the string representation of the custom field ID.
		CustomFields map[string]CustomField `json:"customfields,omitempty"`
		// CustomFieldValues contains the values of the custom fields associated
		// with the task.
		//
		// The key is the string representation of the custom field value ID.
		CustomFieldValues map[string]CustomFieldValue `json:"customfieldTasks,omitempty"`
		// Projects contains the project the task's tasklist belongs to.
		//
		// The key is the string representation of Tasklist.Project's ID.
		Projects map[string]Project `json:"projects,omitempty"`
		// Tasklists contains the tasklist the task belongs to.
		//
		// The key is the string representation of Task.Tasklist's ID.
		Tasklists map[string]Tasklist `json:"tasklists,omitempty"`
	} `json:"included"`
}

// HandleHTTPResponse handles the HTTP response for the TaskGetResponse. If some
// unexpected HTTP status code is returned by the API, a twapi.HTTPError is
// returned.
func (t *TaskGetResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to retrieve task")
	}

	if err := json.NewDecoder(resp.Body).Decode(t); err != nil {
		return fmt.Errorf("failed to decode retrieve task response: %w", err)
	}
	return nil
}

// TaskGet retrieves a single task using the provided request and returns the
// response.
func TaskGet(
	ctx context.Context,
	engine *twapi.Engine,
	req TaskGetRequest,
) (*TaskGetResponse, error) {
	return twapi.Execute[TaskGetRequest, *TaskGetResponse](ctx, engine, req)
}

// TaskListRequestPath contains the path parameters for loading multiple tasks.
type TaskListRequestPath struct {
	// ProjectID is the unique identifier of the project whose tasks are to be
	// retrieved.
	ProjectID int64
	// TasklistID is the unique identifier of the tasklist whose tasks are to be
	// retrieved. If provided, the ProjectID is ignored.
	TasklistID int64
}

// TaskOrderBy identifies the attributes a task list can be ordered by.
type TaskOrderBy string

// Supported task order-by values.
const (
	TaskOrderByID                   TaskOrderBy = "id"
	TaskOrderByStartDate            TaskOrderBy = "startdate"
	TaskOrderByCreatedAt            TaskOrderBy = "createdat"
	TaskOrderByPriority             TaskOrderBy = "priority"
	TaskOrderByProject              TaskOrderBy = "project"
	TaskOrderByFlattenedTasklist    TaskOrderBy = "flattenedtasklist"
	TaskOrderByCompany              TaskOrderBy = "company"
	TaskOrderByManual               TaskOrderBy = "manual"
	TaskOrderByActive               TaskOrderBy = "active"
	TaskOrderByCompletedAt          TaskOrderBy = "completedat"
	TaskOrderByDueStartDate         TaskOrderBy = "duestartdate"
	TaskOrderByAllDates             TaskOrderBy = "alldates"
	TaskOrderByTasklistName         TaskOrderBy = "tasklistname"
	TaskOrderByTasklistDisplayOrder TaskOrderBy = "tasklistdisplayorder"
	TaskOrderByTasklistID           TaskOrderBy = "tasklistid"
	TaskOrderByDueDate              TaskOrderBy = "duedate"
	TaskOrderByUpdatedAt            TaskOrderBy = "updatedat"
	TaskOrderByTaskName             TaskOrderBy = "taskname"
	TaskOrderByCreatedBy            TaskOrderBy = "createdby"
	TaskOrderByCompletedBy          TaskOrderBy = "completedby"
	TaskOrderByAssignedTo           TaskOrderBy = "assignedto"
	TaskOrderByTaskStatus           TaskOrderBy = "taskstatus"
	TaskOrderByTaskDueDate          TaskOrderBy = "taskduedate"
	TaskOrderByCustomField          TaskOrderBy = "customfield"
	TaskOrderByEstimatedTime        TaskOrderBy = "estimatedtime"
	TaskOrderByBoardColumn          TaskOrderBy = "boardcolumn"
	TaskOrderByTaskGroupID          TaskOrderBy = "taskgroupid"
	TaskOrderByTaskGroupName        TaskOrderBy = "taskgroupname"
	TaskOrderByTaskGroup            TaskOrderBy = "taskgroup"
	TaskOrderByDisplayOrder         TaskOrderBy = "displayorder"
	TaskOrderByProjectManual        TaskOrderBy = "projectmanual"
	TaskOrderByStageDisplayOrder    TaskOrderBy = "stagedisplayorder"
	TaskOrderByStage                TaskOrderBy = "stage"
	TaskOrderByParentTask           TaskOrderBy = "parenttask"
)

// TaskDateFilter selects tasks by where their dates fall relative to today, in
// the calling user's own timezone. It is the `taskFilter` query parameter, and
// its values are the words the task UI puts in front of users.
type TaskDateFilter string

// Supported task date filters. The endpoint applies TaskDateFilterAnytime when
// none is sent, and rejects an unknown value with 400.
const (
	// TaskDateFilterAnytime applies no date restriction. It is the endpoint's
	// default.
	TaskDateFilterAnytime TaskDateFilter = "anytime"

	// TaskDateFilterOverdue returns tasks due before today that are not
	// completed. A task with no due date is matched on its milestone's. Completed
	// tasks never match, even with IncludeCompletedTasks set.
	TaskDateFilterOverdue TaskDateFilter = "overdue"

	// TaskDateFilterToday returns tasks due today, and does not add the overdue
	// ones.
	TaskDateFilterToday TaskDateFilter = "today"

	// TaskDateFilterTomorrow returns tasks due tomorrow.
	TaskDateFilterTomorrow TaskDateFilter = "tomorrow"

	// TaskDateFilterYesterday returns tasks due yesterday.
	TaskDateFilterYesterday TaskDateFilter = "yesterday"

	// TaskDateFilterThisWeek returns tasks due in the calendar week containing
	// today, including the days of it that have already passed. The week starts
	// on the calling user's start-of-week setting.
	TaskDateFilterThisWeek TaskDateFilter = "thisweek"

	// TaskDateFilterUpcoming returns tasks due today or later.
	TaskDateFilterUpcoming TaskDateFilter = "upcoming"

	// TaskDateFilterStarted returns tasks whose start date has arrived and whose
	// due date has not passed: start date on or before today, and either no due
	// date at all or one falling today or later. A task that started and is
	// already overdue does not match.
	TaskDateFilterStarted TaskDateFilter = "started"

	// TaskDateFilterWithin7 returns tasks due between today and 7 days from
	// today, both included.
	TaskDateFilterWithin7 TaskDateFilter = "within7"

	// TaskDateFilterWithin14 returns tasks due between today and 14 days from
	// today, both included.
	TaskDateFilterWithin14 TaskDateFilter = "within14"

	// TaskDateFilterWithin30 returns tasks due between today and 30 days from
	// today, both included.
	TaskDateFilterWithin30 TaskDateFilter = "within30"

	// TaskDateFilterWithin365 returns tasks due between today and 365 days from
	// today, both included.
	TaskDateFilterWithin365 TaskDateFilter = "within365"

	// TaskDateFilterNoDate returns tasks with no start date, no due date and no
	// milestone.
	TaskDateFilterNoDate TaskDateFilter = "nodate"

	// TaskDateFilterNoDueDate returns tasks with no due date and no milestone to
	// borrow one from.
	TaskDateFilterNoDueDate TaskDateFilter = "noduedate"

	// TaskDateFilterNoStartDate returns tasks with no start date, whatever their
	// due date.
	TaskDateFilterNoStartDate TaskDateFilter = "nostartdate"

	// TaskDateFilterHasDate returns tasks carrying a start date or a due date.
	TaskDateFilterHasDate TaskDateFilter = "hasdate"
)

// TaskListRequestFilters contains the filters for loading multiple tasks.
type TaskListRequestFilters struct {
	TaskRequestFilters

	// SearchTerm is an optional search term to filter tasks by name, description
	// or tasklist's name.
	SearchTerm string

	// ProjectIDs is an optional list of project IDs to filter tasks by the
	// project they belong to, sent as `projectIds`. It is how a request covers
	// several projects at once; Path.ProjectID scopes it to one through the
	// route instead.
	ProjectIDs []int64

	// TasklistIDs is an optional list of tasklist IDs to filter tasks by the
	// tasklist they belong to, sent as `tasklistIds`. It is how a request covers
	// several tasklists at once; Path.TasklistID scopes it to one through the
	// route instead.
	TasklistIDs []int64

	// AssigneeUserIDs is an optional list of User IDs to filter tasks by assigned user.
	AssigneeUserIDs []int64

	// ExcludeAssigneeUserIDs is an optional list of user IDs whose tasks are left
	// out of the results. A task is dropped when any one of the listed users is
	// assigned to it, even when it also carries assignees nobody excluded. A user
	// reached only through a team, company or job-role assignment on the task is
	// not matched, the same way AssigneeUserIDs does not match one.
	//
	// It composes with every other filter, AssigneeUserIDs included: the
	// exclusion is applied on top of whatever the rest matched.
	ExcludeAssigneeUserIDs []int64

	// CreatedAfter is an optional filter to retrieve tasks created at or after a
	// specific date and time. The boundary is inclusive.
	CreatedAfter *time.Time

	// CreatedBefore is an optional filter to retrieve tasks created at or before
	// a specific date and time. The boundary is inclusive.
	CreatedBefore *time.Time

	// CreatedByUserIDs is an optional list of User IDs to filter tasks by
	// creator.
	CreatedByUserIDs []int64

	// UpdatedAfter is an optional filter to retrieve tasks updated after a
	// specific date and time. The boundary is exclusive: a task updated exactly
	// on it does not match.
	UpdatedAfter *time.Time

	// UpdatedBefore is an optional filter to retrieve tasks updated before a
	// specific date and time. The boundary is exclusive: a task updated exactly
	// on it does not match.
	UpdatedBefore *time.Time

	// CompletedAfter is an optional filter to retrieve tasks completed at or
	// after a specific date and time. The boundary is inclusive. Setting it
	// narrows the response to completed tasks, whatever IncludeCompletedTasks
	// says.
	CompletedAfter *time.Time

	// CompletedBefore is an optional filter to retrieve tasks completed at or
	// before a specific date and time. The boundary is inclusive. Setting it
	// narrows the response to completed tasks, whatever IncludeCompletedTasks
	// says.
	CompletedBefore *time.Time

	// IncludeCompleted indicates whether to include completed tasks in the
	// results. When nil or false, completed tasks are excluded (the API default).
	// Set to true to include them.
	IncludeCompleted *bool

	// IncludeCompletedTasklists indicates whether to include tasks that
	// belong to completed tasklists. When nil or false, those tasks are excluded
	// (the API default). Set to true to include them.
	IncludeCompletedTasklists *bool

	// DateFilter selects tasks by where their dates fall relative to today, in
	// the calling user's own timezone. See the TaskDateFilter constants for what
	// each value returns. Left unset it sends nothing and the endpoint applies
	// TaskDateFilterAnytime, which restricts nothing.
	DateFilter TaskDateFilter

	// StartAfter is an optional filter to retrieve tasks whose own start date
	// falls on or after this date, sent as the endpoint's `startDate`. The
	// boundary is inclusive, and a task with no start date of its own never
	// matches — there is no milestone fallback.
	//
	// The endpoint has no upper bound to pair it with. Its companion `endDate`
	// parameter is deliberately not modelled here: on its own it reads the due
	// date rather than a start or end date, which DueBefore already covers, and
	// sending it alongside `startDate` stops the endpoint reading either one as
	// a bound at all — it switches to a window on the due date, and answers 400
	// for a window longer than the maximum it allows.
	StartAfter *twapi.Date

	// DueAfter is an optional filter to retrieve tasks due after a specific date.
	//
	// The boundary rule depends on DueBefore. Set on its own, DueAfter is
	// exclusive and the named day is left out; set alongside DueBefore, the
	// endpoint switches to a range that includes both boundary days. Pass both
	// bounds whenever an inclusive range is what you mean.
	//
	// A task with no due date of its own is matched on its milestone's due date.
	DueAfter *twapi.Date

	// DueBefore is an optional filter to retrieve tasks due before a specific
	// date.
	//
	// The boundary rule depends on DueAfter. Set on its own, DueBefore is
	// exclusive and the named day is left out; set alongside DueAfter, the
	// endpoint switches to a range that includes both boundary days. Pass both
	// bounds whenever an inclusive range is what you mean.
	//
	// A task with no due date of its own is matched on its milestone's due date.
	DueBefore *twapi.Date

	// TagIDs is an optional list of tag IDs to filter tasks by tags.
	TagIDs []int64

	// MatchAllTags is an optional flag to indicate if all tags must match. If set
	// to true, only tasks matching all specified tags will be returned.
	MatchAllTags *bool

	// OnlyUnassigned is an optional flag to only return tasks with no assignee.
	OnlyUnassigned *bool

	// OnlyUnplanned is an optional flag to only return tasks that are
	// unassigned, have no due date, or are missing estimated time.
	OnlyUnplanned *bool

	// OnlyCompleted is an optional flag to only return tasks that are completed.
	OnlyCompleted *bool

	// OrderBy is the field to sort the results by. Use the TaskOrderBy
	// constants. The endpoint defaults to duedate.
	OrderBy TaskOrderBy

	// OrderMode is the direction to sort the results in. See twapi.OrderMode for
	// the supported values. The endpoint defaults to ascending.
	OrderMode twapi.OrderMode

	// OrderByCustomFieldID selects the custom field to sort by. It is only used
	// when OrderBy is TaskOrderByCustomField.
	OrderByCustomFieldID int64

	// Page is the page number to retrieve. Defaults to 1.
	Page int64

	// PageSize is the number of tasks to retrieve per page. Defaults to 50.
	PageSize int64

	// CountMode selects whether the API computes the exact number of tasks
	// matching the filters, reported in Meta.Page.Count. Defaults to
	// twapi.ListCountModeDefault, which leaves the decision to the API.
	CountMode twapi.ListCountMode

	// Fields restricts the attributes returned for the task and each of its
	// sideloads. Each slot of TaskListFields is a separate `fields[entity]=…`
	// selection; populated slots restrict the response, empty slots return the
	// API default. Use the generated TaskField / CustomFieldField /
	// CustomFieldValueField constants to ensure values match real attributes.
	Fields TaskListFields
}

func (t TaskListRequestFilters) apply(req *http.Request) {
	t.TaskRequestFilters.apply(req)

	query := req.URL.Query()
	querySetString(query, "searchTerm", t.SearchTerm)
	querySetInt64s(query, "projectIds", t.ProjectIDs)
	querySetInt64s(query, "tasklistIds", t.TasklistIDs)
	querySetInt64s(query, "responsiblePartyIds", t.AssigneeUserIDs)
	querySetInt64s(query, "excludeResponsiblePartyIds", t.ExcludeAssigneeUserIDs)
	querySetTimestamp(query, "createdAfter", t.CreatedAfter)
	querySetTimestamp(query, "createdBefore", t.CreatedBefore)
	querySetInt64s(query, "createdByUserIds", t.CreatedByUserIDs)
	querySetTimestamp(query, "updatedAfter", t.UpdatedAfter)
	querySetTimestamp(query, "updatedBefore", t.UpdatedBefore)
	querySetTimestamp(query, "completedAfter", t.CompletedAfter)
	querySetTimestamp(query, "completedBefore", t.CompletedBefore)
	querySetBool(query, "includeCompletedTasks", t.IncludeCompleted)
	querySetBool(query, "showCompletedLists", t.IncludeCompletedTasklists)
	querySetString(query, "taskFilter", t.DateFilter)
	querySetDate(query, "startDate", t.StartAfter)
	querySetDate(query, "dueAfter", t.DueAfter)
	querySetDate(query, "dueBefore", t.DueBefore)
	querySetInt64s(query, "tagIds", t.TagIDs)
	querySetBool(query, "matchAllTags", t.MatchAllTags)
	querySetBool(query, "onlyUnassignedTasks", t.OnlyUnassigned)
	querySetBool(query, "onlyUnplanned", t.OnlyUnplanned)
	querySetBool(query, "completedOnly", t.OnlyCompleted)
	querySetString(query, "orderBy", t.OrderBy)
	querySetString(query, "orderMode", t.OrderMode)
	querySetInt64(query, "orderByCustomFieldId", t.OrderByCustomFieldID)
	querySetInt64(query, "page", t.Page)
	querySetInt64(query, "pageSize", t.PageSize)
	t.CountMode.Apply(query)
	t.Fields.apply(query)
	req.URL.RawQuery = query.Encode()
}

// TaskListRequest represents the request body for loading multiple tasks.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/get-projects-api-v3-tasks-json
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/get-projects-api-v3-projects-project-id-tasks-json
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/get-projects-api-v3-tasklists-tasklist-id-tasks-json
type TaskListRequest struct {
	// Path contains the path parameters for the request.
	Path TaskListRequestPath

	// Filters contains the filters for loading multiple tasks.
	Filters TaskListRequestFilters
}

// NewTaskListRequest creates a new TaskListRequest with default values.
func NewTaskListRequest() TaskListRequest {
	return TaskListRequest{
		Filters: TaskListRequestFilters{
			Page:     1,
			PageSize: 50,
		},
	}
}

// HTTPRequest creates an HTTP request for the TaskListRequest.
func (t TaskListRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	var uri string
	switch {
	case t.Path.TasklistID > 0:
		uri = fmt.Sprintf("%s/projects/api/v3/tasklists/%d/tasks.json", server, t.Path.TasklistID)
	case t.Path.ProjectID > 0:
		uri = fmt.Sprintf("%s/projects/api/v3/projects/%d/tasks.json", server, t.Path.ProjectID)
	default:
		uri = server + "/projects/api/v3/tasks.json"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}
	t.Filters.apply(req)

	return req, nil
}

// TaskListResponse contains information by multiple tasks matching the request
// filters.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/get-projects-api-v3-tasks-json
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/get-projects-api-v3-projects-project-id-tasks-json
// https://apidocs.teamwork.com/docs/teamwork/v3/tasks/get-projects-api-v3-tasklists-tasklist-id-tasks-json
//
// sparsefields:list
type TaskListResponse struct {
	request TaskListRequest

	// Meta contains metadata about the response, including pagination details.
	Meta twapi.ListMeta `json:"meta"`

	// Tasks is the list of tasks matching the request filters.
	Tasks []Task `json:"tasks"`

	// Included contains related objects included in the response.
	Included struct {
		// CustomFields contains the custom fields associated with the task.
		//
		// The key is the string representation of the custom field ID.
		CustomFields map[string]CustomField `json:"customfields,omitempty"`
		// CustomFieldValues contains the values of the custom fields associated
		// with the task.
		//
		// The key is the string representation of the custom field value ID.
		CustomFieldValues map[string]CustomFieldValue `json:"customfieldTasks,omitempty"`
		// Projects contains the projects the tasks' tasklists belong to, once per
		// project across the page.
		//
		// The key is the string representation of Tasklist.Project's ID.
		Projects map[string]Project `json:"projects,omitempty"`
		// Tasklists contains the tasklists the tasks belong to, once per
		// tasklist across the page.
		//
		// The key is the string representation of Task.Tasklist's ID.
		Tasklists map[string]Tasklist `json:"tasklists,omitempty"`
	} `json:"included"`
}

// HandleHTTPResponse handles the HTTP response for the TaskListResponse. If
// some unexpected HTTP status code is returned by the API, a twapi.HTTPError is
// returned.
func (t *TaskListResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to list tasks")
	}

	if err := json.NewDecoder(resp.Body).Decode(t); err != nil {
		return fmt.Errorf("failed to decode list tasks response: %w", err)
	}
	return nil
}

// SetRequest sets the request used to load this response. This is used for
// pagination purposes, so the Iterate method can return the next page.
func (t *TaskListResponse) SetRequest(req TaskListRequest) {
	t.request = req
	t.Meta.ResolveCount(req.Filters.CountMode)
}

// Iterate returns the request set to the next page, if available. If there
// are no more pages, a nil request is returned.
func (t *TaskListResponse) Iterate() *TaskListRequest {
	if !t.Meta.Page.HasMore {
		return nil
	}
	req := t.request
	req.Filters.Page++
	return &req
}

// TaskList retrieves multiple tasks using the provided request and
// returns the response.
func TaskList(
	ctx context.Context,
	engine *twapi.Engine,
	req TaskListRequest,
) (*TaskListResponse, error) {
	return twapi.Execute[TaskListRequest, *TaskListResponse](ctx, engine, req)
}

// nullableDate encodes a date for a body where null clears the field and an
// empty result leaves the key out.
func nullableDate(date *twapi.Date, remove bool) (json.RawMessage, error) {
	switch {
	case remove:
		return json.RawMessage("null"), nil
	case date != nil:
		return json.Marshal(date)
	default:
		return nil, nil
	}
}
