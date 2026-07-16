package plugin

import (
	"fmt"
	"os"
	"regexp"

	"github.com/BurntSushi/toml"
)

const defaultLDAPTomlPath = "/etc/grafana/ldap.toml"

// ldapTomlConfig mirrors the subset of Grafana's ldap.toml that this plugin
// needs. Grafana supports multiple [[servers]] blocks; we use the first one.
type ldapTomlConfig struct {
	Servers []ldapTomlServer `toml:"servers"`
}

type ldapTomlServer struct {
	Host          string             `toml:"host"`
	Port          int                `toml:"port"`
	UseSSL        bool               `toml:"use_ssl"`
	StartTLS      bool               `toml:"start_tls"`
	BindDN        string             `toml:"bind_dn"`
	BindPassword  string             `toml:"bind_password"`
	SearchFilter  string             `toml:"search_filter"`
	SearchBaseDNs []string           `toml:"search_base_dns"`
	Attributes    ldapTomlAttributes `toml:"attributes"`
}

// ldapTomlAttributes mirrors [servers.attributes] — it tells us which LDAP
// attribute Grafana uses as the login (username) and which holds the email, so
// this plugin resolves group members to the exact same identifiers Grafana
// stores on its user accounts.
type ldapTomlAttributes struct {
	Username string `toml:"username"`
	Email    string `toml:"email"`
}

// loginAttrRe pulls the login attribute out of a Grafana search_filter such as
// "(sAMAccountName=%s)" or "(&(objectClass=user)(uid=%s))" -> "sAMAccountName"/"uid".
var loginAttrRe = regexp.MustCompile(`([A-Za-z][\w-]*)\s*=\s*%s`)

// loadLDAPFromToml reads Grafana's ldap.toml and returns connection settings
// plus the bind password from its first [[servers]] entry. NestedGroups is not
// expressed in ldap.toml, so it is left zero for the caller to fill in.
func loadLDAPFromToml(path string) (LDAPSettings, string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return LDAPSettings{}, "", fmt.Errorf("read ldap.toml %q: %w", path, err)
	}
	var cfg ldapTomlConfig
	if err := toml.Unmarshal(b, &cfg); err != nil {
		return LDAPSettings{}, "", fmt.Errorf("parse ldap.toml %q: %w", path, err)
	}
	if len(cfg.Servers) == 0 {
		return LDAPSettings{}, "", fmt.Errorf("ldap.toml %q has no [[servers]] entry", path)
	}
	s := cfg.Servers[0]

	out := LDAPSettings{
		Host:      s.Host,
		Port:      s.Port,
		UseTLS:    s.UseSSL,
		BindDN:    s.BindDN,
		EmailAttr: s.Attributes.Email,
	}
	if len(s.SearchBaseDNs) > 0 {
		out.BaseDN = s.SearchBaseDNs[0]
	}
	// Grafana's login is [servers.attributes].username; prefer it so member
	// resolution matches the stored login exactly. Fall back to the attribute
	// used in search_filter (what users type at login) if username is unset.
	if s.Attributes.Username != "" {
		out.UserLoginAttr = s.Attributes.Username
	} else if m := loginAttrRe.FindStringSubmatch(s.SearchFilter); len(m) == 2 {
		out.UserLoginAttr = m[1]
	}
	return out, s.BindPassword, nil
}

// resolveLDAP returns the effective LDAP settings and bind password. When
// settings.LDAP.UseToml is set, connection details and the bind password come
// from Grafana's ldap.toml; nested-group resolution (and the login attribute,
// if ldap.toml's search_filter didn't reveal one) still come from the plugin's
// own settings.
func resolveLDAP(settings AppSettings, secrets SecureSettings) (LDAPSettings, string, error) {
	cfg := settings.LDAP
	password := secrets.LDAPBindPassword

	if !cfg.UseToml {
		return cfg, password, nil
	}

	path := cfg.TomlPath
	if path == "" {
		path = defaultLDAPTomlPath
	}
	tomlCfg, tomlPassword, err := loadLDAPFromToml(path)
	if err != nil {
		return cfg, password, err
	}

	cfg.Host = tomlCfg.Host
	cfg.Port = tomlCfg.Port
	cfg.UseTLS = tomlCfg.UseTLS
	cfg.BindDN = tomlCfg.BindDN
	cfg.BaseDN = tomlCfg.BaseDN
	if tomlCfg.UserLoginAttr != "" {
		cfg.UserLoginAttr = tomlCfg.UserLoginAttr
	}
	if tomlCfg.EmailAttr != "" {
		cfg.EmailAttr = tomlCfg.EmailAttr
	}
	// cfg.NestedGroups and cfg.UserLoginAttr (fallback) are preserved from the
	// plugin's own settings.
	return cfg, tomlPassword, nil
}
