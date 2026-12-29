package projects_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"testing"
	"time"

	twapi "github.com/teamwork/twapi-go-sdk"
	"github.com/teamwork/twapi-go-sdk/projects"
)

func TestProjectCreate(t *testing.T) {
	if engine == nil {
		t.Skip("Skipping test because the engine is not initialized")
	}

	tests := []struct {
		name  string
		input projects.ProjectCreateRequest
	}{{
		name:  "only required fields",
		input: projects.NewProjectCreateRequest(fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100))),
	}, {
		name: "all fields",
		input: projects.ProjectCreateRequest{
			Name:                fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100)),
			Description:         new("This is a test project"),
			StartAt:             new(projects.NewLegacyDate(time.Now().Add(24 * time.Hour))),
			EndAt:               new(projects.NewLegacyDate(time.Now().Add(48 * time.Hour))),
			CategoryID:          &testResources.ProjectCategoryID,
			CompanyID:           testResources.CompanyID,
			OwnerID:             &testResources.UserID,
			TagIDs:              []int64{testResources.TagID},
			TimelogRequiresTask: true,
		},
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			t.Cleanup(cancel)

			project, err := projects.ProjectCreate(ctx, engine, tt.input)
			t.Cleanup(func() {
				if err != nil {
					return
				}
				ctx = context.Background() // t.Context is always canceled in cleanup
				_, err := projects.ProjectDelete(ctx, engine, projects.NewProjectDeleteRequest(int64(project.ID)))
				if err != nil {
					t.Logf("failed to delete project after test: %s", err)
				}
			})
			if err != nil {
				t.Errorf("unexpected error: %s", err)
			} else if project.ID == 0 {
				t.Error("expected a valid project ID but got 0")
			}
		})
	}
}

func TestProjectCreateTentativeRequestGeneration(t *testing.T) {
	tests := []struct {
		name      string
		tentative bool
		wantPath  string
	}{{
		name:     "normal",
		wantPath: "/projects.json",
	}, {
		name:      "tentative",
		tentative: true,
		wantPath:  "/projects/tentative.json",
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := projects.NewProjectCreateRequest("test")
			req.Tentative = tt.tentative

			httpReq, err := req.HTTPRequest(context.Background(), "https://test.teamwork.com")
			if err != nil {
				t.Fatalf("unexpected error creating HTTP request: %s", err)
			}
			if httpReq.URL.Path != tt.wantPath {
				t.Errorf("got path %q, want %q", httpReq.URL.Path, tt.wantPath)
			}
		})
	}
}

func TestProjectUpdate(t *testing.T) {
	if engine == nil {
		t.Skip("Skipping test because the engine is not initialized")
	}

	projectID, projectCleanup, err := createProject(t)
	if err != nil {
		t.Fatal(err)
	}
	defer projectCleanup()

	tests := []struct {
		name  string
		input projects.ProjectUpdateRequest
	}{{
		name: "all fields",
		input: projects.ProjectUpdateRequest{
			Path: projects.ProjectUpdateRequestPath{
				ID: projectID,
			},
			Name:                new(fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100))),
			Description:         new("This is a test project"),
			StartAt:             new(projects.NewLegacyDate(time.Now().Add(24 * time.Hour))),
			EndAt:               new(projects.NewLegacyDate(time.Now().Add(48 * time.Hour))),
			CategoryID:          &testResources.ProjectCategoryID,
			CompanyID:           &testResources.CompanyID,
			OwnerID:             &testResources.UserID,
			TagIDs:              []int64{testResources.TagID},
			Status:              new(projects.ProjectStatusArchived),
			TimelogRequiresTask: new(true),
		},
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			t.Cleanup(cancel)

			if _, err := projects.ProjectUpdate(ctx, engine, tt.input); err != nil {
				t.Errorf("unexpected error: %s", err)
			}
		})
	}
}

func TestProjectDelete(t *testing.T) {
	if engine == nil {
		t.Skip("Skipping test because the engine is not initialized")
	}

	projectID, _, err := createProject(t)
	if err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	t.Cleanup(cancel)

	if _, err = projects.ProjectDelete(ctx, engine, projects.NewProjectDeleteRequest(projectID)); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
}

