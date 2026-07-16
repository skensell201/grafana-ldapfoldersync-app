package plugin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// grafanaClient talks back to the Grafana instance the plugin is running in,
// authenticated as a service account token. All calls are scoped to whatever
// org that token belongs to — this plugin is designed for the single-org case
// (see README, "Method 2" in the accompanying design notes).
type grafanaClient struct {
	baseURL string
	token   string
	http    *http.Client
}

func newGrafanaClient(baseURL, token string) *grafanaClient {
	return &grafanaClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    &http.Client{},
	}
}

func (c *grafanaClient) do(method, path string, body, out interface{}) error {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.baseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("grafana api %s %s: %d %s", method, path, resp.StatusCode, string(b))
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

type gfTeam struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// getOrCreateTeam finds a team by exact name, creating it if it doesn't
// exist yet. One Grafana team is used per mapped AD group.
func (c *grafanaClient) getOrCreateTeam(name string) (int64, error) {
	var search struct {
		Teams []gfTeam `json:"teams"`
	}
	if err := c.do("GET", "/api/teams/search?query="+url.QueryEscape(name), nil, &search); err != nil {
		return 0, err
	}
	for _, t := range search.Teams {
		if t.Name == name {
			return t.ID, nil
		}
	}

	var created struct {
		TeamID int64 `json:"teamId"`
	}
	if err := c.do("POST", "/api/teams", map[string]string{"name": name}, &created); err != nil {
		return 0, err
	}
	return created.TeamID, nil
}

type gfTeamMember struct {
	UserID int64  `json:"userId"`
	Login  string `json:"login"`
}

func (c *grafanaClient) getTeamMembers(teamID int64) ([]gfTeamMember, error) {
	var members []gfTeamMember
	err := c.do("GET", fmt.Sprintf("/api/teams/%d/members", teamID), nil, &members)
	return members, err
}

func (c *grafanaClient) addTeamMember(teamID, userID int64) error {
	return c.do("POST", fmt.Sprintf("/api/teams/%d/members", teamID), map[string]int64{"userId": userID}, nil)
}

func (c *grafanaClient) removeTeamMember(teamID, userID int64) error {
	return c.do("DELETE", fmt.Sprintf("/api/teams/%d/members/%d", teamID, userID), nil, nil)
}

type gfOrgUser struct {
	UserID int64  `json:"userId"`
	Login  string `json:"login"`
	Email  string `json:"email"`
}

// listOrgUsers returns every user in the token's organization. This uses the
// org-scoped /api/org/users endpoint (permission org.users:read, held by an
// Org Admin) rather than /api/users/lookup, which requires a Grafana *server*
// admin and 403s for an ordinary Org Admin service-account token. One call
// resolves all logins, and users who have never logged into Grafana yet are
// simply absent — nothing to add to a team until their account exists.
func (c *grafanaClient) listOrgUsers() ([]gfOrgUser, error) {
	var all []gfOrgUser
	page := 1
	for {
		var batch []gfOrgUser
		path := fmt.Sprintf("/api/org/users?perpage=1000&page=%d", page)
		if err := c.do("GET", path, nil, &batch); err != nil {
			return nil, err
		}
		all = append(all, batch...)
		if len(batch) < 1000 {
			break
		}
		page++
	}
	return all, nil
}

type gfPermissionItem struct {
	TeamID     int64  `json:"teamId,omitempty"`
	UserID     int64  `json:"userId,omitempty"`
	Role       string `json:"role,omitempty"`
	Permission int    `json:"permission"`
}

// setFolderTeamPermission grants the team a permission level on the folder,
// replacing any prior entry for that same team while leaving every other
// permission on the folder untouched.
//
// NOTE: this uses the legacy /api/folders/:uid/permissions endpoint. On
// Grafana instances running in RBAC-only mode (fine-grained access control
// fully enforced, legacy permissions disabled), swap this for the
// /api/access-control/folders/:uid resource-permissions API instead — the
// request/response shape differs. See README for details.
func (c *grafanaClient) setFolderTeamPermission(folderUID string, teamID int64, permission string) error {
	var current []gfPermissionItem
	if err := c.do("GET", fmt.Sprintf("/api/folders/%s/permissions", folderUID), nil, &current); err != nil {
		return err
	}

	kept := current[:0]
	for _, p := range current {
		if p.TeamID == teamID {
			continue // dropped here, re-added below with the current level
		}
		kept = append(kept, p)
	}
	kept = append(kept, gfPermissionItem{TeamID: teamID, Permission: PermissionLevels[permission]})

	return c.do("POST", fmt.Sprintf("/api/folders/%s/permissions", folderUID), map[string]interface{}{"items": kept}, nil)
}

type gfFolder struct {
	UID   string `json:"uid"`
	Title string `json:"title"`
}

func (c *grafanaClient) listFolders() ([]gfFolder, error) {
	var folders []gfFolder
	err := c.do("GET", "/api/folders?limit=1000", nil, &folders)
	return folders, err
}
