package projects

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	twapi "github.com/teamwork/twapi-go-sdk"
)

var (
	_ twapi.HTTPRequester = (*UserAssignSkillRequest)(nil)
	_ twapi.HTTPResponser = (*UserAssignSkillResponse)(nil)
	_ twapi.HTTPRequester = (*UserUnassignSkillRequest)(nil)
	_ twapi.HTTPResponser = (*UserUnassignSkillResponse)(nil)
	_ twapi.HTTPRequester = (*UserSetSkillLevelRequest)(nil)
	_ twapi.HTTPResponser = (*UserSetSkillLevelResponse)(nil)
)

// The range of a skill level: an ordinal rating of how proficient a person is
// at a skill they hold. Holding a skill and rating it are separate, so a person
// can hold a skill with no level.
const (
	SkillLevelMin int64 = 1
	SkillLevelMax int64 = 4
)

// UserSkillLevel names one person together with the level they are to hold for
// a skill.
type UserSkillLevel struct {
	// UserID is the unique identifier of the person.
	UserID int64

	// Level is the rating to store, from SkillLevelMin to SkillLevelMax. Leave
	// it unset to keep the level the person already holds, or none for a new
	// assignment; set it to twapi.NullInt64() to leave the skill assigned but
	// unrated.
	Level twapi.NullableInt64
}

// MarshalJSON encodes the person as the relationship the endpoints expect,
// leaving the level out when it is unset.
func (u UserSkillLevel) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		User  twapi.Relationship  `json:"user"`
		Level twapi.NullableInt64 `json:"level,omitzero"`
	}{
		User:  twapi.Relationship{ID: u.UserID, Type: "users"},
		Level: u.Level,
	})
}

// UserAssignSkillRequestPath contains the path parameters for assigning users
// to a skill.
type UserAssignSkillRequestPath struct {
	// ID is the unique identifier of the skill.
	ID int64
}

// UserAssignSkillRequest represents the request body for assigning a skill to
// one or more users. It adds to the people who hold the skill and removes no
// one. Assigning someone who already holds the skill re-rates them when the
// request carries a level for them.
//
// Name the people either as IDs, with no level each, or as People, with a level
// each. The endpoint rejects a request that names both.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/skills/post-projects-api-v3-skills-id-people-json
type UserAssignSkillRequest struct {
	// Path contains the path parameters for the request.
	Path UserAssignSkillRequestPath `json:"-"`

	// IDs are the unique identifiers of the users to assign the skill to,
	// without a level each.
	IDs []int64 `json:"userIds,omitempty"`

	// People are the users to assign the skill to, each with the level they
	// are to hold for it. A user may appear only once.
	People []UserSkillLevel `json:"people,omitempty"`
}

// NewUserAssignSkillRequest creates a new UserAssignSkillRequest with the
// provided skill ID.
func NewUserAssignSkillRequest(skillID int64) UserAssignSkillRequest {
	return UserAssignSkillRequest{
		Path: UserAssignSkillRequestPath{
			ID: skillID,
		},
	}
}

