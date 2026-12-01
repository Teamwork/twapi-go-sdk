package projects_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	twapi "github.com/teamwork/twapi-go-sdk"
	"github.com/teamwork/twapi-go-sdk/projects"
	"github.com/teamwork/twapi-go-sdk/session"
)

var engine *twapi.Engine

var testResources struct {
	CompanyID         int64
	ProjectID         int64
	ProjectCategoryID int64
	TasklistID        int64
	TaskID            int64
	UserID            int64
	MilestoneID       int64
	TagID             int64
	MessageID         int64
	WorkflowID        int64
	WorkflowStageID   int64
}

func TestMain(m *testing.M) {
	var exitCode int
	defer func() {
		os.Exit(exitCode)
	}()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))

	if engine = startEngine(); engine == nil {
		// Integration tests gate on `engine == nil` and skip themselves; run
		// m.Run() so non-integration tests (which need no engine) still execute.
		logger.Info("Missing setup environment variables, skipping integration tests")
		exitCode = m.Run()
		return
	}

	// initialize some resources that can be shared across tests
	testEngine := newMainTestEngine(context.Background(), logger)

	companyID, companyCleanup, err := createCompany(testEngine)
	if err != nil {
		logger.Error("Failed to create company for tests",
			slog.String("error", err.Error()),
		)
		exitCode = 1
		return
	}
	defer companyCleanup()
	testResources.CompanyID = companyID

	projectID, projectCleanup, err := createProject(testEngine)
	if err != nil {
		logger.Error("Failed to create project for tests",
			slog.String("error", err.Error()),
		)
		exitCode = 1
		return
	}
	defer projectCleanup()
	testResources.ProjectID = projectID

	projectCategoryID, projectCategoryCleanup, err := createProjectCategory(testEngine)
	if err != nil {
		logger.Error("Failed to create project category for tests",
			slog.String("error", err.Error()),
		)
		exitCode = 1
		return
	}
	defer projectCategoryCleanup()
	testResources.ProjectCategoryID = projectCategoryID

	tasklistID, tasklistCleanup, err := createTasklist(testEngine, projectID)
	if err != nil {
		logger.Error("Failed to create tasklist for tests",
			slog.String("error", err.Error()),
		)
		exitCode = 1
		return
	}
	defer tasklistCleanup()
	testResources.TasklistID = tasklistID

	taskID, taskCleanup, err := createTask(testEngine, tasklistID)
	if err != nil {
		logger.Error("Failed to create task for tests",
			slog.String("error", err.Error()),
		)
		exitCode = 1
		return
	}
	defer taskCleanup()
	testResources.TaskID = taskID

	userID, userCleanup, err := createUser(testEngine)
	if err != nil {
		logger.Error("Failed to create user for tests",
			slog.String("error", err.Error()),
		)
		exitCode = 1
		return
	}
	defer userCleanup()
	testResources.UserID = userID

	if err := addProjectMember(testEngine, projectID, userID); err != nil {
		logger.Error("Failed to add user to project for tests",
			slog.String("error", err.Error()),
		)
		exitCode = 1
		return
	}

	milestoneID, milestoneCleanup, err := createMilestone(testEngine, projectID, projects.LegacyUserGroups{
		UserIDs: []int64{testResources.UserID},
	})
	if err != nil {
		logger.Error("Failed to create milestone for tests",
			slog.String("error", err.Error()),
		)
		exitCode = 1
		return
	}
	defer milestoneCleanup()
	testResources.MilestoneID = milestoneID

	tagID, tagCleanup, err := createTag(testEngine)
	if err != nil {
		logger.Error("Failed to create tag for tests",
			slog.String("error", err.Error()),
		)
		exitCode = 1
		return
	}
	defer tagCleanup()
	testResources.TagID = tagID

	messageID, messageCleanup, err := createMessage(testEngine, projectID)
	if err != nil {
		logger.Error("Failed to create message for tests",
			slog.String("error", err.Error()),
		)
		exitCode = 1
		return
	}
	defer messageCleanup()
	testResources.MessageID = messageID

	workflowID, workflowCleanup, err := createWorkflow(testEngine)
	if err != nil {
		logger.Error("Failed to create workflow for tests",
			slog.String("error", err.Error()),
		)
		exitCode = 1
		return
	}
	defer workflowCleanup()
	testResources.WorkflowID = workflowID

	_, err = projects.WorkflowProjectLink(
		testEngine.Context(),
		engine,
		projects.NewWorkflowProjectLinkRequest(workflowID, projectID),
	)
	if err != nil {
		logger.Error("Failed to link project to workflow for tests",
			slog.String("error", err.Error()),
		)
		exitCode = 1
		return
	}

	workflowStageID, workflowStageCleanup, err := createWorkflowStage(testEngine, workflowID)
	if err != nil {
		logger.Error("Failed to create workflow stage for tests",
			slog.String("error", err.Error()),
		)
		exitCode = 1
		return
	}
	defer workflowStageCleanup()
	testResources.WorkflowStageID = workflowStageID

	exitCode = m.Run()
}

