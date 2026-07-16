<div align="center">
  <img src="img/logo.svg" width="96" height="96" alt="LDAP Folder Sync logo" />
  <h1>LDAP Folder Sync</h1>
  <p><strong>Map Active Directory / LDAP groups to Grafana folder permissions — an OSS‑friendly alternative to Enterprise Team Sync.</strong></p>
  <p>
    <img alt="version" src="https://img.shields.io/badge/version-1.4.0-blue" />
    <img alt="grafana" src="https://img.shields.io/badge/Grafana-%3E%3D10.0-orange" />
    <img alt="license" src="https://img.shields.io/badge/license-Apache--2.0-green" />
  </p>
</div>

---

Grafana OSS has no **Team Sync** (that feature is Enterprise‑only). This app plugin
brings the same idea to open‑source Grafana: an admin maps a domain group to a
folder and a permission level, and the plugin keeps everything in sync.

```
AD / LDAP group ──search──▶ members ──match──▶ Grafana users
                                                    │
                                                    ▼
                                      Grafana Team membership (add / remove)
                                                    │
                                                    ▼
                                      Folder permission granted to that Team
```

Everything runs inside a single organization — no org splitting required.

## Features

- 🔄 **Automatic sync** on a configurable interval, plus an on‑demand **Sync now** button.
- 🗂️ **Per‑group teams** — several groups can grant *different* permissions (View / Edit / Admin) on the *same* folder.
- 🧩 **Reads your existing `ldap.toml`** (optional) so you don't duplicate LDAP connection settings.
- 🪆 **Nested AD groups** resolved server‑side via `LDAP_MATCHING_RULE_IN_CHAIN`, or direct `member`/`memberUid` for flat / OpenLDAP groups.
- 🧑‍🤝‍🧑 **Login *or* email matching**, so it works regardless of which attribute Grafana stores as the user login.
- 🔐 Secrets (bind password, service‑account token) stored in Grafana's encrypted `secureJsonData` — never logged, never returned to the frontend.
- 🏢 Only needs an **Org Admin** service‑account token (no Grafana server‑admin required).

## How it works

1. You define **mappings**: *group DN → folder → permission*.
2. For each mapping the backend resolves the group's members from LDAP.
3. It matches those members against existing Grafana users (by login or email).
4. It reconciles a dedicated Grafana **Team** (`ldapsync-<group CN>`) to exactly those users.
5. It grants that team the chosen **permission** on the folder.

> Users are only added if they already have a Grafana account. Accounts are created
> on first LDAP login — a user appears in their team on the next sync after they log in.

## Requirements

- Grafana **≥ 10.0** (OSS or Enterprise).
- A reachable AD / LDAP server and a bind account that can read group membership.
- A Grafana **service‑account token** with the **Admin** role (manage teams, manage folder permissions, read org users).

## Quick start (local dev)

```bash
npm install
npm run build                 # frontend  -> dist/module.js
mage -v build:linux           # backend    -> dist/gpx_ldapfoldersync_linux_amd64
                              # (build:linuxARM64 / build:darwin / build:windows as needed)
docker compose up             # Grafana with the plugin mounted, http://localhost:3000
```

Then open **More apps → LDAP Folder Sync**, and configure it under
**Administration → Plugins → LDAP Folder Sync → Configuration**.

## Installing into a Grafana deployment

The plugin is **unsigned**, so allow it explicitly:

```ini
[plugins]
allow_loading_unsigned_plugins = iksoftware-ldapfoldersync-app
```

Then deliver the built plugin using any of these (pick one):

| Method | How |
| --- | --- |
| **Pre‑built archive** | Download `iksoftware-ldapfoldersync-app-<version>.zip` from [Releases](../../releases) and unzip it into your Grafana `plugins` directory. |
| **`GF_INSTALL_PLUGINS`** | `iksoftware-ldapfoldersync-app@<version>@<url-to-zip>` (the modern `id@version@url` form). |
| **Init container** | Download + unzip the archive into a volume mounted at `/var/lib/grafana/plugins`. |
| **Custom image** | `COPY` the unzipped plugin into `/var/lib/grafana/plugins/iksoftware-ldapfoldersync-app`. |

### Helm (grafana / kube‑prometheus‑stack) sketch

```yaml
grafana:
  grafana.ini:
    plugins:
      allow_loading_unsigned_plugins: iksoftware-ldapfoldersync-app
  # e.g. install from a hosted archive (id@version@url):
  plugins:
    - "iksoftware-ldapfoldersync-app@1.4.0@https://example.com/plugins/iksoftware-ldapfoldersync-app-1.4.0.zip"
```

## Configuration

Open the plugin's **Configuration** page.

**LDAP connection** — two ways:

- **Use Grafana's `ldap.toml`** (recommended): toggle it on and point to the file
  (default `/etc/grafana/ldap.toml`). Host, port, TLS, bind DN, bind password,
  base DN, the login attribute (`attributes.username`) and email attribute
  (`attributes.email`) are all read from it. One source of truth.
- **Manual**: enter host / port / TLS / bind DN / bind password / base DN /
  login attribute / email attribute yourself.

Plus:

- **Resolve nested groups** — on for AD nested groups, off for flat / OpenLDAP.
- **Grafana base URL** — how the backend reaches Grafana's API (in‑cluster, use the
  service URL, e.g. `http://my-grafana`, to avoid ingress / TLS round‑trips).
- **Service account token** — an Org **Admin** token (see below).

### Creating the service‑account token

*Administration → Users and access → Service accounts → Add service account* →
role **Admin** → **Add service account token** → copy the `glsa_…` value into the
**Service account token** field.

## Usage

On **More apps → LDAP Folder Sync**:

1. Pick a **Folder**, enter the **Group DN**, choose a **Permission**, click **Add**.
2. **Save mappings**.
3. **Sync now** and review the result (Added / Removed / Errors per mapping).

Repeat for as many group → folder rules as you need. The background ticker then
keeps them in sync automatically.

> ⚠️ The sync **removes** team members who are no longer in the group. Start with
> one mapping, verify **Sync now** does the right thing, then rely on the ticker.

## Building from source

```bash
go mod tidy
go test ./...                 # unit tests
go vet ./...
mage -v build:linux           # or build:linuxARM64 / build:darwin / build:windows / buildAll
npm ci
npm run build
```

Package a release archive (top‑level folder must equal the plugin id):

```bash
mkdir -p iksoftware-ldapfoldersync-app && cp -r dist/* iksoftware-ldapfoldersync-app/
zip -r iksoftware-ldapfoldersync-app-<version>.zip iksoftware-ldapfoldersync-app
```

## Releasing

See [RELEASING.md](RELEASING.md) for the versioning and release process. In short:
bump the version, tag `vX.Y.Z`, and CI builds and attaches the archive to a GitHub Release.

## License

[Apache‑2.0](LICENSE)
