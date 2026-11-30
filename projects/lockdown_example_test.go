package projects_test

import (
	"context"
	"fmt"
	"net"
	"net/http"

	twapi "github.com/teamwork/twapi-go-sdk"
	"github.com/teamwork/twapi-go-sdk/projects"
	"github.com/teamwork/twapi-go-sdk/session"
)

func ExampleLockdownGet() {
	address, stop, err := startLockdownServer() // mock server for demonstration purposes
	if err != nil {
		fmt.Printf("failed to start server: %s", err)
		return
	}
	defer stop()

	ctx := context.Background()
	engine := twapi.NewEngine(session.NewBearerToken("your_token", fmt.Sprintf("http://%s", address)))

	// A private item reports its lockdown: Task.Lockdown, Tasklist.LockdownID,
	// and so on.
	lockdownRequest := projects.NewLockdownGetRequest(12345)
	lockdownRequest.Include = []projects.LockdownRequestSideload{projects.LockdownRequestSideloadUsers}

	lockdownResponse, err := projects.LockdownGet(ctx, engine, lockdownRequest)
	if err != nil {
		fmt.Printf("failed to retrieve lockdown: %s", err)
	} else {
		fmt.Printf("visible to users %v\n", lockdownResponse.Lockdown.GrantAccessTo.UserIDs)
	}

	// Output: visible to users [777]
}

func startLockdownServer() (string, func(), error) {
	ln, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return "", nil, fmt.Errorf("failed to start server: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /projects/api/v3/lockdowns/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != "12345.json" {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintln(w, `{"lockdown":{"id":12345,"grantAccessTo":{"userIds":[777]}}}`)
	})

	server := &http.Server{Handler: mux}
	go func() {
		_ = server.Serve(ln)
	}()

	return ln.Addr().String(), func() {
		_ = server.Close()
	}, nil
}