func startEngine() *twapi.Engine {
	server, token := strings.TrimSuffix(os.Getenv("TWAPI_SERVER"), "/"), os.Getenv("TWAPI_TOKEN")
	if server == "" || token == "" {
		return nil
	}
	return twapi.NewEngine(session.NewBearerToken(token, server), twapi.WithMiddleware(retryNotYetVisible))
}

// retryNotYetVisible retries requests that fail because an entity written a
// moment ago is not yet visible to the next request.
func retryNotYetVisible(next twapi.HTTPClient) twapi.HTTPClient {
	const attempts = 5
	return twapi.HTTPClientFunc(func(req *http.Request) (*http.Response, error) {
		for attempt := 1; ; attempt++ {
			resp, err := next.Do(req)
			if err != nil || attempt == attempts || !isNotYetVisible(req, resp) {
				return resp, err
			}

			retry := req.Clone(req.Context())
			if req.Body != nil && req.Body != http.NoBody {
				if req.GetBody == nil {
					return resp, nil
				}
				body, err := req.GetBody()
				if err != nil {
					return resp, nil
				}
				retry.Body = body
			}
			_ = resp.Body.Close()

			select {
			case <-req.Context().Done():
				return nil, req.Context().Err()
			case <-time.After(time.Duration(1<<(attempt-1)) * 500 * time.Millisecond):
			}
			req = retry
		}
	})
}

// isNotYetVisible reports whether resp can be a missing entity that a retry may
// find. It restores resp.Body when it reads it.
func isNotYetVisible(req *http.Request, resp *http.Response) bool {
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return true // nothing was written, so any method is safe to retry
	case resp.StatusCode >= http.StatusInternalServerError:
		return req.Method != http.MethodPost // a POST may have been applied
	case resp.StatusCode == http.StatusForbidden:
		return req.Method == http.MethodDelete // v1 routes answer 403 for a missing entity
	case resp.StatusCode == http.StatusBadRequest:
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(body))
		return err == nil && bytes.Contains(bytes.ToLower(body), []byte("not found"))
	}
	return false
}

// eventually calls check until it returns true or the timeout ends. Use it for
// reads that follow a write, which can see the old state for a short time.
func eventually(t *testing.T, timeout time.Duration, check func() bool) bool {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for wait := 250 * time.Millisecond; ; wait *= 2 {
		if check() {
			return true
		}
		if time.Now().Add(wait).After(deadline) {
			return false
		}
		time.Sleep(wait)
	}
}

func createProject(t testEngine) (int64, func(), error) {
	project, err := projects.ProjectCreate(t.Context(), engine, projects.ProjectCreateRequest{
		Name: fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
	})
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create project for test: %w", err)
	}
	id := int64(project.ID)
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.ProjectDelete(ctx, engine, projects.NewProjectDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete project after test: %s", err)
		}
	}, nil
}