func TestProjectClone(t *testing.T) {
	if engine == nil {
		t.Skip("Skipping test because the engine is not initialized")
	}

	projectID, projectCleanup, err := createProject(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(projectCleanup)

	projectTemplateID, projectTemplateCleanup, err := createProjectTemplate(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(projectTemplateCleanup)

	movedProjectID, _, err := createProject(t)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		input projects.ProjectCloneRequest
	}{{
		name: "clone regular project",
		input: projects.ProjectCloneRequest{
			Path: projects.ProjectCloneRequestPath{
				ID: projectID,
			},
			Name:                   new(fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100))),
			Description:            new("This is a cloned test project"),
			CompanyID:              &testResources.CompanyID,
			CopyFiles:              new(true),
			CopyMessages:           new(true),
			CopyMilestones:         new(true),
			CopyTasks:              new(true),
			CopyTasklists:          new(true),
			CopyNotebooks:          new(true),
			CopyLinks:              new(true),
			CopyComments:           new(true),
			CopyFollowers:          new(true),
			CopyInvoices:           new(true),
			CopyTimelogs:           new(true),
			CopyExpenses:           new(true),
			CopyWebhooks:           new(true),
			CopyProjectRoles:       new(true),
			CopyCustomFields:       new(true),
			CopyCustomItems:        new(true),
			CopyProjectUpdates:     new(true),
			CopyRisks:              new(true),
			CopyForms:              new(true),
			CopyAutomations:        new(true),
			CopyPeople:             new(true),
			CopyProjectPrivacy:     new(true),
			CopyBudgets:            new(true),
			CopyAllocations:        new(true),
			CopyLogo:               new(true),
			CopyProjectPreferences: new(true),
		},
	}, {
		name: "clone template project",
		input: projects.ProjectCloneRequest{
			Path: projects.ProjectCloneRequestPath{
				ID: projectTemplateID,
			},
			Name: new(fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100))),
		},
	}, {
		name: "clone regular project to template",
		input: projects.ProjectCloneRequest{
			Path: projects.ProjectCloneRequestPath{
				ID: projectID,
			},
			Name:            new(fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100))),
			NewFromTemplate: new(false),
			ToTemplate:      new(true),
		},
	}, {
		name: "clone template project to regular",
		input: projects.ProjectCloneRequest{
			Path: projects.ProjectCloneRequestPath{
				ID: projectTemplateID,
			},
			Name:               new(fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100))),
			NewFromTemplate:    new(true),
			ToTemplate:         new(false),
			TemplateDateTarget: new(projects.ProjectCloneTemplateDateTargetEnd),
			TargetDate:         new(projects.NewLegacyDate(time.Now().Add(7 * 24 * time.Hour))),
			DaysOffset:         new(int64(10)),
		},
	}, {
		name: "move regular project",
		input: projects.ProjectCloneRequest{
			Path: projects.ProjectCloneRequestPath{
				ID: movedProjectID,
			},
			Name:   new(fmt.Sprintf("test%d%d", time.Now().UnixNano(), rand.Intn(100))),
			Action: new(projects.ProjectCloneActionMove),
		},
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			t.Cleanup(cancel)

			project, err := projects.ProjectClone(ctx, engine, tt.input)
			t.Cleanup(func() {
				if err != nil {
					return
				}
				ctx = context.Background() // t.Context is always canceled in cleanup
				_, err := projects.ProjectDelete(ctx, engine, projects.NewProjectDeleteRequest(int64(project.ID)))
				if err != nil {
					t.Logf("failed to delete cloned project after test: %s", err)
				}
			})
			if err != nil {
				t.Errorf("unexpected error: %s", err)
			}
		})
	}
}

