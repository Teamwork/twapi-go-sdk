package projects

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// LegacyDate is a type alias for time.Time, used to represent legacy date
// values in the API.
type LegacyDate time.Time

// NewLegacyDate creates a new LegacyDate from a time.Time value.
func NewLegacyDate(t time.Time) LegacyDate {
	return LegacyDate(t)
}

// MarshalJSON encodes the LegacyDate as a string in the format "20060102".
func (d LegacyDate) MarshalJSON() ([]byte, error) {
	return []byte(`"` + time.Time(d).Format("20060102") + `"`), nil
}

// UnmarshalJSON decodes a JSON string into a LegacyDate type.
func (d *LegacyDate) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	parsedTime, err := time.Parse("20060102", str)
	if err != nil {
		return err
	}
	*d = LegacyDate(parsedTime)
	return nil
}

// LegacyNumber is a type alias for int64, used to represent numeric values in
// the API.
type LegacyNumber int64

// NewLegacyNumber creates a new LegacyNumber from an int64 value.
func NewLegacyNumber(n int64) LegacyNumber {
	return LegacyNumber(n)
}

// MarshalJSON encodes the LegacyNumber as a string.
func (n LegacyNumber) MarshalJSON() ([]byte, error) {
	return []byte(`"` + strconv.FormatInt(int64(n), 10) + `"`), nil
}

// UnmarshalJSON decodes a JSON string into a LegacyNumber type.
func (n *LegacyNumber) UnmarshalJSON(data []byte) error {
	v, err := strconv.Unquote(string(data))
	if err != nil {
		v = string(data)
	}
	parsedInt, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return err
	}
	*n = LegacyNumber(parsedInt)
	return nil
}

// LegacyOptionalNumber is a LegacyNumber the API may leave blank. It reads ""
// and null as 0, and encodes 0 back as "".
type LegacyOptionalNumber int64

// MarshalJSON encodes the LegacyOptionalNumber as a string, "" when unset.
func (n LegacyOptionalNumber) MarshalJSON() ([]byte, error) {
	if n == 0 {
		return []byte(`""`), nil
	}
	return LegacyNumber(n).MarshalJSON()
}

// UnmarshalJSON decodes a JSON string or number into a LegacyOptionalNumber.
func (n *LegacyOptionalNumber) UnmarshalJSON(data []byte) error {
	if s := string(data); s == `""` || s == "null" {
		*n = 0
		return nil
	}
	var v LegacyNumber
	if err := v.UnmarshalJSON(data); err != nil {
		return err
	}
	*n = LegacyOptionalNumber(v)
	return nil
}

// LegacyNumericList is a type alias for a slice of int64, used to represent a
// list of numeric values in the API.
type LegacyNumericList []int64

// MarshalJSON encodes the LegacyNumericList as a JSON array of strings.
func (l LegacyNumericList) MarshalJSON() ([]byte, error) {
	var result []string
	for _, id := range l {
		result = append(result, strconv.FormatInt(id, 10))
	}
	return fmt.Appendf(nil, `"%s"`, strings.Join(result, ",")), nil
}

// UnmarshalJSON decodes the comma-separated string the legacy API produces, e.g.
// "12345,12346". A bare number and a JSON array are accepted too, since the same
// field arrives in all three shapes; null and "" decode to nil.
func (l *LegacyNumericList) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		*l = nil
		return nil
	}

	if data[0] != '"' && data[0] != '[' {
		var id int64
		if err := json.Unmarshal(data, &id); err != nil {
			return err
		}
		*l = LegacyNumericList{id}
		return nil
	}

	if data[0] == '[' {
		var ids []LegacyNumber
		if err := json.Unmarshal(data, &ids); err != nil {
			return err
		}
		*l = make(LegacyNumericList, 0, len(ids))
		for _, id := range ids {
			*l = append(*l, int64(id))
		}
		return nil
	}

	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	*l = nil
	for part := range strings.SplitSeq(str, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid numeric list item %q: %w", part, err)
		}
		*l = append(*l, id)
	}
	return nil
}

