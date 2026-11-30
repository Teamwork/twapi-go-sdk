package projects_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	twapi "github.com/teamwork/twapi-go-sdk"
	"github.com/teamwork/twapi-go-sdk/projects"
)

// TestPrivacyEncoding pins the privacy keys of every write route. Each route
// names them differently, and the API ignores a key it does not read, so a wrong
// tag would leave the item public without an error.
func TestPrivacyEncoding(t *testing.T) {
	v3Groups := &projects.UserGroups{UserIDs: []int64{777}, CompanyIDs: []int64{12}, TeamIDs: []int64{3}}
	v3Want := map[string]any{
		"userIds":    []any{float64(777)},
		"companyIds": []any{float64(12)},
		"teamIds":    []any{float64(3)},
	}
	v1Groups := &projects.LegacyUserGroups{UserIDs: []int64{777}, CompanyIDs: []int64{12}, TeamIDs: []int64{3}}
	v1Want := "777,t3,c12"

	tests := []struct {
		name      string
		requester twapi.HTTPRequester
		wrapper   string
		want      map[string]any
	}{{
		name: "task create",
		requester: func() projects.TaskCreateRequest {
			req := projects.NewTaskCreateRequest(777, "example")
			req.Private, req.GrantAccessTo = new(true), v3Groups
			return req
		}(),
		wrapper: "task",
		want:    map[string]any{"private": true, "grantAccessTo": v3Want},
	}, {
		name: "task update",
		requester: func() projects.TaskUpdateRequest {
			req := projects.NewTaskUpdateRequest(777)
			req.Private, req.GrantAccessTo = new(true), v3Groups
			return req
		}(),
		wrapper: "task",
		want:    map[string]any{"private": true, "grantAccessTo": v3Want},
	}, {
		name: "notebook create",
		requester: func() projects.NotebookCreateRequest {
			req := projects.NewNotebookCreateRequest(777, "example", "body", projects.NotebookTypeMarkdown)
			req.Private, req.GrantAccessTo = new(true), v3Groups
			return req
		}(),
		wrapper: "notebook",
		want:    map[string]any{"isPrivate": true, "privacy": v3Want},
	}, {
		name: "notebook update",
		requester: func() projects.NotebookUpdateRequest {
			req := projects.NewNotebookUpdateRequest(777)
			req.Private, req.GrantAccessTo = new(true), v3Groups
			return req
		}(),
		wrapper: "notebook",
		want:    map[string]any{"isPrivate": true, "privacy": v3Want},
	}, {
		name: "tasklist create",
		requester: func() projects.TasklistCreateRequest {
			req := projects.NewTasklistCreateRequest(777, "example")
			req.Private, req.GrantAccessTo = new(true), v1Groups
			return req
		}(),
		wrapper: "todo-list",
		want:    map[string]any{"private": true, "grant-access-to": v1Want},
	}, {
		name: "tasklist update",
		requester: func() projects.TasklistUpdateRequest {
			req := projects.NewTasklistUpdateRequest(777)
			req.Private, req.GrantAccessTo = new(true), v1Groups
			return req
		}(),
		wrapper: "todo-list",
		want:    map[string]any{"private": true, "grant-access-to": v1Want},
	}, {
		name: "milestone create",
		requester: func() projects.MilestoneCreateRequest {
			req := projects.NewMilestoneCreateRequest(777, "example",
				projects.LegacyDate(time.Now()), projects.LegacyUserGroups{UserIDs: []int64{777}})
			req.Private, req.GrantAccessTo = new(true), v1Groups
			return req
		}(),
		wrapper: "milestone",
		want:    map[string]any{"private": true, "grant-access-to": v1Want},
	}, {
		name: "milestone update",
		requester: func() projects.MilestoneUpdateRequest {
			req := projects.NewMilestoneUpdateRequest(777)
			req.Private, req.GrantAccessTo = new(true), v1Groups
			return req
		}(),
		wrapper: "milestone",
		want:    map[string]any{"private": true, "grant-access-to": v1Want},
	}, {
		name: "message create",
		requester: func() projects.MessageCreateRequest {
			req := projects.NewMessageCreateRequest(777, "example", "body")
			req.Private, req.GrantAccessTo = new(true), v1Groups
			return req
		}(),
		wrapper: "post",
		want:    map[string]any{"private": true, "grant-access-to": v1Want},
	}, {
		name: "message update",
		requester: func() projects.MessageUpdateRequest {
			req := projects.NewMessageUpdateRequest(777)
			req.Private, req.GrantAccessTo = new(true), v1Groups
			return req
		}(),
		wrapper: "post",
		want:    map[string]any{"private": true, "grant-access-to": v1Want},
	}, {
		name: "link create",
		requester: func() projects.LinkCreateRequest {
			req := projects.NewLinkCreateRequest(777, "https://example.com")
			req.Private, req.GrantAccessTo = new(true), v1Groups
			return req
		}(),
		wrapper: "link",
		want:    map[string]any{"private": true, "grant-access-to": v1Want},
	}, {
		name: "link update",
		requester: func() projects.LinkUpdateRequest {
			req := projects.NewLinkUpdateRequest(777)
			req.Private, req.GrantAccessTo = new(true), v1Groups
			return req
		}(),
		wrapper: "link",
		want:    map[string]any{"private": true, "grant-access-to": v1Want},
	}, {
		// The comment create route reads the list in camelCase.
		name: "comment create",
		requester: func() projects.CommentCreateRequest {
			req := projects.NewCommentCreateRequestInTask(777, "body")
			req.Private, req.GrantAccessTo = new(true), v1Groups
			return req
		}(),
		wrapper: "comment",
		want:    map[string]any{"private": true, "grantAccessTo": v1Want},
	}, {
		name: "comment update",
		requester: func() projects.CommentUpdateRequest {
			req := projects.NewCommentUpdateRequest(777)
			req.Private, req.GrantAccessTo = new(true), v1Groups
			return req
		}(),
		wrapper: "comment",
		want:    map[string]any{"private": true, "grant-access-to": v1Want},
	}, {
		name: "file create",
		requester: func() projects.FileCreateRequest {
			req := projects.NewFileCreateRequest(777, "tf_A")
			req.Private, req.GrantAccessTo = new(true), v1Groups
			return req
		}(),
		wrapper: "file",
		want:    map[string]any{"private": true, "grant-access-to": v1Want},
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := encodeRequestBody(t, tt.requester)
			got, ok := body[tt.wrapper]
			if !ok {
				t.Fatalf("expected key %q in the request body, got %v", tt.wrapper, body)
			}
			assertSubset(t, tt.wrapper, tt.want, got)
		})
	}
}