func createProjectTemplate(t testEngine) (int64, func(), error) {
	project, err := projects.ProjectTemplateCreate(t.Context(), engine, projects.ProjectTemplateCreateRequest{
		ProjectCreateRequest: projects.ProjectCreateRequest{
			Name: fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
		},
	})
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create project template for test: %w", err)
	}
	id := int64(project.ID)
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.ProjectDelete(ctx, engine, projects.NewProjectDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete project template after test: %s", err)
		}
	}, nil
}

func createProjectCategory(t testEngine) (int64, func(), error) {
	projectCategory, err := projects.ProjectCategoryCreate(t.Context(), engine, projects.ProjectCategoryCreateRequest{
		Name:  fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
		Color: new("#00ff00"),
	})
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create project category for test: %w", err)
	}
	id := int64(projectCategory.ID)
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.ProjectCategoryDelete(ctx, engine, projects.NewProjectCategoryDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete project category after test: %s", err)
		}
	}, nil
}

func createTasklist(t testEngine, projectID int64) (int64, func(), error) {
	tasklist, err := projects.TasklistCreate(t.Context(), engine, projects.TasklistCreateRequest{
		Path: projects.TasklistCreateRequestPath{
			ProjectID: projectID,
		},
		Name: fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
	})
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create tasklist for test: %w", err)
	}
	id := int64(tasklist.ID)
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.TasklistDelete(ctx, engine, projects.NewTasklistDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete tasklist after test: %s", err)
		}
	}, nil
}

func createTask(t testEngine, tasklistID int64) (int64, func(), error) {
	taskResponse, err := projects.TaskCreate(t.Context(), engine, projects.TaskCreateRequest{
		Path: projects.TaskCreateRequestPath{
			TasklistID: tasklistID,
		},
		Name: fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
	})
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create task for test: %w", err)
	}
	id := taskResponse.Task.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.TaskDelete(ctx, engine, projects.NewTaskDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete task after test: %s", err)
		}
	}, nil
}

func createSubtask(t testEngine, tasklistID, parentTaskID int64) (int64, func(), error) {
	taskResponse, err := projects.TaskCreate(t.Context(), engine, projects.TaskCreateRequest{
		Path: projects.TaskCreateRequestPath{
			TasklistID: tasklistID,
		},
		Name:         fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
		ParentTaskID: &parentTaskID,
	})
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create subtask for test: %w", err)
	}
	id := taskResponse.Task.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.TaskDelete(ctx, engine, projects.NewTaskDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete subtask after test: %s", err)
		}
	}, nil
}

func createUser(t testEngine) (int64, func(), error) {
	user, err := projects.UserCreate(t.Context(), engine, projects.NewUserCreateRequest(
		fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
		fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
		fmt.Sprintf("testuser%d%d@example.com", time.Now().UnixNano(), rand.Intn(100)),
	))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create user for test: %w", err)
	}
	id := int64(user.ID)
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.UserDelete(ctx, engine, projects.NewUserDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete user after test: %s", err)
		}
	}, nil
}

func addProjectMember(t testEngine, projectID, userID int64) error {
	_, err := projects.ProjectMemberAdd(t.Context(), engine, projects.NewProjectMemberAddRequest(projectID, userID))
	if err != nil {
		return fmt.Errorf("failed to add user %d to project %d: %w", userID, projectID, err)
	}
	return nil
}

func createMilestone(t testEngine, projectID int64, assignees projects.LegacyUserGroups) (int64, func(), error) {
	milestone, err := projects.MilestoneCreate(t.Context(), engine, projects.MilestoneCreateRequest{
		Path: projects.MilestoneCreateRequestPath{
			ProjectID: projectID,
		},
		Name:      fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
		DueAt:     projects.NewLegacyDate(time.Now().Add(24 * time.Hour)), // Due tomorrow
		Assignees: assignees,
	})
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create milestone for test: %w", err)
	}
	id := int64(milestone.ID)
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.MilestoneDelete(ctx, engine, projects.NewMilestoneDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete milestone after test: %s", err)
		}
	}, nil
}

