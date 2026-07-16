package plugin

// LDAPSettings holds the connection details for the domain controller / LDAP
// server. Only non-secret fields live here — the bind password is stored in
// Grafana's encrypted secureJsonData and passed in separately as SecureSettings.
type LDAPSettings struct {
	Host          string `json:"ldapHost"`
	Port          int    `json:"ldapPort"`
	UseTLS        bool   `json:"ldapUseTLS"`
	BindDN        string `json:"ldapBindDN"`
	BaseDN        string `json:"ldapBaseDN"`
	UserLoginAttr string `json:"ldapUserLoginAttr"` // attribute Grafana stores as the login (e.g. "cn", "sAMAccountName", "uid")
	EmailAttr     string `json:"ldapEmailAttr"`     // attribute holding the user's email (e.g. "mail"); used as a fallback match
	NestedGroups  bool   `json:"ldapNestedGroups"`  // true = AD LDAP_MATCHING_RULE_IN_CHAIN query

	// UseToml makes the backend read the connection details (host, port, TLS,
	// bind DN, bind password, base DN) from Grafana's own ldap.toml instead of
	// the fields above — a single source of truth for installs that already
	// configure LDAP auth via ldap.toml. NestedGroups (and UserLoginAttr as a
	// fallback) still come from the plugin settings, since ldap.toml can't
	// express nested-group resolution.
	UseToml  bool   `json:"ldapUseToml"`
	TomlPath string `json:"ldapTomlPath"` // defaults to /etc/grafana/ldap.toml
}

// GrafanaAPISettings tells the backend how to call back into Grafana's own
// HTTP API (team + folder-permission management). A Grafana service account
// token with Admin rights is required — supplied via SecureSettings.
type GrafanaAPISettings struct {
	BaseURL string `json:"grafanaBaseURL"` // e.g. http://localhost:3000
}

// FolderMapping is one row of "this AD group manages this folder at this level".
type FolderMapping struct {
	ID          string `json:"id"`
	GroupDN     string `json:"groupDN"`
	FolderUID   string `json:"folderUID"`
	FolderTitle string `json:"folderTitle"`
	Permission  string `json:"permission"` // "View" | "Edit" | "Admin"
	TeamID      int64  `json:"teamID"`     // 0 until the team has been created once
	TeamName    string `json:"teamName"`
}

// AppSettings is the full non-secret plugin configuration, stored by Grafana
// as jsonData on the plugin instance.
type AppSettings struct {
	LDAP                LDAPSettings       `json:"ldap"`
	Grafana             GrafanaAPISettings `json:"grafanaAPI"`
	Mappings            []FolderMapping    `json:"mappings"`
	SyncIntervalMinutes int                `json:"syncIntervalMinutes"`
}

// SecureSettings is decrypted secureJsonData — never logged, never returned
// to the frontend.
type SecureSettings struct {
	LDAPBindPassword    string
	GrafanaServiceToken string
}

var PermissionLevels = map[string]int{"View": 1, "Edit": 2, "Admin": 4}