// TestPrivacyOmittedWhenNotRequested guards every existing caller: a privacy
// key sent by an unrelated update could change who sees the item.
func TestPrivacyOmittedWhenNotRequested(t *testing.T) {
	tests := []struct {
		name      string
		requester twapi.HTTPRequester
		wrapper   string
	}{
		{"task create", projects.NewTaskCreateRequest(777, "example"), "task"},
		{"task update", projects.NewTaskUpdateRequest(777), "task"},
		{"notebook create",
			projects.NewNotebookCreateRequest(777, "example", "body", projects.NotebookTypeMarkdown), "notebook"},
		{"notebook update", projects.NewNotebookUpdateRequest(777), "notebook"},
		{"tasklist create", projects.NewTasklistCreateRequest(777, "example"), "todo-list"},
		{"tasklist update", projects.NewTasklistUpdateRequest(777), "todo-list"},
		{"milestone update", projects.NewMilestoneUpdateRequest(777), "milestone"},
		{"message create", projects.NewMessageCreateRequest(777, "example", "body"), "post"},
		{"message update", projects.NewMessageUpdateRequest(777), "post"},
		{"link create", projects.NewLinkCreateRequest(777, "https://example.com"), "link"},
		{"link update", projects.NewLinkUpdateRequest(777), "link"},
		{"comment create", projects.NewCommentCreateRequestInTask(777, "body"), "comment"},
		{"comment update", projects.NewCommentUpdateRequest(777), "comment"},
		{"file create", projects.NewFileCreateRequest(777, "tf_A"), "file"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := encodeRequestBody(t, tt.requester)
			entity, _ := body[tt.wrapper].(map[string]any)
			for _, key := range []string{"private", "isPrivate", "grantAccessTo", "grant-access-to", "privacy"} {
				if _, ok := entity[key]; ok {
					t.Errorf("expected no %q key, got %v", key, entity[key])
				}
			}
		})
	}
}