func createAllocation(t testEngine, projectID, userID int64) (int64, func(), error) {
	allocation, err := projects.AllocationCreate(t.Context(), engine, projects.NewAllocationCreateRequest(
		projectID,
		userID,
		fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
		twapi.Date(time.Now()),
		twapi.Date(time.Now().Add(48*time.Hour)),
		4*60*60,
		"#3c8f7c",
	))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create allocation for test: %w", err)
	}
	id := allocation.Allocation.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		// hard delete, so repeated runs do not accumulate soft-deleted rows
		request := projects.NewAllocationDeleteRequest(id)
		request.HardDelete = true
		if _, err := projects.AllocationDelete(ctx, engine, request); err != nil {
			t.Logf("failed to delete allocation after test: %s", err)
		}
	}, nil
}

func createCompany(t testEngine) (int64, func(), error) {
	companyResponse, err := projects.CompanyCreate(t.Context(), engine, projects.CompanyCreateRequest{
		Name: fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
	})
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create company for test: %w", err)
	}
	id := companyResponse.Company.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.CompanyDelete(ctx, engine, projects.NewCompanyDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete company after test: %s", err)
		}
	}, nil
}

func createTag(t testEngine) (int64, func(), error) {
	tagResponse, err := projects.TagCreate(t.Context(), engine, projects.TagCreateRequest{
		Name: fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
	})
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create tag for test: %w", err)
	}
	id := tagResponse.Tag.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.TagDelete(ctx, engine, projects.NewTagDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete tag after test: %s", err)
		}
	}, nil
}

func createTeam(t testEngine) (int64, func(), error) {
	team, err := projects.TeamCreate(t.Context(), engine, projects.NewTeamCreateRequest(
		fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
	))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create team for test: %w", err)
	}
	id := int64(team.ID)
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.TeamDelete(ctx, engine, projects.NewTeamDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete team after test: %s", err)
		}
	}, nil
}

// createPendingFile uploads a file and returns its reference. There is no
// cleanup function: a pending file that is never attached is not visible
// anywhere, and the API offers no way to discard one. Attaching the returned
// reference consumes it, so each caller needs its own.
func createPendingFile(t testEngine) (projects.PendingFileRef, error) {
	name := fmt.Sprintf("test%d%d.txt", time.Now().UnixNano(), rand.Intn(100))
	pendingFile, err := projects.PendingFileCreate(t.Context(), engine,
		projects.NewPendingFileCreateRequest(name, []byte("This is a test file")))
	if err != nil {
		return "", fmt.Errorf("failed to create pending file for test: %w", err)
	}
	return pendingFile.Ref, nil
}

// createFile uploads a file and adds it to a project's files area, so that the
// caller has an identifier it can attach elsewhere and delete afterwards.
func createFile(t testEngine, projectID int64) (int64, func(), error) {
	ref, err := createPendingFile(t)
	if err != nil {
		return 0, nil, err
	}
	file, err := projects.FileCreate(t.Context(), engine, projects.NewFileCreateRequest(projectID, ref))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create file for test: %w", err)
	}
	id := int64(file.ID)
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		if _, err := projects.FileDelete(ctx, engine, projects.NewFileDeleteRequest(id)); err != nil {
			t.Logf("failed to delete file after test: %s", err)
		}
	}, nil
}

func createCommentInTask(t testEngine, taskID int64) (int64, func(), error) {
	comment, err := projects.CommentCreate(t.Context(), engine, projects.CommentCreateRequest{
		Path: projects.CommentCreateRequestPath{
			TaskID: taskID,
		},
		Body:        "<h1>This is a test comment</h1>",
		ContentType: new("HTML"),
	})
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create comment for test: %w", err)
	}
	id := int64(comment.ID)
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.CommentDelete(ctx, engine, projects.NewCommentDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete comment after test: %s", err)
		}
	}, nil
}

func createCommentInMilestone(t testEngine, milestoneID int64) (int64, func(), error) {
	comment, err := projects.CommentCreate(t.Context(), engine, projects.CommentCreateRequest{
		Path: projects.CommentCreateRequestPath{
			MilestoneID: milestoneID,
		},
		Body:        "<h1>This is a test comment</h1>",
		ContentType: new("HTML"),
	})
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create comment for test: %w", err)
	}
	id := int64(comment.ID)
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.CommentDelete(ctx, engine, projects.NewCommentDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete comment after test: %s", err)
		}
	}, nil
}

