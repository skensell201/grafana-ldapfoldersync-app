# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/) and the project uses
[Semantic Versioning](https://semver.org/).

## 1.4.0

- Match group members to Grafana users by **login or email**, and resolve the
  login attribute from `ldap.toml` `attributes.username` (plus `attributes.email`).
  Fixes users being skipped when Grafana's login isn't the AD `sAMAccountName`
  (e.g. when `username = "cn"`).
- Manual config gains a **User email attribute** field (default `mail`).

## 1.3.0

- One Grafana team **per group** (`ldapsync-<group CN>`) instead of per folder,
  so several groups can grant different permissions on the same folder without
  colliding.

## 1.2.0

- Resolve users via the org‑scoped `/api/org/users` endpoint (needs only Org
  Admin) instead of `/api/users/lookup` (which required a Grafana server admin
  and returned 403 for an Org Admin token).

## 1.1.0

- Optionally read LDAP connection settings from Grafana's own `ldap.toml`
  (`Use Grafana's ldap.toml`), so the connection isn't configured twice.

## 1.0.0

- Initial release: map AD/LDAP groups to Grafana folder permissions via
  same‑named teams, periodic + on‑demand sync, nested‑group support, secrets
  via `secureJsonData`.