func TestLegacyOptionalNumber(t *testing.T) {
	tests := []struct {
		input string
		want  projects.LegacyOptionalNumber
	}{
		{`""`, 0},
		{`null`, 0},
		{`"33"`, 33},
		{`33`, 33},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			var got projects.LegacyOptionalNumber
			if err := json.Unmarshal([]byte(tt.input), &got); err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if got != tt.want {
				t.Errorf("expected %d, got %d", tt.want, got)
			}
		})
	}

	for value, want := range map[projects.LegacyOptionalNumber]string{0: `""`, 33: `"33"`} {
		got, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
		if string(got) != want {
			t.Errorf("expected %s, got %s", want, got)
		}
	}
}

// privacyItem drives one entity through the privacy round trip.
type privacyItem struct {
	name string
	// create makes a private item visible to the user, and returns its ID.
	create func(ctx context.Context, userID int64) (int64, error)
	// update sets the privacy of the item.
	update func(ctx context.Context, id int64, private bool, companyID int64) error
	// lockdown reads the item's lockdown ID, 0 when it is public.
	lockdown func(ctx context.Context, id int64) (int64, error)
	// remove deletes the item.
	remove func(ctx context.Context, id int64) error
	// keepsAssignees is set when the route adds the item's assignees to every
	// access list it stores.
	keepsAssignees bool
}

// TestPrivacyRoundTrip makes an item private to a user, changes the list to a
// company, and makes it public again, reading the lockdown after each step.
func TestPrivacyRoundTrip(t *testing.T) {
	if engine == nil {
		t.Skip("Skipping test because the engine is not initialized")
	}

	tasklistID, tasklistCleanup, err := createTasklist(t, testResources.ProjectID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tasklistCleanup)

	taskID, taskCleanup, err := createTask(t, tasklistID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(taskCleanup)

	items := []privacyItem{
		taskPrivacyItem(tasklistID),
		notebookPrivacyItem(),
		tasklistPrivacyItem(),
		milestonePrivacyItem(),
		messagePrivacyItem(),
		linkPrivacyItem(),
		commentPrivacyItem(taskID),
	}

	for _, item := range items {
		t.Run(item.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			t.Cleanup(cancel)

			id, err := item.create(ctx, testResources.UserID)
			if err != nil {
				t.Fatalf("failed to create a private %s: %s", item.name, err)
			}
			t.Cleanup(func() {
				if err := item.remove(context.Background(), id); err != nil {
					t.Errorf("failed to delete %s after test: %s", item.name, err)
				}
			})
			assertAccessList(ctx, t, item, id, func(l projects.LockdownAccessList) bool {
				return slices.Contains(l.UserIDs, testResources.UserID)
			})

			if err := item.update(ctx, id, true, testResources.CompanyID); err != nil {
				t.Fatalf("failed to replace the access list: %s", err)
			}
			assertAccessList(ctx, t, item, id, func(l projects.LockdownAccessList) bool {
				replaced := item.keepsAssignees || !slices.Contains(l.UserIDs, testResources.UserID)
				return slices.Contains(l.CompanyIDs, testResources.CompanyID) && replaced
			})

			if err := item.update(ctx, id, false, 0); err != nil {
				t.Fatalf("failed to make the %s public: %s", item.name, err)
			}
			if lockdownID, err := item.lockdown(ctx, id); err != nil {
				t.Fatalf("failed to read the %s: %s", item.name, err)
			} else if lockdownID != 0 {
				t.Errorf("expected a public %s, got lockdown %d", item.name, lockdownID)
			}
		})
	}
}