func createTimelogInTask(t testEngine, taskID int64) (int64, func(), error) {
	timelogResponse, err := projects.TimelogCreate(t.Context(), engine, projects.TimelogCreateRequest{
		Path: projects.TimelogCreateRequestPath{
			TaskID: taskID,
		},
		Date:    twapi.Date(time.Now().UTC()),
		Time:    twapi.Time(time.Now().UTC()),
		IsUTC:   true,
		Minutes: 30,
	})
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create timelog for test: %w", err)
	}
	id := timelogResponse.Timelog.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.TimelogDelete(ctx, engine, projects.NewTimelogDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete timelog after test: %s", err)
		}
	}, nil
}

func createTimelogInProject(t testEngine, projectID int64) (int64, func(), error) {
	timelogResponse, err := projects.TimelogCreate(t.Context(), engine, projects.TimelogCreateRequest{
		Path: projects.TimelogCreateRequestPath{
			ProjectID: projectID,
		},
		Date:    twapi.Date(time.Now().UTC()),
		Time:    twapi.Time(time.Now().UTC()),
		IsUTC:   true,
		Minutes: 30,
	})
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create timelog for test: %w", err)
	}
	id := timelogResponse.Timelog.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.TimelogDelete(ctx, engine, projects.NewTimelogDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete timelog after test: %s", err)
		}
	}, nil
}

func createTimer(t testEngine, projectID int64) (int64, func(), error) {
	timerResponse, err := projects.TimerCreate(t.Context(), engine, projects.NewTimerCreateRequest(projectID))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create timer for test: %w", err)
	}
	id := timerResponse.Timer.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.TimerDelete(ctx, engine, projects.NewTimerDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete timer after test: %s", err)
		}
	}, nil
}

func createNotebook(t testEngine, projectID int64) (int64, func(), error) {
	notebookResponse, err := projects.NotebookCreate(t.Context(), engine, projects.NewNotebookCreateRequest(
		projectID,
		fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
		"An amazing content",
		projects.NotebookTypeMarkdown,
	))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create notebook for test: %w", err)
	}
	id := notebookResponse.Notebook.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.NotebookDelete(ctx, engine, projects.NewNotebookDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete notebook after test: %s", err)
		}
	}, nil
}

func createSkill(t testEngine) (int64, func(), error) {
	skillResponse, err := projects.SkillCreate(t.Context(), engine, projects.NewSkillCreateRequest(
		fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
	))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create skill for test: %w", err)
	}
	id := skillResponse.Skill.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.SkillDelete(ctx, engine, projects.NewSkillDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete skill after test: %s", err)
		}
	}, nil
}

func createJobRole(t testEngine) (int64, func(), error) {
	jobRoleResponse, err := projects.JobRoleCreate(t.Context(), engine, projects.NewJobRoleCreateRequest(
		fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
	))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create job role for test: %w", err)
	}
	id := jobRoleResponse.JobRole.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.JobRoleDelete(ctx, engine, projects.NewJobRoleDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete job role after test: %s", err)
		}
	}, nil
}

func createCalendar(t testEngine) (int64, func(), error) {
	calendarResponse, err := projects.CalendarCreate(t.Context(), engine, projects.NewCalendarCreateRequest(
		fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
	))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create calendar for test: %w", err)
	}
	id := calendarResponse.Calendar.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.CalendarDelete(ctx, engine, projects.NewCalendarDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete calendar after test: %s", err)
		}
	}, nil
}

func createMessage(t testEngine, projectID int64) (int64, func(), error) {
	message, err := projects.MessageCreate(t.Context(), engine, projects.NewMessageCreateRequest(
		projectID,
		fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
		"This is a test message",
	))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create message for test: %w", err)
	}
	id := int64(message.ID)
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.MessageDelete(ctx, engine, projects.NewMessageDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete message after test: %s", err)
		}
	}, nil
}

