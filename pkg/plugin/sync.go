package plugin

import (
	"fmt"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
)

// teamNameForGroup derives a stable Grafana team name from an LDAP group DN
// using the group's CN (the first CN= RDN). Keying the team on the group —
// rather than the folder — lets several groups grant different permissions on
// the same folder, each backed by its own team.
func teamNameForGroup(groupDN string) string {
	cn := strings.TrimSpace(groupDN)
	for _, part := range strings.Split(groupDN, ",") {
		p := strings.TrimSpace(part)
		if len(p) > 3 && strings.EqualFold(p[:3], "cn=") {
			cn = p[3:]
			break
		}
	}
	return "ldapsync-" + cn
}

// SyncResult reports what happened for one mapping, for display in the UI
// and in backend logs.
type SyncResult struct {
	GroupDN string   `json:"groupDN"`
	Folder  string   `json:"folder"`
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
	Errors  []string `json:"errors"`
}

// runSync walks every configured mapping and reconciles:
//  1. who is in the AD group right now
//  2. who is in the corresponding Grafana team right now
//  3. adds/removes team members to match, then (re)applies the folder
//     permission for that team.
//
// A failure on one mapping does not stop the others — each mapping's errors
// are collected into its own SyncResult.
func runSync(settings AppSettings, secrets SecureSettings) []SyncResult {
	gf := newGrafanaClient(settings.Grafana.BaseURL, secrets.GrafanaServiceToken)
	results := make([]SyncResult, 0, len(settings.Mappings))

	// Resolve the effective LDAP config once per run — this reads Grafana's
	// ldap.toml when UseToml is enabled, so a refreshed ldap.toml secret is
	// picked up on the next sync without restarting the plugin.
	ldapCfg, bindPassword, ldapErr := resolveLDAP(settings, secrets)

	// Fetch the org's users once and index them by login (and email) so each
	// mapping resolves its members in-memory — no per-user API call, and it
	// only needs Org Admin rights.
	loginToID := map[string]int64{}
	orgUsers, usersErr := gf.listOrgUsers()
	for _, u := range orgUsers {
		if u.Login != "" {
			loginToID[strings.ToLower(u.Login)] = u.UserID
		}
		if u.Email != "" {
			loginToID[strings.ToLower(u.Email)] = u.UserID
		}
	}

	for _, m := range settings.Mappings {
		res := SyncResult{GroupDN: m.GroupDN, Folder: m.FolderTitle}

		if ldapErr != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("ldap config: %v", ldapErr))
			results = append(results, res)
			continue
		}

		members, err := fetchGroupMembers(ldapCfg, m.GroupDN, bindPassword)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("ldap: %v", err))
			results = append(results, res)
			continue
		}

		// One Grafana team per LDAP group (keyed by the group's CN), so several
		// groups can grant different permissions on the same folder without
		// colliding on a shared team. getOrCreateTeam is idempotent — it finds
		// the existing team by name on later syncs.
		teamName := teamNameForGroup(m.GroupDN)
		teamID, err := gf.getOrCreateTeam(teamName)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("team: %v", err))
			results = append(results, res)
			continue
		}

		if usersErr != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("org users: %v", usersErr))
			results = append(results, res)
			continue
		}

		// Resolve each group member to a Grafana user ID via the prebuilt index,
		// matching on login OR email (so it works whether Grafana's login is the
		// AD login attribute or something else, e.g. cn). Users who've never
		// logged into Grafana yet aren't in the org and are silently skipped —
		// nothing to add until their account exists (created on first login).
		wantUserIDs := map[int64]string{}
		for _, mem := range members {
			uid, ok := int64(0), false
			if mem.Login != "" {
				uid, ok = loginToID[strings.ToLower(mem.Login)]
			}
			if !ok && mem.Email != "" {
				uid, ok = loginToID[strings.ToLower(mem.Email)]
			}
			if ok {
				label := mem.Login
				if label == "" {
					label = mem.Email
				}
				wantUserIDs[uid] = label
			}
		}

		current, err := gf.getTeamMembers(teamID)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("members: %v", err))
			results = append(results, res)
			continue
		}
		currentIDs := map[int64]bool{}
		for _, c := range current {
			currentIDs[c.UserID] = true
		}

		for uid, login := range wantUserIDs {
			if currentIDs[uid] {
				continue
			}
			if err := gf.addTeamMember(teamID, uid); err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("add %s: %v", login, err))
				continue
			}
			res.Added = append(res.Added, login)
		}
		for _, c := range current {
			if _, ok := wantUserIDs[c.UserID]; ok {
				continue
			}
			if err := gf.removeTeamMember(teamID, c.UserID); err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("remove %s: %v", c.Login, err))
				continue
			}
			res.Removed = append(res.Removed, c.Login)
		}

		if err := gf.setFolderTeamPermission(m.FolderUID, teamID, m.Permission); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("folder perm: %v", err))
		}

		results = append(results, res)
	}

	log.DefaultLogger.Info("ldap folder sync complete", "mappings", len(settings.Mappings))
	return results
}