func assertAccessList(
	ctx context.Context,
	t *testing.T,
	item privacyItem,
	id int64,
	ok func(projects.LockdownAccessList) bool,
) {
	t.Helper()

	lockdownID, err := item.lockdown(ctx, id)
	if err != nil {
		t.Fatalf("failed to read the %s: %s", item.name, err)
	}
	if lockdownID == 0 {
		t.Fatalf("expected a private %s, got a public one", item.name)
	}

	req := projects.NewLockdownGetRequest(lockdownID)
	req.Include = []projects.LockdownRequestSideload{projects.LockdownRequestSideloadUsers}
	resp, err := projects.LockdownGet(ctx, engine, req)
	if err != nil {
		t.Fatalf("failed to read lockdown %d: %s", lockdownID, err)
	}
	if !ok(resp.Lockdown.GrantAccessTo) {
		t.Errorf("unexpected access list %+v", resp.Lockdown.GrantAccessTo)
	}
}

func privacyV1(userID, companyID int64) *projects.LegacyUserGroups {
	if companyID > 0 {
		return &projects.LegacyUserGroups{CompanyIDs: []int64{companyID}}
	}
	return &projects.LegacyUserGroups{UserIDs: []int64{userID}}
}

func privacyV3(userID, companyID int64) *projects.UserGroups {
	if companyID > 0 {
		return &projects.UserGroups{CompanyIDs: []int64{companyID}}
	}
	return &projects.UserGroups{UserIDs: []int64{userID}}
}

func privacyName() string { return fmt.Sprintf("privacy%d", time.Now().UnixNano()) }

func taskPrivacyItem(tasklistID int64) privacyItem {
	return privacyItem{
		name: "task",
		create: func(ctx context.Context, userID int64) (int64, error) {
			req := projects.NewTaskCreateRequest(tasklistID, privacyName())
			req.Private, req.GrantAccessTo = new(true), privacyV3(userID, 0)
			resp, err := projects.TaskCreate(ctx, engine, req)
			if err != nil {
				return 0, err
			}
			return resp.Task.ID, nil
		},
		update: func(ctx context.Context, id int64, private bool, companyID int64) error {
			req := projects.NewTaskUpdateRequest(id)
			req.Private = new(private)
			if private {
				req.GrantAccessTo = privacyV3(0, companyID)
			}
			_, err := projects.TaskUpdate(ctx, engine, req)
			return err
		},
		lockdown: func(ctx context.Context, id int64) (int64, error) {
			resp, err := projects.TaskGet(ctx, engine, projects.NewTaskGetRequest(id))
			if err != nil || resp.Task.IsPrivate == 0 || resp.Task.Lockdown == nil {
				return 0, err
			}
			return resp.Task.Lockdown.ID, nil
		},
		remove: func(ctx context.Context, id int64) error {
			_, err := projects.TaskDelete(ctx, engine, projects.NewTaskDeleteRequest(id))
			return err
		},
	}
}