func createMessageReply(t testEngine, messageID int64) (int64, func(), error) {
	messageReply, err := projects.MessageReplyCreate(t.Context(), engine, projects.NewMessageReplyCreateRequest(
		messageID,
		"This is a test reply",
	))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create message reply for test: %w", err)
	}
	id := int64(messageReply.ID)
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.MessageReplyDelete(ctx, engine, projects.NewMessageReplyDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete message reply after test: %s", err)
		}
	}, nil
}

func createWorkflow(t testEngine) (int64, func(), error) {
	workflow, err := projects.WorkflowCreate(t.Context(), engine, projects.NewWorkflowCreateRequest(
		fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
	))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create workflow for test: %w", err)
	}
	id := workflow.Workflow.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.WorkflowDelete(ctx, engine, projects.NewWorkflowDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete workflow after test: %s", err)
		}
	}, nil
}

func createWorkflowStage(t testEngine, workflowID int64) (int64, func(), error) {
	stage, err := projects.WorkflowStageCreate(t.Context(), engine, projects.NewWorkflowStageCreateRequest(
		workflowID,
		fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
	))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create workflow stage for test: %w", err)
	}
	id := stage.Stage.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.WorkflowStageDelete(ctx, engine, projects.NewWorkflowStageDeleteRequest(workflowID, id))
		if err != nil {
			t.Logf("failed to delete workflow stage after test: %s", err)
		}
	}, nil
}

func createCustomField(t testEngine) (int64, func(), error) {
	customFieldResponse, err := projects.CustomFieldCreate(t.Context(), engine, projects.NewCustomFieldCreateRequest(
		fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
		projects.CustomFieldTypeTextShort,
		projects.CustomFieldEntityTask,
	))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create custom field for test: %w", err)
	}
	id := customFieldResponse.CustomField.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.CustomFieldDelete(ctx, engine, projects.NewCustomFieldDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete custom field after test: %s", err)
		}
	}, nil
}

func createTaskCustomFieldValue(t testEngine, taskID, customFieldID int64) (int64, func(), error) {
	valueResponse, err := projects.CustomFieldValueCreate(t.Context(), engine,
		projects.NewTaskCustomFieldValueCreateRequest(taskID, customFieldID, "test value"))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create custom field value for test: %w", err)
	}
	id := valueResponse.CustomFieldValue.ID
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.CustomFieldValueDelete(ctx, engine, projects.NewTaskCustomFieldValueDeleteRequest(taskID, id))
		if err != nil {
			t.Logf("failed to delete custom field value after test: %s", err)
		}
	}, nil
}

func createLink(t testEngine, projectID int64) (int64, func(), error) {
	linkResponse, err := projects.LinkCreate(t.Context(), engine, projects.NewLinkCreateRequest(
		projectID,
		"https://teamwork.com",
	))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create link for test: %w", err)
	}
	id := int64(linkResponse.ID)
	return id, func() {
		ctx := context.Background() // t.Context is always canceled in cleanup
		_, err := projects.LinkDelete(ctx, engine, projects.NewLinkDeleteRequest(id))
		if err != nil {
			t.Logf("failed to delete link after test: %s", err)
		}
	}, nil
}

type testEngine interface {
	Context() context.Context
	Errorf(string, ...any)
	Logf(string, ...any)
}

type mainTestEngine struct {
	ctx    context.Context
	logger *slog.Logger
}

func newMainTestEngine(ctx context.Context, logger *slog.Logger) *mainTestEngine {
	return &mainTestEngine{
		ctx:    ctx,
		logger: logger,
	}
}

func (m *mainTestEngine) Context() context.Context {
	return m.ctx
}

func (m *mainTestEngine) Errorf(format string, args ...any) {
	m.logger.Error(fmt.Sprintf(format, args...))
}

func (m *mainTestEngine) Logf(format string, args ...any) {
	m.logger.Warn(fmt.Sprintf(format, args...))
}
