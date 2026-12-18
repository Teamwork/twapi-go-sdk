package projects_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"

	twapi "github.com/teamwork/twapi-go-sdk"
	"github.com/teamwork/twapi-go-sdk/projects"
	"github.com/teamwork/twapi-go-sdk/session"
)

func ExampleUserAssignSkill() {
	address, stop, err := startUserSkillServer() // mock server for demonstration purposes
	if err != nil {
		fmt.Printf("failed to start server: %s", err)
		return
	}
	defer stop()

	ctx := context.Background()
	engine := twapi.NewEngine(session.NewBearerToken("your_token", fmt.Sprintf("http://%s", address)))

	userAssignSkillRequest := projects.NewUserAssignSkillRequest(12345)
	userAssignSkillRequest.People = []projects.UserSkillLevel{
		{UserID: 1, Level: twapi.NewNullableInt64(3)},
		{UserID: 2}, // assigned, keeping any level they already hold
	}

	userAssignSkillResponse, err := projects.UserAssignSkill(ctx, engine, userAssignSkillRequest)
	if err != nil {
		fmt.Printf("failed to assign skill to users: %s", err)
	} else {
		fmt.Printf("assigned skill with identifier %d\n", userAssignSkillResponse.Skill.ID)
	}

	// Output: assigned skill with identifier 12345
}

func ExampleUserUnassignSkill() {
	address, stop, err := startUserSkillServer() // mock server for demonstration purposes
	if err != nil {
		fmt.Printf("failed to start server: %s", err)
		return
	}
	defer stop()

	ctx := context.Background()
	engine := twapi.NewEngine(session.NewBearerToken("your_token", fmt.Sprintf("http://%s", address)))

	userUnassignSkillRequest := projects.NewUserUnassignSkillRequest(12345)
	userUnassignSkillRequest.IDs = []int64{1, 2, 3}

	_, err = projects.UserUnassignSkill(ctx, engine, userUnassignSkillRequest)
	if err != nil {
		fmt.Printf("failed to unassign skill from users: %s", err)
	} else {
		fmt.Println("unassigned skill successfully")
	}

	// Output: unassigned skill successfully
}

func ExampleUserSetSkillLevel() {
	address, stop, err := startUserSkillServer() // mock server for demonstration purposes
	if err != nil {
		fmt.Printf("failed to start server: %s", err)
		return
	}
	defer stop()

	ctx := context.Background()
	engine := twapi.NewEngine(session.NewBearerToken("your_token", fmt.Sprintf("http://%s", address)))

	userSetSkillLevelResponse, err := projects.UserSetSkillLevel(ctx, engine,
		projects.NewUserSetSkillLevelRequest(12345, 777, 3))
	if err != nil {
		fmt.Printf("failed to set skill level: %s", err)
	} else {
		fmt.Printf("re-rated users %v\n", userSetSkillLevelResponse.Affected.UpdatedIDs)
	}

	// Output: re-rated users [777]
}

func startUserSkillServer() (string, func(), error) {
	ln, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return "", nil, fmt.Errorf("failed to start server: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /projects/api/v3/skills/{id}/people", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Unsupported Media Type", http.StatusUnsupportedMediaType)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = fmt.Fprintln(w, `{"skill":{"id":12345,"users":[{"id":1,"type":"users","meta":{"level":3}},`+
			`{"id":2,"type":"users","meta":{"level":null}}]}}`)
	})
	mux.HandleFunc("DELETE /projects/api/v3/skills/{id}/people", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Unsupported Media Type", http.StatusUnsupportedMediaType)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("PATCH /projects/api/v3/skills/{id}/people/{userId}", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Unsupported Media Type", http.StatusUnsupportedMediaType)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, `{"affected":{"addedIds":[],"removedIds":[],"updatedIds":[%s],`+
			`"unchangedIds":[],"affectedIds":[%s]}}`+"\n", r.PathValue("userId"), r.PathValue("userId"))
	})

	server := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer your_token" {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			r.URL.Path = strings.TrimSuffix(r.URL.Path, ".json")
			mux.ServeHTTP(w, r)
		}),
	}

	stop := make(chan struct{})
	go func() {
		_ = server.Serve(ln)
	}()
	go func() {
		<-stop
		_ = server.Shutdown(context.Background())
	}()

	return ln.Addr().String(), func() {
		close(stop)
	}, nil
}
