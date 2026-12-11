# chocolatey-site-action

Generate a searchable, static Chocolatey nuspec recipe catalogue with Go templates. Stable package pages and individual version pages, native metadata, source and recipe links, install/update/remove commands, JSON and sitemap. No external search service. This is not a package server.

## GitHub Actions

Check out your package collection, then invoke the action on Ubuntu:

~~~yaml
- uses: actions/checkout@v7
  with:
    persist-credentials: false
- uses: arran4/chocolatey-site-action@v0.1.1
- uses: actions/upload-pages-artifact@v5
  with:
    path: public
~~~

Use `actions/deploy-pages` in a separate job with Pages and ID-token write permissions, restricted to the default branch. For pull requests, use `actions/upload-artifact` for previews. Set Pages source to GitHub Actions. The action itself does not deploy.

Inputs: `source` (default .), `output` (empty workspace directory, default public), `repository`, `ref`, `base-url`, `title`. Source links default to the caller's commit. Override base-url for custom domains. Use a new output directory each run.

Chocolatey reads namespaced nuspec XML and displays literal URL/checksum assignments from chocolateyInstall.ps1 without executing it. Dynamic PowerShell values are not inferred. Checksums and file metadata are declared recipe data, not claims of independently verified installed contents. Only versions present in the checkout are listed; Git history is not reconstructed. The README remains the authoritative getting-started documentation.

## Development

Run `go test ./...`. CI generates a preview against the corresponding arran4 package collection. The initial compatibility release is v0.1.1. Subsequent releases use an explicit version via the CI/CD workflow's release mode or a version tag; validation must pass before publication. The Go entry point is an internal action helper, not a separate public CLI.
