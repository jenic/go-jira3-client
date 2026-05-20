package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Agile resource types and operations in this file cover Jira boards, sprints, epics, and sprint issue listings.

// Board represents a Jira Agile board.
type Board struct {
	// ID is the Jira Agile board identifier.
	ID int64 `json:"id"`
	// Name is the display name of the board.
	Name string `json:"name"`
	// Type is the board type reported by Jira, such as scrum or kanban.
	Type string `json:"type"`
}

// BoardEstimation describes the estimation field configured for a Jira Agile board.
type BoardEstimation struct {
	// Type is the estimation type configured for the board, such as field or none.
	Type string `json:"type"`
	// FieldID is the Jira field identifier used for estimates, such as customfield_10016.
	FieldID string `json:"fieldId"`
	// DisplayName is the human-readable name of the estimation field.
	DisplayName string `json:"displayName"`
}

type boardsResp struct {
	Values []Board `json:"values"`
}

// AgileListBoards lists Agile boards with optional filters.
func (c *Client) AgileListBoards(ctx context.Context, typ, name, project string, startAt, maxResults int) ([]Board, error) {
	q := url.Values{}
	if typ != "" {
		q.Set("type", typ)
	}
	if name != "" {
		q.Set("name", name)
	}
	if project != "" {
		q.Set("projectKeyOrId", project)
	}
	if startAt > 0 {
		q.Set("startAt", strconv.Itoa(startAt))
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	}
	var out boardsResp
	if err := c.do(ctx, http.MethodGet, "/rest/agile/1.0/board", q, nil, &out); err != nil {
		return nil, err
	}
	return out.Values, nil
}

// AgileBoardEstimation fetches the estimation field configured for an Agile board.
func (c *Client) AgileBoardEstimation(ctx context.Context, boardID int64) (*BoardEstimation, error) {
	if boardID <= 0 {
		return nil, nil
	}
	var out struct {
		Estimation struct {
			Type  string `json:"type"`
			Field struct {
				FieldID     string `json:"fieldId"`
				DisplayName string `json:"displayName"`
			} `json:"field"`
		} `json:"estimation"`
	}
	if err := c.do(ctx, http.MethodGet, "/rest/agile/1.0/board/"+strconv.FormatInt(boardID, 10)+"/configuration", nil, nil, &out); err != nil {
		return nil, err
	}
	return &BoardEstimation{
		Type:        strings.TrimSpace(out.Estimation.Type),
		FieldID:     strings.TrimSpace(out.Estimation.Field.FieldID),
		DisplayName: strings.TrimSpace(out.Estimation.Field.DisplayName),
	}, nil
}

// Sprint represents an Agile sprint entry.
type Sprint struct {
	// ID is the Jira sprint identifier.
	ID int64 `json:"id"`
	// Name is the display name of the sprint.
	Name string `json:"name"`
	// State is the Jira sprint state, such as future, active, or closed.
	State string `json:"state"`
	// OriginBoardID is the board that owns the sprint.
	OriginBoardID int64 `json:"originBoardId"`
	// StartDate is the sprint start timestamp in Jira's wire format when available.
	StartDate string `json:"startDate,omitempty"`
	// EndDate is the sprint end timestamp in Jira's wire format when available.
	EndDate string `json:"endDate,omitempty"`
}

type sprintsResp struct {
	Values []Sprint `json:"values"`
}

// AgileListSprints lists sprints for a board with optional state filtering.
func (c *Client) AgileListSprints(ctx context.Context, boardID int64, state string) ([]Sprint, error) {
	q := url.Values{}
	if s := strings.TrimSpace(state); s != "" {
		q.Set("state", s)
	}
	var out sprintsResp
	if err := c.do(ctx, http.MethodGet, "/rest/agile/1.0/board/"+strconv.FormatInt(boardID, 10)+"/sprint", q, nil, &out); err != nil {
		return nil, err
	}
	return out.Values, nil
}