// Add adds a numeric value to the LegacyNumericList.
func (l *LegacyNumericList) Add(n float64) {
	*l = append(*l, int64(n))
}

// UserGroups represents a collection of users, companies, teams, and job roles.
type UserGroups struct {
	UserIDs    []int64 `json:"userIds"`
	CompanyIDs []int64 `json:"companyIds"`
	TeamIDs    []int64 `json:"teamIds"`
	JobRoleIDs []int64 `json:"jobRoleIds"`
}

// LegacyUserGroups represents a collection of users, companies, teams, and job
// roles in a legacy format, where IDs are represented as strings.
//
// The type is shared across endpoints that do not all accept the same groups.
// JobRoleIDs in particular is not universal — the milestone routes drop it (see
// MilestoneCreateRequest.Assignees) — so check the field that carries this type
// rather than assuming every group reaches the endpoint.
type LegacyUserGroups struct {
	UserIDs    []int64
	CompanyIDs []int64
	TeamIDs    []int64

	// JobRoleIDs is not accepted by every endpoint taking this type. Read the
	// docs on the field carrying it before setting this.
	JobRoleIDs []int64
}

// MarshalJSON encodes the LegacyUserGroups as a comma-separated string, where
// user IDs are represented as plain numbers, company IDs are prefixed with "c",
// team IDs are prefixed with "t", and job role IDs are prefixed with "r". The
// output order is user IDs first, followed by team IDs, then company IDs, and
// finally job role IDs.
func (m LegacyUserGroups) MarshalJSON() ([]byte, error) {
	var result string
	for _, id := range m.UserIDs {
		if result != "" {
			result += ","
		}
		result += strconv.FormatInt(id, 10)
	}
	for _, id := range m.TeamIDs {
		if result != "" {
			result += ","
		}
		result += "t" + strconv.FormatInt(id, 10)
	}
	for _, id := range m.CompanyIDs {
		if result != "" {
			result += ","
		}
		result += "c" + strconv.FormatInt(id, 10)
	}
	for _, id := range m.JobRoleIDs {
		if result != "" {
			result += ","
		}
		result += "r" + strconv.FormatInt(id, 10)
	}
	return []byte(`"` + result + `"`), nil
}

// UnmarshalJSON decodes a JSON string into a LegacyUserGroups type.
func (m *LegacyUserGroups) UnmarshalJSON(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	for part := range strings.SplitSeq(str, ",") {
		if len(part) == 0 {
			continue
		}
		switch part[0] {
		case 'c':
			if len(part) < 2 {
				return fmt.Errorf("invalid company ID format: %s", part)
			}
			id, err := strconv.ParseInt(part[1:], 10, 64)
			if err != nil {
				return err
			}
			m.CompanyIDs = append(m.CompanyIDs, id)
		case 't':
			if len(part) < 2 {
				return fmt.Errorf("invalid team ID format: %s", part)
			}
			id, err := strconv.ParseInt(part[1:], 10, 64)
			if err != nil {
				return err
			}
			m.TeamIDs = append(m.TeamIDs, id)
		case 'r':
			if len(part) < 2 {
				return fmt.Errorf("invalid job role ID format: %s", part)
			}
			id, err := strconv.ParseInt(part[1:], 10, 64)
			if err != nil {
				return err
			}
			m.JobRoleIDs = append(m.JobRoleIDs, id)
		default:
			id, err := strconv.ParseInt(part, 10, 64)
			if err != nil {
				return err
			}
			m.UserIDs = append(m.UserIDs, id)
		}
	}
	return nil
}

// IsEmpty checks if the LegacyUserGroups contains no IDs.
func (m LegacyUserGroups) IsEmpty() bool {
	return len(m.UserIDs) == 0 && len(m.CompanyIDs) == 0 &&
		len(m.TeamIDs) == 0 && len(m.JobRoleIDs) == 0
}

// LegacyRelationship describes the relation between the main entity and a
// sideload type.
type LegacyRelationship struct {
	ID   LegacyNumber `json:"id"`
	Type string       `json:"type"`
}