func notebookPrivacyItem() privacyItem {
	return privacyItem{
		name: "notebook",
		create: func(ctx context.Context, userID int64) (int64, error) {
			req := projects.NewNotebookCreateRequest(
				testResources.ProjectID, privacyName(), "body", projects.NotebookTypeMarkdown)
			req.Private, req.GrantAccessTo = new(true), privacyV3(userID, 0)
			resp, err := projects.NotebookCreate(ctx, engine, req)
			if err != nil {
				return 0, err
			}
			return resp.Notebook.ID, nil
		},
		update: func(ctx context.Context, id int64, private bool, companyID int64) error {
			req := projects.NewNotebookUpdateRequest(id)
			req.Private = new(private)
			if private {
				req.GrantAccessTo = privacyV3(0, companyID)
			}
			_, err := projects.NotebookUpdate(ctx, engine, req)
			return err
		},
		lockdown: func(ctx context.Context, id int64) (int64, error) {
			resp, err := projects.NotebookGet(ctx, engine, projects.NewNotebookGetRequest(id))
			if err != nil || !resp.Notebook.IsPrivate {
				return 0, err
			}
			return resp.Notebook.LockdownID, nil
		},
		remove: func(ctx context.Context, id int64) error {
			_, err := projects.NotebookDelete(ctx, engine, projects.NewNotebookDeleteRequest(id))
			return err
		},
	}
}

func tasklistPrivacyItem() privacyItem {
	return privacyItem{
		name: "tasklist",
		create: func(ctx context.Context, userID int64) (int64, error) {
			req := projects.NewTasklistCreateRequest(testResources.ProjectID, privacyName())
			req.Private, req.GrantAccessTo = new(true), privacyV1(userID, 0)
			resp, err := projects.TasklistCreate(ctx, engine, req)
			if err != nil {
				return 0, err
			}
			return int64(resp.ID), nil
		},
		update: func(ctx context.Context, id int64, private bool, companyID int64) error {
			req := projects.NewTasklistUpdateRequest(id)
			req.Private = new(private)
			if private {
				req.GrantAccessTo = privacyV1(0, companyID)
			}
			_, err := projects.TasklistUpdate(ctx, engine, req)
			return err
		},
		lockdown: func(ctx context.Context, id int64) (int64, error) {
			resp, err := projects.TasklistGet(ctx, engine, projects.NewTasklistGetRequest(id))
			if err != nil || !resp.Tasklist.IsPrivate || resp.Tasklist.LockdownID == nil {
				return 0, err
			}
			return *resp.Tasklist.LockdownID, nil
		},
		remove: func(ctx context.Context, id int64) error {
			_, err := projects.TasklistDelete(ctx, engine, projects.NewTasklistDeleteRequest(id))
			return err
		},
	}
}

func milestonePrivacyItem() privacyItem {
	return privacyItem{
		name: "milestone",
		create: func(ctx context.Context, userID int64) (int64, error) {
			req := projects.NewMilestoneCreateRequest(testResources.ProjectID, privacyName(),
				projects.LegacyDate(time.Now().AddDate(0, 0, 7)), projects.LegacyUserGroups{UserIDs: []int64{userID}})
			req.Private, req.GrantAccessTo = new(true), privacyV1(userID, 0)
			resp, err := projects.MilestoneCreate(ctx, engine, req)
			if err != nil {
				return 0, err
			}
			return int64(resp.ID), nil
		},
		update: func(ctx context.Context, id int64, private bool, companyID int64) error {
			req := projects.NewMilestoneUpdateRequest(id)
			req.Private = new(private)
			if private {
				req.GrantAccessTo = privacyV1(0, companyID)
			}
			_, err := projects.MilestoneUpdate(ctx, engine, req)
			return err
		},
		lockdown: func(ctx context.Context, id int64) (int64, error) {
			resp, err := projects.MilestoneGet(ctx, engine, projects.NewMilestoneGetRequest(id))
			if err != nil || !resp.Milestone.Private || resp.Milestone.LockdownID == nil {
				return 0, err
			}
			return *resp.Milestone.LockdownID, nil
		},
		remove: func(ctx context.Context, id int64) error {
			_, err := projects.MilestoneDelete(ctx, engine, projects.NewMilestoneDeleteRequest(id))
			return err
		},
		keepsAssignees: true,
	}
}

