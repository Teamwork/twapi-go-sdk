package projects_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	twapi "github.com/teamwork/twapi-go-sdk"
	"github.com/teamwork/twapi-go-sdk/projects"
)

func TestUserAssignSkill(t *testing.T) {
	if engine == nil {
		t.Skip("Skipping test because the engine is not initialized")
	}

	tests := []struct {
		name  string
		input func(skillID int64) projects.UserAssignSkillRequest
	}{{
		name: "plain user ids",
		input: func(skillID int64) projects.UserAssignSkillRequest {
			req := projects.NewUserAssignSkillRequest(skillID)
			req.IDs = []int64{testResources.UserID}
			return req
		},
	}, {
		name: "people with a level",
		input: func(skillID int64) projects.UserAssignSkillRequest {
			req := projects.NewUserAssignSkillRequest(skillID)
			req.People = []projects.UserSkillLevel{{
				UserID: testResources.UserID,
				Level:  twapi.NewNullableInt64(projects.SkillLevelMax),
			}}
			return req
		},
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			skillID, skillCleanup, err := createSkill(t)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(skillCleanup)

			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			t.Cleanup(cancel)

			if _, err := projects.UserAssignSkill(ctx, engine, tt.input(skillID)); err != nil {
				t.Errorf("unexpected error: %s", err)
			}
		})
	}
}

func TestUserUnassignSkill(t *testing.T) {
	if engine == nil {
		t.Skip("Skipping test because the engine is not initialized")
	}

	skillID, skillCleanup, err := createSkill(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(skillCleanup)

	assign := projects.NewUserAssignSkillRequest(skillID)
	assign.IDs = []int64{testResources.UserID}
	if _, err := projects.UserAssignSkill(t.Context(), engine, assign); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)

	unassign := projects.NewUserUnassignSkillRequest(skillID)
	unassign.IDs = []int64{testResources.UserID}
	if _, err := projects.UserUnassignSkill(ctx, engine, unassign); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
}

func TestUserSetSkillLevel(t *testing.T) {
	if engine == nil {
		t.Skip("Skipping test because the engine is not initialized")
	}

	skillID, skillCleanup, err := createSkill(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(skillCleanup)

	// The steps run in order on one assignment: the first rating assigns the
	// skill, the second re-rates it and the last leaves it unrated.
	steps := []struct {
		name  string
		level twapi.NullableInt64
		check func(projects.SkillAffected) bool
	}{{
		name:  "assigns an unassigned person",
		level: twapi.NewNullableInt64(projects.SkillLevelMin),
		check: func(a projects.SkillAffected) bool { return len(a.AddedIDs) == 1 },
	}, {
		name:  "re-rates a holder",
		level: twapi.NewNullableInt64(projects.SkillLevelMax),
		check: func(a projects.SkillAffected) bool { return len(a.UpdatedIDs) == 1 },
	}, {
		name:  "leaves the skill unrated",
		level: twapi.NullInt64(),
		check: func(a projects.SkillAffected) bool { return len(a.UpdatedIDs) == 1 },
	}}

	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			t.Cleanup(cancel)

			req := projects.NewUserSetSkillLevelRequest(skillID, testResources.UserID, 0)
			req.Level = step.level
			response, err := projects.UserSetSkillLevel(ctx, engine, req)
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if !step.check(response.Affected) {
				t.Errorf("unexpected affected report: %+v", response.Affected)
			}
		})
	}
}

// TestUserSkillRoutes pins the method and path of each request, since the
// assign and unassign requests share a path and differ only by method.
func TestUserSkillRoutes(t *testing.T) {
	tests := []struct {
		name      string
		requester twapi.HTTPRequester
		method    string
		path      string
	}{{
		name:      "assign",
		requester: projects.NewUserAssignSkillRequest(12345),
		method:    http.MethodPost,
		path:      "/projects/api/v3/skills/12345/people.json",
	}, {
		name:      "unassign",
		requester: projects.NewUserUnassignSkillRequest(12345),
		method:    http.MethodDelete,
		path:      "/projects/api/v3/skills/12345/people.json",
	}, {
		name:      "set level",
		requester: projects.NewUserSetSkillLevelRequest(12345, 777, 2),
		method:    http.MethodPatch,
		path:      "/projects/api/v3/skills/12345/people/777.json",
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := tt.requester.HTTPRequest(context.Background(), "http://example.com")
			if err != nil {
				t.Fatalf("failed to build the request: %s", err)
			}
			if req.Method != tt.method {
				t.Errorf("expected method %s, got %s", tt.method, req.Method)
			}
			if req.URL.Path != tt.path {
				t.Errorf("expected path %s, got %s", tt.path, req.URL.Path)
			}
		})
	}
}

// TestUserSkillLevelEncoding pins the three states of a level. The endpoints
// read an absent level as "leave it alone" and a null as "assigned but
// unrated", so an unset level encoded as null would clear every rating the
// request was not meant to touch.
func TestUserSkillLevelEncoding(t *testing.T) {
	tests := []struct {
		name   string
		level  twapi.NullableInt64
		want   any
		absent bool
	}{{
		name:   "unset",
		absent: true,
	}, {
		name:  "rated",
		level: twapi.NewNullableInt64(3),
		want:  float64(3),
	}, {
		name:  "unrated",
		level: twapi.NullInt64(),
		want:  nil,
	}}

	for _, tt := range tests {
		t.Run(tt.name+" person", func(t *testing.T) {
			req := projects.NewUserAssignSkillRequest(12345)
			req.People = []projects.UserSkillLevel{{UserID: 777, Level: tt.level}}
			body := encodeRequestBody(t, req)

			if _, ok := body["userIds"]; ok {
				t.Errorf("expected no userIds key alongside people, got %v", body)
			}
			people, ok := body["people"].([]any)
			if !ok || len(people) != 1 {
				t.Fatalf("expected one person in the request body, got %v", body)
			}
			person := people[0].(map[string]any)
			user, ok := person["user"].(map[string]any)
			if !ok || user["id"] != float64(777) || user["type"] != "users" {
				t.Errorf("expected the user relationship {777 users}, got %v", person["user"])
			}
			assertLevel(t, person, tt.want, tt.absent)
		})

		t.Run(tt.name+" single", func(t *testing.T) {
			req := projects.NewUserSetSkillLevelRequest(12345, 777, 0)
			req.Level = tt.level
			assertLevel(t, encodeRequestBody(t, req), tt.want, tt.absent)
		})
	}
}

// TestUserAssignSkillIDsEncoding pins that plain IDs travel as userIds with no
// people key, since the endpoint rejects a request naming both.
func TestUserAssignSkillIDsEncoding(t *testing.T) {
	req := projects.NewUserAssignSkillRequest(12345)
	req.IDs = []int64{777, 12345}
	body := encodeRequestBody(t, req)

	if _, ok := body["people"]; ok {
		t.Errorf("expected no people key alongside userIds, got %v", body)
	}
	ids, ok := body["userIds"].([]any)
	if !ok || len(ids) != 2 || ids[0] != float64(777) || ids[1] != float64(12345) {
		t.Errorf("expected userIds [777 12345], got %v", body["userIds"])
	}
}

func assertLevel(t *testing.T, object map[string]any, want any, absent bool) {
	t.Helper()

	got, ok := object["level"]
	switch {
	case absent && ok:
		t.Errorf("expected no level key, got %v", got)
	case !absent && !ok:
		t.Errorf("expected a level key, got %v", object)
	case !absent && got != want:
		t.Errorf("expected level %v, got %v", want, got)
	}
}
