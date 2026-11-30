package projects

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	twapi "github.com/teamwork/twapi-go-sdk"
)

// Lockdown is the access list of a private item: the users, companies and
// teams that can see it. Tasks, tasklists, milestones, messages, comments,
// links, notebooks and files point to one when they are private, and items
// that inherit privacy share their parent's.
//
// Owner-company administrators can see every item, whether they are listed or
// not.
type Lockdown struct {
	// ID is the unique identifier of the lockdown.
	ID int64 `json:"id"`

	// User is the user who set the access list.
	User *twapi.Relationship `json:"user"`

	// UpdatedAt is when the access list was last set.
	UpdatedAt time.Time `json:"updatedAt"`

	// GrantAccessTo is who can see the items.
	GrantAccessTo LockdownAccessList `json:"grantAccessTo"`
}

// LockdownAccessList lists who can see the items of a lockdown.
type LockdownAccessList struct {
	// UserIDs are the users that can see the items.
	UserIDs []int64 `json:"userIds"`

	// CompanyIDs are the companies whose users can see the items.
	CompanyIDs []int64 `json:"companyIds"`

	// TeamIDs are the teams whose members can see the items.
	TeamIDs []int64 `json:"teamIds"`
}

// LockdownRequestSideload contains the possible sideload options when loading
// a lockdown.
type LockdownRequestSideload string

// List of possible sideload options for LockdownRequestSideload.
const (
	LockdownRequestSideloadUsers     LockdownRequestSideload = "users"
	LockdownRequestSideloadCompanies LockdownRequestSideload = "companies"
	LockdownRequestSideloadTeams     LockdownRequestSideload = "teams"
)

// LockdownGetRequestPath contains the path parameters for loading a lockdown.
type LockdownGetRequestPath struct {
	// ID is the unique identifier of the lockdown to be retrieved.
	ID int64
}

// LockdownGetRequest represents the request for loading a single lockdown.
type LockdownGetRequest struct {
	// Path contains the path parameters for the request.
	Path LockdownGetRequestPath

	// Include contains additional related information to include in the response
	// as a sideload.
	Include []LockdownRequestSideload
}

// NewLockdownGetRequest creates a new LockdownGetRequest with the provided
// lockdown ID.
func NewLockdownGetRequest(lockdownID int64) LockdownGetRequest {
	return LockdownGetRequest{
		Path: LockdownGetRequestPath{
			ID: lockdownID,
		},
	}
}

// HTTPRequest creates an HTTP request for the LockdownGetRequest.
func (l LockdownGetRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := server + "/projects/api/v3/lockdowns/" + strconv.FormatInt(l.Path.ID, 10) + ".json"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}

	query := req.URL.Query()
	querySetStrings(query, "include", l.Include)
	req.URL.RawQuery = query.Encode()

	return req, nil
}

// LockdownGetResponse contains a lockdown and its sideloads.
type LockdownGetResponse struct {
	Lockdown Lockdown `json:"lockdown"`

	Included struct {
		// Users is keyed by the string representation of the user ID.
		Users map[string]User `json:"users,omitempty"`

		// Companies is keyed by the string representation of the company ID.
		Companies map[string]Company `json:"companies,omitempty"`

		// Teams is keyed by the string representation of the team ID.
		Teams map[string]Team `json:"teams,omitempty"`
	} `json:"included"`
}

// HandleHTTPResponse handles the HTTP response for the LockdownGetResponse. If
// some unexpected HTTP status code is returned by the API, a twapi.HTTPError is
// returned.
func (l *LockdownGetResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to retrieve lockdown")
	}
	if err := json.NewDecoder(resp.Body).Decode(l); err != nil {
		return fmt.Errorf("failed to decode retrieve lockdown response: %w", err)
	}
	return nil
}

// LockdownGet retrieves a single lockdown using the provided request and
// returns the response.
func LockdownGet(
	ctx context.Context,
	engine *twapi.Engine,
	req LockdownGetRequest,
) (*LockdownGetResponse, error) {
	return twapi.Execute[LockdownGetRequest, *LockdownGetResponse](ctx, engine, req)
}