// AgileListSprintsPage lists sprints with pagination controls.
func (c *Client) AgileListSprintsPage(ctx context.Context, boardID int64, state string, startAt, maxResults int) ([]Sprint, error) {
	q := url.Values{}
	if s := strings.TrimSpace(state); s != "" {
		q.Set("state", s)
	}
	if startAt > 0 {
		q.Set("startAt", strconv.Itoa(startAt))
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	}
	var out sprintsResp
	if err := c.do(ctx, http.MethodGet, "/rest/agile/1.0/board/"+strconv.FormatInt(boardID, 10)+"/sprint", q, nil, &out); err != nil {
		return nil, err
	}
	return out.Values, nil
}

// AgileIssue represents a minimal issue payload for sprint issue listings.
type AgileIssue struct {
	// Key is the Jira issue key.
	Key    string `json:"key"`
	Fields struct {
		// Summary is the issue summary field.
		Summary string `json:"summary"`
		Status  struct {
			// Name is the workflow status name shown in Jira.
			Name string `json:"name"`
		} `json:"status"`
		Assignee *struct {
			// DisplayName is the assignee's display name when Jira includes an assignee.
			DisplayName string `json:"displayName"`
		} `json:"assignee"`
	} `json:"fields"`
}

// AgileIssueList is the paged response envelope returned by Agile sprint and epic issue endpoints.
type AgileIssueList struct {
	// StartAt is the offset Jira reports for the current page.
	StartAt int `json:"startAt"`
	// MaxResults is the page size Jira applied to the request.
	MaxResults int `json:"maxResults"`
	// Total is the total result count when Jira provides it.
	Total int `json:"total"`
	// Issues contains the issues returned for the current page.
	Issues []AgileIssue `json:"issues"`
}

// IssueEstimation describes an issue estimate as reported by Jira Software for a board.
type IssueEstimation struct {
	// FieldID is the Jira field identifier used for the issue estimate.
	FieldID string `json:"fieldId"`
	// Value is the normalized estimate value returned by Jira.
	Value string `json:"value"`
}

