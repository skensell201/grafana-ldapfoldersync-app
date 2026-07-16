# Release policy

This project uses [Semantic Versioning](https://semver.org/): `MAJOR.MINOR.PATCH`.

- **MAJOR** — incompatible changes to settings/behaviour that require operator action.
- **MINOR** — backwards‑compatible features (e.g. a new matching option).
- **PATCH** — backwards‑compatible bug fixes.

The single source of truth for the version is the `version` field in
[`package.json`](package.json). The build injects it into `plugin.json` (`%VERSION%`),
so **do not** hard‑code a version in `plugin.json`.

## Branching

- `main` is always releasable. CI (build + `go vet` + `go test` + frontend build)
  must be green before merging.
- Feature work happens on short‑lived branches and lands via pull request.

## Cutting a release

1. Update `version` in `package.json` and add a section to [`CHANGELOG.md`](CHANGELOG.md).
2. Merge to `main` and make sure CI is green.
3. Tag the commit and push the tag:

   ```bash
   git tag v1.2.3
   git push origin v1.2.3
   ```

4. The **Release** workflow (`.github/workflows/release.yml`) then:
   - builds the backend for linux/darwin/windows (amd64 + arm64) and the frontend,
   - packages `iksoftware-ldapfoldersync-app-<version>.zip`
     (top‑level folder = the plugin id),
   - creates/updates the GitHub Release for the tag and attaches the archive.

Tags **must** match the `version` in `package.json` (`vX.Y.Z` ↔ `X.Y.Z`).

## Signing

Releases are **unsigned**. Operators enable the plugin with
`allow_loading_unsigned_plugins = iksoftware-ldapfoldersync-app` (see the README).
If you later publish to the Grafana catalog, add signing with
[`@grafana/sign-plugin`](https://github.com/grafana/plugin-tools) as an extra step.

## Supported versions

The latest minor release receives fixes. Older lines are best‑effort.
Grafana compatibility is declared in `plugin.json` (`grafanaDependency`).