func messagePrivacyItem() privacyItem {
	return privacyItem{
		name: "message",
		create: func(ctx context.Context, userID int64) (int64, error) {
			req := projects.NewMessageCreateRequest(testResources.ProjectID, privacyName(), "body")
			req.Private, req.GrantAccessTo = new(true), privacyV1(userID, 0)
			resp, err := projects.MessageCreate(ctx, engine, req)
			if err != nil {
				return 0, err
			}
			return int64(resp.ID), nil
		},
		update: func(ctx context.Context, id int64, private bool, companyID int64) error {
			req := projects.NewMessageUpdateRequest(id)
			req.Private = new(private)
			if private {
				req.GrantAccessTo = privacyV1(0, companyID)
			}
			_, err := projects.MessageUpdate(ctx, engine, req)
			return err
		},
		lockdown: func(ctx context.Context, id int64) (int64, error) {
			resp, err := projects.MessageGet(ctx, engine, projects.NewMessageGetRequest(id))
			if err != nil || resp.Message.Lockdown == nil {
				return 0, err
			}
			return resp.Message.Lockdown.ID, nil
		},
		remove: func(ctx context.Context, id int64) error {
			_, err := projects.MessageDelete(ctx, engine, projects.NewMessageDeleteRequest(id))
			return err
		},
	}
}

func linkPrivacyItem() privacyItem {
	return privacyItem{
		name: "link",
		create: func(ctx context.Context, userID int64) (int64, error) {
			req := projects.NewLinkCreateRequest(testResources.ProjectID, "https://example.com")
			req.Private, req.GrantAccessTo = new(true), privacyV1(userID, 0)
			resp, err := projects.LinkCreate(ctx, engine, req)
			if err != nil {
				return 0, err
			}
			return int64(resp.ID), nil
		},
		update: func(ctx context.Context, id int64, private bool, companyID int64) error {
			req := projects.NewLinkUpdateRequest(id)
			req.Private = new(private)
			if private {
				req.GrantAccessTo = privacyV1(0, companyID)
			}
			_, err := projects.LinkUpdate(ctx, engine, req)
			return err
		},
		lockdown: func(ctx context.Context, id int64) (int64, error) {
			resp, err := projects.LinkGet(ctx, engine, projects.NewLinkGetRequest(id))
			if err != nil || resp.Link.Private == 0 {
				return 0, err
			}
			return int64(resp.Link.LockdownID), nil
		},
		remove: func(ctx context.Context, id int64) error {
			_, err := projects.LinkDelete(ctx, engine, projects.NewLinkDeleteRequest(id))
			return err
		},
	}
}

func commentPrivacyItem(taskID int64) privacyItem {
	return privacyItem{
		name: "comment",
		create: func(ctx context.Context, userID int64) (int64, error) {
			req := projects.NewCommentCreateRequestInTask(taskID, "body")
			req.Private, req.GrantAccessTo = new(true), privacyV1(userID, 0)
			resp, err := projects.CommentCreate(ctx, engine, req)
			if err != nil {
				return 0, err
			}
			return int64(resp.ID), nil
		},
		update: func(ctx context.Context, id int64, private bool, companyID int64) error {
			req := projects.NewCommentUpdateRequest(id)
			req.Body = "body"
			req.Private = new(private)
			if private {
				req.GrantAccessTo = privacyV1(0, companyID)
			}
			_, err := projects.CommentUpdate(ctx, engine, req)
			return err
		},
		lockdown: func(ctx context.Context, id int64) (int64, error) {
			resp, err := projects.CommentGet(ctx, engine, projects.NewCommentGetRequest(id))
			if err != nil || resp.Comment.IsPrivate == 0 {
				return 0, err
			}
			return resp.Comment.LockdownID, nil
		},
		remove: func(ctx context.Context, id int64) error {
			_, err := projects.CommentDelete(ctx, engine, projects.NewCommentDeleteRequest(id))
			return err
		},
	}
}
