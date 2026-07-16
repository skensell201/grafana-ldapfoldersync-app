package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTeamNameForGroup(t *testing.T) {
	cases := map[string]string{
		"CN=grafana-admins,OU=Groups,OU=SecurityGroups,DC=example,DC=com": "ldapsync-grafana-admins",
		"cn=devops,ou=Groups,dc=example,dc=com":                           "ldapsync-devops",
		"CN=team space,OU=x,DC=example,DC=com":                            "ldapsync-team space",
		"noCnHere":                                                        "ldapsync-noCnHere",
	}
	for dn, want := range cases {
		if got := teamNameForGroup(dn); got != want {
			t.Errorf("teamNameForGroup(%q) = %q, want %q", dn, got, want)
		}
	}
}

func TestLoadLDAPFromToml(t *testing.T) {
	content := `
[[servers]]
host = "dc01.example.com"
port = 389
use_ssl = false
bind_dn = "CN=svc-grafana,OU=ServiceAccounts,DC=example,DC=com"
bind_password = "secret"
search_filter = "(sAMAccountName=%s)"
search_base_dns = ["dc=example,dc=com"]

[servers.attributes]
name = "givenName"
surname = "sn"
username = "cn"
member_of = "memberOf"
email = "mail"
`
	dir := t.TempDir()
	path := filepath.Join(dir, "ldap.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, pw, err := loadLDAPFromToml(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host != "dc01.example.com" || cfg.Port != 389 || cfg.UseTLS {
		t.Errorf("connection: %+v", cfg)
	}
	if cfg.BaseDN != "dc=example,dc=com" {
		t.Errorf("baseDN = %q", cfg.BaseDN)
	}
	if cfg.UserLoginAttr != "cn" { // attributes.username wins over search_filter
		t.Errorf("UserLoginAttr = %q, want cn", cfg.UserLoginAttr)
	}
	if cfg.EmailAttr != "mail" {
		t.Errorf("EmailAttr = %q, want mail", cfg.EmailAttr)
	}
	if pw != "secret" {
		t.Errorf("password = %q", pw)
	}
}