func TestProjectGet(t *testing.T) {
	if engine == nil {
		t.Skip("Skipping test because the engine is not initialized")
	}

	projectID, projectCleanup, err := createProject(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(projectCleanup)

	ctx := t.Context()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	t.Cleanup(cancel)

	if _, err = projects.ProjectGet(ctx, engine, projects.NewProjectGetRequest(projectID)); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
}

func TestProjectList(t *testing.T) {
	if engine == nil {
		t.Skip("Skipping test because the engine is not initialized")
	}

	_, projectCleanup, err := createProject(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(projectCleanup)

	tests := []struct {
		name  string
		input projects.ProjectListRequest
	}{{
		name: "all projects",
		input: projects.ProjectListRequest{
			Filters: projects.ProjectListRequestFilters{
				ProjectRequestFilters: projects.ProjectRequestFilters{
					Include: []projects.ProjectRequestSideload{
						projects.ProjectRequestSideloadProjectCategories,
					},
				},
			},
		},
	}, {
		// Every filter reaching the wire is pinned by
		// TestProjectListFiltersApplied, which cannot tell a parameter the
		// endpoint accepts from one it rejects. This case sends the selective
		// filters together so the API gets to answer.
		name: "selective filters",
		input: projects.ProjectListRequest{
			Filters: projects.ProjectListRequestFilters{
				SearchTerm:      "a",
				SearchCompanies: new(true),

				ProjectType: projects.ProjectTypeNormal,
				ProjectStatuses: []projects.ProjectListStatus{
					projects.ProjectListStatusActive,
					projects.ProjectListStatusCurrent,
					projects.ProjectListStatusLate,
				},
				ProjectHealths: []projects.ProjectHealth{
					projects.ProjectHealthNotSet,
					projects.ProjectHealthBad,
					projects.ProjectHealthOK,
					projects.ProjectHealthGood,
				},

				ProjectCompanyIDs:    []int64{testResources.CompanyID},
				IncludeSubCategories: new(true),

				MatchAllTags:         new(false),
				MatchAllExcludedTags: new(false),

				OnlyStarredProjects:         new(false),
				OnlyProjectsWithAdminAccess: new(false),
				HideObservedProjects:        new(false),

				IncludeArchivedProjects:  new(true),
				OnlyArchivedProjects:     new(false),
				IncludeTentativeProjects: new(true),

				UseFormulaFields: new(true),

				CountMode: twapi.ListCountModeExact,
			},
		},
	}, {
		// The response-shaping flags are sent on their own: several of them add
		// blocks the entity struct does not model, and a 200 here is what says
		// the endpoint tolerates being asked for them.
		name: "response shaping",
		input: projects.ProjectListRequest{
			Filters: projects.ProjectListRequestFilters{
				ProjectRequestFilters: projects.ProjectRequestFilters{
					Include: []projects.ProjectRequestSideload{
						projects.ProjectRequestSideloadCustomFields,
						projects.ProjectRequestSideloadCustomFieldValues,
					},
				},

				ProjectIDs: []int64{testResources.ProjectID},

				IncludeCustomFields:         new(true),
				IncludeProjectStats:         new(true),
				IncludeOverallStats:         new(true),
				IncludeProjectDates:         new(true),
				IncludeProjectUserInfo:      new(true),
				IncludeProjectProfitability: new(true),
				TimeMode:                    projects.ProjectTimeModeTimelogs,

				OrderBy:   projects.ProjectOrderByLastActivity,
				OrderMode: twapi.OrderModeDescending,

				Page:     1,
				PageSize: 10,
			},
		},
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			t.Cleanup(cancel)

			if _, err := projects.ProjectList(ctx, engine, tt.input); err != nil {
				t.Errorf("unexpected error: %s", err)
			}
		})
	}
}

// TestProjectUpdateClearDatesRequestGeneration pins that ClearDates sends both
// dates blank: the endpoint keeps a date whose key is missing and refuses to
// clear one date alone.
func TestProjectUpdateClearDatesRequestGeneration(t *testing.T) {
	date := projects.NewLegacyDate(time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC))

	tests := []struct {
		name    string
		modify  func(*projects.ProjectUpdateRequest)
		want    map[string]any
		wantErr bool
	}{{
		name:   "unset",
		modify: func(*projects.ProjectUpdateRequest) {},
		want:   map[string]any{},
	}, {
		name: "set",
		modify: func(req *projects.ProjectUpdateRequest) {
			req.StartAt, req.EndAt = &date, &date
		},
		want: map[string]any{"start-date": "20261112", "end-date": "20261112"},
	}, {
		name: "cleared",
		modify: func(req *projects.ProjectUpdateRequest) {
			req.ClearDates = true
		},
		want: map[string]any{"start-date": "", "end-date": ""},
	}, {
		name: "clear and set",
		modify: func(req *projects.ProjectUpdateRequest) {
			req.EndAt, req.ClearDates = &date, true
		},
		wantErr: true,
	}, {
		name: "clear and zero dates",
		modify: func(req *projects.ProjectUpdateRequest) {
			var zero projects.LegacyDate
			req.StartAt, req.EndAt, req.ClearDates = &zero, &zero, true
		},
		want: map[string]any{"start-date": "", "end-date": ""},
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := projects.NewProjectUpdateRequest(12345)
			req.Name = new("test")
			tt.modify(&req)

			httpReq, err := req.HTTPRequest(context.Background(), "https://test.teamwork.com")
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error creating HTTP request: %s", err)
			}
			body, err := io.ReadAll(httpReq.Body)
			if err != nil {
				t.Fatalf("failed to read request body: %s", err)
			}
			var payload struct {
				Project map[string]any `json:"project"`
			}
			if err := json.Unmarshal(body, &payload); err != nil {
				t.Fatalf("failed to decode request body %q: %s", body, err)
			}
			if payload.Project["name"] != "test" {
				t.Errorf("other fields must still reach the wire (body %q)", body)
			}
			for _, key := range []string{"start-date", "end-date"} {
				want, wantOK := tt.want[key]
				got, gotOK := payload.Project[key]
				if gotOK != wantOK || got != want {
					t.Errorf("%s: got %v (present %t), want %v (present %t); body %q",
						key, got, gotOK, want, wantOK, body)
				}
			}
		})
	}
}

func TestProjectUpdateClearDates(t *testing.T) {
	if engine == nil {
		t.Skip("Skipping test because the engine is not initialized")
	}

	projectID, projectCleanup, err := createProject(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(projectCleanup)

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)

	set := projects.NewProjectUpdateRequest(projectID)
	set.StartAt = new(projects.NewLegacyDate(time.Now().Add(24 * time.Hour)))
	set.EndAt = new(projects.NewLegacyDate(time.Now().Add(48 * time.Hour)))
	if _, err := projects.ProjectUpdate(ctx, engine, set); err != nil {
		t.Fatalf("failed to set the dates: %s", err)
	}

	unset := projects.NewProjectUpdateRequest(projectID)
	unset.ClearDates = true
	if _, err := projects.ProjectUpdate(ctx, engine, unset); err != nil {
		t.Fatalf("failed to clear the dates: %s", err)
	}

	project, err := projects.ProjectGet(ctx, engine, projects.NewProjectGetRequest(projectID))
	if err != nil {
		t.Fatalf("failed to read the project: %s", err)
	}
	if project.Project.StartAt != nil || project.Project.EndAt != nil {
		t.Errorf("expected no dates, got start %v and end %v", project.Project.StartAt, project.Project.EndAt)
	}
}