// AgileSprintIssues returns issues in a sprint with pagination controls.
func (c *Client) AgileSprintIssues(ctx context.Context, sprintID int64, fields []string, startAt, maxResults int) (*AgileIssueList, error) {
	q := url.Values{}
	if startAt > 0 {
		q.Set("startAt", strconv.Itoa(startAt))
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	}
	if len(fields) > 0 {
		q.Set("fields", strings.Join(fields, ","))
	}
	var out AgileIssueList
	if err := c.do(ctx, http.MethodGet, "/rest/agile/1.0/sprint/"+strconv.FormatInt(sprintID, 10)+"/issue", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AgileIssueEstimation fetches the issue estimate for a board from Jira Software.
func (c *Client) AgileIssueEstimation(ctx context.Context, boardID int64, issueIDOrKey string) (*IssueEstimation, error) {
	issueIDOrKey = strings.TrimSpace(issueIDOrKey)
	if boardID <= 0 || issueIDOrKey == "" {
		return nil, nil
	}
	q := url.Values{}
	q.Set("boardId", strconv.FormatInt(boardID, 10))
	var out struct {
		FieldID string `json:"fieldId"`
		Value   any    `json:"value"`
	}
	if err := c.do(ctx, http.MethodGet, "/rest/agile/1.0/issue/"+c.pathSegment(issueIDOrKey)+"/estimation", q, nil, &out); err != nil {
		return nil, err
	}
	return &IssueEstimation{FieldID: strings.TrimSpace(out.FieldID), Value: estimationValue(out.Value)}, nil
}

// AgileUpdateIssueEstimation updates the issue estimate for a board in Jira Software.
func (c *Client) AgileUpdateIssueEstimation(ctx context.Context, boardID int64, issueIDOrKey string, value string) (*IssueEstimation, error) {
	issueIDOrKey = strings.TrimSpace(issueIDOrKey)
	if boardID <= 0 || issueIDOrKey == "" {
		return nil, nil
	}
	q := url.Values{}
	q.Set("boardId", strconv.FormatInt(boardID, 10))
	body := map[string]any{"value": value}
	var out struct {
		FieldID string `json:"fieldId"`
		Value   any    `json:"value"`
	}
	if err := c.do(ctx, http.MethodPut, "/rest/agile/1.0/issue/"+c.pathSegment(issueIDOrKey)+"/estimation", q, toJSONReader(body), &out); err != nil {
		return nil, err
	}
	return &IssueEstimation{FieldID: strings.TrimSpace(out.FieldID), Value: estimationValue(out.Value)}, nil
}

// Epic represents a minimal Agile epic entry.
type Epic struct {
	// ID is the Jira epic identifier reported by the Agile API.
	ID int64 `json:"id"`
	// Name is the epic name reported by the Agile API.
	Name string `json:"name"`
}

type epicsResp struct {
	Values []Epic `json:"values"`
}

// AgileListEpics lists epics for a board.
func (c *Client) AgileListEpics(ctx context.Context, boardID int64, startAt, maxResults int) ([]Epic, error) {
	q := url.Values{}
	if startAt > 0 {
		q.Set("startAt", strconv.Itoa(startAt))
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	}
	var out epicsResp
	if err := c.do(ctx, http.MethodGet, "/rest/agile/1.0/board/"+strconv.FormatInt(boardID, 10)+"/epic", q, nil, &out); err != nil {
		return nil, err
	}
	return out.Values, nil
}

// AgileCreateSprint creates a sprint on a board.
// start and end should be in UTC. Jira expects RFC3339-like with milliseconds and 'Z'.
func (c *Client) AgileCreateSprint(ctx context.Context, name string, start, end time.Time, boardID int64, goal string) (*Sprint, error) {
	// Ensure UTC and format: 2006-01-02T15:04:05.000Z
	const fmtZ = "2006-01-02T15:04:05.000Z"
	payload := map[string]any{
		"name":          name,
		"startDate":     start.UTC().Format(fmtZ),
		"endDate":       end.UTC().Format(fmtZ),
		"originBoardId": boardID,
	}
	if strings.TrimSpace(goal) != "" {
		payload["goal"] = goal
	}
	var out Sprint
	if err := c.do(ctx, http.MethodPost, "/rest/agile/1.0/sprint", nil, toJSONReader(payload), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AgileEpicIssues lists issues in an epic.
func (c *Client) AgileEpicIssues(ctx context.Context, epicID int64, fields []string, startAt, maxResults int) (*AgileIssueList, error) {
	q := url.Values{}
	if startAt > 0 {
		q.Set("startAt", strconv.Itoa(startAt))
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	}
	if len(fields) > 0 {
		q.Set("fields", strings.Join(fields, ","))
	}
	var out AgileIssueList
	if err := c.do(ctx, http.MethodGet, "/rest/agile/1.0/epic/"+strconv.FormatInt(epicID, 10)+"/issue", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AgileAddIssuesToEpic adds issues to an epic.
func (c *Client) AgileAddIssuesToEpic(ctx context.Context, epicID int64, issues []string) error {
	body := map[string]any{"issues": issues}
	return c.do(ctx, http.MethodPost, "/rest/agile/1.0/epic/"+strconv.FormatInt(epicID, 10)+"/issue", nil, toJSONReader(body), nil)
}

// AgileRemoveIssuesFromEpic removes issues from their current epic (moves to none).
func (c *Client) AgileRemoveIssuesFromEpic(ctx context.Context, issues []string) error {
	body := map[string]any{"issues": issues}
	return c.do(ctx, http.MethodPost, "/rest/agile/1.0/epic/none/issue", nil, toJSONReader(body), nil)
}

// AgileAddIssuesToSprint assigns issues to a sprint.
// POST /rest/agile/1.0/sprint/{sprintId}/issue with {"issues":[...]}.
func (c *Client) AgileAddIssuesToSprint(ctx context.Context, sprintID int64, issues []string) error {
	if sprintID == 0 || len(issues) == 0 {
		return nil
	}
	body := map[string]any{"issues": issues}
	return c.do(ctx, http.MethodPost, "/rest/agile/1.0/sprint/"+strconv.FormatInt(sprintID, 10)+"/issue", nil, toJSONReader(body), nil)
}

func estimationValue(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(x), 'f', -1, 32)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case json.Number:
		return x.String()
	default:
		return strings.TrimSpace(fmt.Sprint(x))
	}
}
