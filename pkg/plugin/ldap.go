package plugin

import (
	"crypto/tls"
	"fmt"

	"github.com/go-ldap/ldap/v3"
)

// memberIdentity is how one group member is identified against Grafana's users.
// Grafana stores a login (the attributes.username value) and an email; matching
// on either makes the sync robust to whichever attribute an install maps to the
// Grafana login.
type memberIdentity struct {
	Login string
	Email string
}

// fetchGroupMembers binds to the domain controller and returns the login +
// email of every user in groupDN.
//
// Two strategies are supported, chosen by cfg.NestedGroups:
//
//   - Active Directory, nested groups resolved server-side via the
//     LDAP_MATCHING_RULE_IN_CHAIN OID (1.2.840.113556.1.4.1941). One query,
//     no manual recursion, works regardless of group nesting depth.
//   - Plain LDAP (OpenLDAP, or AD without nesting): read the group entry's
//     `member`/`memberUid` attribute directly. Nested groups are NOT expanded.
func fetchGroupMembers(cfg LDAPSettings, groupDN, bindPassword string) ([]memberIdentity, error) {
	conn, err := dialLDAP(cfg)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	if err := conn.Bind(cfg.BindDN, bindPassword); err != nil {
		return nil, fmt.Errorf("ldap bind as %q: %w", cfg.BindDN, err)
	}

	loginAttr := cfg.UserLoginAttr
	if loginAttr == "" {
		loginAttr = "sAMAccountName"
	}
	emailAttr := cfg.EmailAttr
	if emailAttr == "" {
		emailAttr = "mail"
	}

	if cfg.NestedGroups {
		return searchByMatchingRule(conn, cfg, groupDN, loginAttr, emailAttr)
	}
	return searchDirectMembers(conn, cfg, groupDN, loginAttr, emailAttr)
}

func dialLDAP(cfg LDAPSettings) (*ldap.Conn, error) {
	scheme := "ldap"
	if cfg.UseTLS {
		scheme = "ldaps"
	}
	url := fmt.Sprintf("%s://%s:%d", scheme, cfg.Host, cfg.Port)
	conn, err := ldap.DialURL(url, ldap.DialWithTLSConfig(&tls.Config{ServerName: cfg.Host}))
	if err != nil {
		return nil, fmt.Errorf("ldap connect to %s: %w", url, err)
	}
	return conn, nil
}

// searchByMatchingRule resolves nested AD group membership in one query.
func searchByMatchingRule(conn *ldap.Conn, cfg LDAPSettings, groupDN, loginAttr, emailAttr string) ([]memberIdentity, error) {
	filter := fmt.Sprintf(
		"(&(objectCategory=person)(objectClass=user)(memberOf:1.2.840.113556.1.4.1941:=%s))",
		ldap.EscapeFilter(groupDN),
	)
	return pagedSearch(conn, cfg.BaseDN, filter, loginAttr, emailAttr)
}

// searchDirectMembers reads the `member` attribute off the group entry itself
// and, for each member DN, fetches that user's login + email attributes. No
// recursion into nested groups.
func searchDirectMembers(conn *ldap.Conn, cfg LDAPSettings, groupDN, loginAttr, emailAttr string) ([]memberIdentity, error) {
	req := ldap.NewSearchRequest(
		groupDN, ldap.ScopeBaseObject, ldap.NeverDerefAliases, 0, 0, false,
		"(objectClass=*)", []string{"member", "memberUid"}, nil,
	)
	res, err := conn.Search(req)
	if err != nil {
		return nil, fmt.Errorf("ldap search group %q: %w", groupDN, err)
	}
	if len(res.Entries) == 0 {
		return nil, fmt.Errorf("group %q not found", groupDN)
	}

	var members []memberIdentity
	entry := res.Entries[0]

	// memberUid (posixGroup style) already contains the login directly.
	for _, uid := range entry.GetAttributeValues("memberUid") {
		members = append(members, memberIdentity{Login: uid})
	}

	// member (groupOfNames / AD-without-nesting style) contains member DNs
	// that must be resolved to login + email attributes individually.
	attrs := []string{loginAttr, emailAttr}
	for _, memberDN := range entry.GetAttributeValues("member") {
		userReq := ldap.NewSearchRequest(
			memberDN, ldap.ScopeBaseObject, ldap.NeverDerefAliases, 0, 0, false,
			"(objectClass=*)", attrs, nil,
		)
		userRes, err := conn.Search(userReq)
		if err != nil || len(userRes.Entries) == 0 {
			continue // stale/broken member reference — skip rather than fail the whole sync
		}
		id := memberIdentity{
			Login: userRes.Entries[0].GetAttributeValue(loginAttr),
			Email: userRes.Entries[0].GetAttributeValue(emailAttr),
		}
		if id.Login != "" || id.Email != "" {
			members = append(members, id)
		}
	}
	return members, nil
}

// pagedSearch handles AD's default 1000-result page-size cap transparently,
// pulling both the login and email attributes for each entry.
func pagedSearch(conn *ldap.Conn, baseDN, filter, loginAttr, emailAttr string) ([]memberIdentity, error) {
	var members []memberIdentity
	paging := ldap.NewControlPaging(1000)

	for {
		req := ldap.NewSearchRequest(
			baseDN, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, 0, false,
			filter, []string{loginAttr, emailAttr}, []ldap.Control{paging},
		)
		res, err := conn.Search(req)
		if err != nil {
			return nil, fmt.Errorf("ldap search: %w", err)
		}
		for _, entry := range res.Entries {
			id := memberIdentity{
				Login: entry.GetAttributeValue(loginAttr),
				Email: entry.GetAttributeValue(emailAttr),
			}
			if id.Login != "" || id.Email != "" {
				members = append(members, id)
			}
		}

		next := ldap.FindControl(res.Controls, ldap.ControlTypePaging)
		pagingControl, ok := next.(*ldap.ControlPaging)
		if !ok || len(pagingControl.Cookie) == 0 {
			break
		}
		paging.SetCookie(pagingControl.Cookie)
	}
	return members, nil
}