// HTTPRequest creates an HTTP request for the UserAssignSkillRequest.
func (s UserAssignSkillRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := fmt.Sprintf("%s/projects/api/v3/skills/%d/people.json", server, s.Path.ID)

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(s); err != nil {
		return nil, fmt.Errorf("failed to encode assign skill request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uri, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// UserAssignSkillResponse represents the response body for assigning a skill
// to users.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/skills/post-projects-api-v3-skills-id-people-json
type UserAssignSkillResponse struct {
	// Skill contains the skill after the assignment.
	Skill Skill `json:"skill"`
}

// HandleHTTPResponse handles the HTTP response for the UserAssignSkillResponse.
// If some unexpected HTTP status code is returned by the API, a twapi.HTTPError
// is returned.
func (s *UserAssignSkillResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusCreated {
		return twapi.NewHTTPError(resp, "failed to assign skill")
	}
	if err := json.NewDecoder(resp.Body).Decode(s); err != nil {
		return fmt.Errorf("failed to decode assign skill response: %w", err)
	}
	if s.Skill.ID == 0 {
		return fmt.Errorf("assign skill response does not contain a valid identifier")
	}
	return nil
}

// UserAssignSkill assigns a skill to users using the provided request and
// returns the response.
func UserAssignSkill(
	ctx context.Context,
	engine *twapi.Engine,
	req UserAssignSkillRequest,
) (*UserAssignSkillResponse, error) {
	return twapi.Execute[UserAssignSkillRequest, *UserAssignSkillResponse](ctx, engine, req)
}

// UserUnassignSkillRequestPath contains the path parameters for unassigning
// users from a skill.
type UserUnassignSkillRequestPath struct {
	// ID is the unique identifier of the skill.
	ID int64
}

// UserUnassignSkillRequest represents the request body for removing a skill
// from one or more users. Removing the skill discards the level they held for
// it.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/skills/delete-projects-api-v3-skills-id-people-json
type UserUnassignSkillRequest struct {
	// Path contains the path parameters for the request.
	Path UserUnassignSkillRequestPath `json:"-"`

	// IDs are the unique identifiers of the users to remove the skill from.
	IDs []int64 `json:"userIds"`
}

// NewUserUnassignSkillRequest creates a new UserUnassignSkillRequest with the
// provided skill ID.
func NewUserUnassignSkillRequest(skillID int64) UserUnassignSkillRequest {
	return UserUnassignSkillRequest{
		Path: UserUnassignSkillRequestPath{
			ID: skillID,
		},
	}
}

// HTTPRequest creates an HTTP request for the UserUnassignSkillRequest.
func (s UserUnassignSkillRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := fmt.Sprintf("%s/projects/api/v3/skills/%d/people.json", server, s.Path.ID)

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(s); err != nil {
		return nil, fmt.Errorf("failed to encode unassign skill request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, uri, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// UserUnassignSkillResponse represents the response body for removing a skill
// from users.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/skills/delete-projects-api-v3-skills-id-people-json
type UserUnassignSkillResponse struct{}

// HandleHTTPResponse handles the HTTP response for the
// UserUnassignSkillResponse. If some unexpected HTTP status code is returned by
// the API, a twapi.HTTPError is returned.
func (s *UserUnassignSkillResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusNoContent {
		return twapi.NewHTTPError(resp, "failed to unassign skill")
	}
	return nil
}

// UserUnassignSkill removes a skill from users using the provided request and
// returns the response.
func UserUnassignSkill(
	ctx context.Context,
	engine *twapi.Engine,
	req UserUnassignSkillRequest,
) (*UserUnassignSkillResponse, error) {
	return twapi.Execute[UserUnassignSkillRequest, *UserUnassignSkillResponse](ctx, engine, req)
}

// UserSetSkillLevelRequestPath contains the path parameters for rating a person
// for a skill.
type UserSetSkillLevelRequestPath struct {
	// ID is the unique identifier of the skill.
	ID int64

	// UserID is the unique identifier of the person.
	UserID int64
}

// UserSetSkillLevelRequest represents the request body for setting the level a
// single person holds for a single skill. It assigns the skill to the person
// when they do not hold it yet.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/skills/patch-projects-api-v3-skills-id-people-user-id-json
type UserSetSkillLevelRequest struct {
	// Path contains the path parameters for the request.
	Path UserSetSkillLevelRequestPath `json:"-"`

	// Level is the rating to store, from SkillLevelMin to SkillLevelMax. Set it
	// to twapi.NullInt64() to leave the skill assigned but unrated. The
	// endpoint answers 422 when it is unset.
	Level twapi.NullableInt64 `json:"level,omitzero"`
}

// NewUserSetSkillLevelRequest creates a new UserSetSkillLevelRequest that rates
// the person at the provided level.
func NewUserSetSkillLevelRequest(skillID, userID, level int64) UserSetSkillLevelRequest {
	return UserSetSkillLevelRequest{
		Path: UserSetSkillLevelRequestPath{
			ID:     skillID,
			UserID: userID,
		},
		Level: twapi.NewNullableInt64(level),
	}
}

// HTTPRequest creates an HTTP request for the UserSetSkillLevelRequest.
func (s UserSetSkillLevelRequest) HTTPRequest(ctx context.Context, server string) (*http.Request, error) {
	uri := fmt.Sprintf("%s/projects/api/v3/skills/%d/people/%d.json", server, s.Path.ID, s.Path.UserID)

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(s); err != nil {
		return nil, fmt.Errorf("failed to encode set skill level request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, uri, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

// SkillAffected reports which people a skill assignment write touched, by user
// ID. A user appears in UpdatedIDs or UnchangedIDs, never both.
type SkillAffected struct {
	// AddedIDs are the users newly assigned the skill.
	AddedIDs []int64 `json:"addedIds"`

	// RemovedIDs are the users who no longer hold the skill.
	RemovedIDs []int64 `json:"removedIds"`

	// UpdatedIDs are the users who already held the skill and whose level
	// changed.
	UpdatedIDs []int64 `json:"updatedIds"`

	// UnchangedIDs are the users the write named whose assignment it left as
	// it was.
	UnchangedIDs []int64 `json:"unchangedIds"`

	// AffectedIDs are the users the write changed: added, removed or re-rated.
	AffectedIDs []int64 `json:"affectedIds"`
}

// UserSetSkillLevelResponse represents the response body for setting the level
// a person holds for a skill.
//
// https://apidocs.teamwork.com/docs/teamwork/v3/skills/patch-projects-api-v3-skills-id-people-user-id-json
type UserSetSkillLevelResponse struct {
	// Affected reports whether the person was newly assigned, re-rated or left
	// as they were.
	Affected SkillAffected `json:"affected"`
}

// HandleHTTPResponse handles the HTTP response for the
// UserSetSkillLevelResponse. If some unexpected HTTP status code is returned by
// the API, a twapi.HTTPError is returned.
func (s *UserSetSkillLevelResponse) HandleHTTPResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return twapi.NewHTTPError(resp, "failed to set skill level")
	}
	if err := json.NewDecoder(resp.Body).Decode(s); err != nil {
		return fmt.Errorf("failed to decode set skill level response: %w", err)
	}
	return nil
}

// UserSetSkillLevel sets the level a person holds for a skill using the
// provided request and returns the response.
func UserSetSkillLevel(
	ctx context.Context,
	engine *twapi.Engine,
	req UserSetSkillLevelRequest,
) (*UserSetSkillLevelResponse, error) {
	return twapi.Execute[UserSetSkillLevelRequest, *UserSetSkillLevelResponse](ctx, engine, req)
}
