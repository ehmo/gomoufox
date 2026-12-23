# Changelog

## v0.1.35

- Migrate `playwright-go` from `github.com/playwright-community/playwright-go`
  v0.5700.1 to `github.com/mxschmitt/playwright-go` v0.6201.1, removing the
  EOL `github.com/go-jose/go-jose/v3` transitive dependency and resolving
  `GO-2026-6812` and `GO-2026-6813`.
- Upgrade the pinned browser stack together to Playwright 1.62.1 (Node.js
  24.19.0), Camoucat (formerly Camoufox) browser `v159.0-beta.52`, and
  legacy Python sidecar `camoufox==0.5.11` (`camoucat==0.5.12`) with
  `playwright==1.62.0` on Python 3.12 through 3.14. Note that Camoucat v159
  removed browser-side humanization; `WithHumanize` / `--humanize` remains
  accepted for compatibility without browser-side cursor motion.
- Update the node-direct launch server for Playwright 1.62.1's `coreBundle`
  layout and connection-scoped active progress tracking.
- Relaunch the shared MCP browser and rebuild sessions whose underlying
  browser process died instead of failing subsequent tool calls with
  `browser_start_failed` until server restart, while clearing stale URL
  provenance and refusing silent rebuilds on `session_save` or active HAR
  captures.
- Wrap Playwright driver version mismatch errors as `ErrVersionMismatch` with
  actionable `go.mod` pinning guidance.
- Build with Go 1.26.12 and `golang.org/x/net` v0.64.0 to fix `GO-2026-7049`,
  `GO-2026-7051`, and `GO-2026-7052`.
- Refresh the hash-locked Python dependencies and Go/Python benchmark evidence.

## v0.1.34

- Keep realpass memory and CPU caps when a blocked or failed outcome is allowed.
- Refresh the hash-locked Python dependencies, including PyYAML 6.0.4, so
  Python 3.15 can install the legacy sidecar used by interactive `open`.
- Limit interpreter discovery to Python 3.12 through 3.15, add versioned
  fallbacks and report the supported range when no interpreter is available.
- Build with Go 1.26.11 to fix `GO-2026-6859` in the standard HTTP library.

## v0.1.33

- Collect older completed request and response dispatchers in node-direct
  before their retained metadata exhausts the sidecar heap. The new collector
  targets 512 completed requests and preserves in-flight requests, active
  protocol operations and objects under construction, subject to upstream
  dispatcher limits. The 64 MiB old-space limit is unchanged.
- Add a 41-cycle network-heavy MCP regression that reproduced the OOM before
  the change and passes in headless and headful mode afterward.
- Refresh the full and alternating 100-site Go/Python benchmark evidence.

The authenticated Amazon workflow completed 41 pages without OOM after the
change. Pointer stalls still required keyboard controls, and retained object
counts still grew. Those limitations remain under investigation.

## v0.1.32

- Dispose remote element handles after MCP selector and text waits so repeated
  waits do not retain them for the life of the page. Hidden and detached
  selector waits return no handle.
- Preserve bounded runtime crash diagnostics and classify unexpected Node
  heap-exhaustion exits without printing raw stderr at the default log level.
- Open daemon input files relative to the session directory with symlink and
  descriptor checks, and confine fetch profiles to the profile directory.
- Reject daemon requests that combine `--cookies-file` with `--profile`.
- Bound session snapshots by a five-second deadline and stop periodic retries
  after a snapshot times out, without closing the interactive page.
- Return context cancellation from new-page retries.
- Build with Go 1.26.10 and `golang.org/x/net` v0.62.0 to fix reachable
  certificate-trust and HTML parsing vulnerabilities found by the release gate.
- Refresh the hash-locked Python dependencies and Go/Python benchmark evidence.

The 41-cycle synthetic MCP regression passes with no extra retained element
handles. The original authenticated heap-exhaustion workflow has not
been rerun; this release does not establish that its OOM is fixed.

## v0.1.31

- Republish the v0.1.30 changes. The v0.1.30 public release stopped at its
  container smoke test because example.com no longer shows "Example Domain"
  in its page body. The release smoke tests now check the page title from
  `get --json`.

## v0.1.30

- Report `open` readiness right after navigation: print the final URL, or a
  JSON `window_ready` event. With `--json`, the exit line is now a `closed`
  event.
- Keep `open` and `record` session state when the browser quits first. They
  snapshot cookies and current-origin localStorage while the window is open and
  save the last snapshot when the storage export fails.
- Retry page creation for up to 5 seconds when the browser reports
  `window is null`.
- Accept `--cookies-file` on `screenshot` and `eval`, as the skill text already
  documented. The daemon confines `cookies_file` to its session directory for
  `get`, `screenshot` and `eval`.
- Confine daemon `screenshot --out` and `eval --script-file` to the session
  directory and daemon `--profile` to its `profiles` subdirectory. Daemon file
  flags can no longer read or write profile data, and a symlinked `profiles`
  directory is rejected. Daemon screenshots report a relative output path.
- Keep HTTP MCP browser sessions alive after the request that created them.
  Only startup cancellation and session close now end the browser.
- Warn when `open --profile` sets session cookies without `--save-session`,
  because Firefox drops session cookies on restart.
- Refresh the hash-locked Python dependencies.
- Build with Go 1.26.9 and `golang.org/x/net` v0.60.0 to fix ten reachable
  standard-library vulnerabilities found by the release gate.

## v0.1.29

- Keep explicit viewport sizes when applying generated fingerprints and report
  the dimensions and rendering assumptions used for captures.
- Report structured browser errors, form-batch progress, navigation state and
  recovery steps. Bound readiness, capture and evaluation by the remaining
  operation deadline.
- Support complete bounded binary downloads, file-backed request bodies and
  multipart uploads. Confine daemon fetch input and output files to the session
  directory, including symlink checks and explicit overwrite handling.
- Bind main-world evaluation arguments and await asynchronous results.
- Preserve visible login sessions, profile ownership and storage flushing
  through export and cleanup. Report session capacity and acquire only matching
  sessions.
- Improve reader extraction and block boundaries, report extraction sources
  and keep capped text valid UTF-8.
- Publish typed CLI flag discovery, effective MCP capabilities and validated
  setup recipes. Check generated flag references and skill recipes against the
  live command contract.
- Inspect runtime caches without provisioning, report executable identity and
  provide scoped repair commands. Stage and verify replacement runtimes and
  Python environments before replacing the active installation.
- Stream browser manifest hashing to reduce peak memory during cache repair.
  Measure complete benchmark process trees at a fixed sampling period and
  refresh the full and alternating 100-site benchmark evidence. The separate
  0.95 RSS and CPU promotion thresholds remain unmet.
- Refresh the hash-locked Python dependencies and retain the CLI binary-size
  budget.
- Align the release shared-block baseline with repeated Fastly and Uniqlo
  Go/Python results.

## v0.1.28

- Let agent skills discover the live gomoufox contract through MCP when the
  MCP server is registered but the CLI is absent from the agent shell.
- Detect stale installed skill files: dry runs report `needs_force`, exact
  matches stay unchanged, and apply runs fail before writing any files unless
  `--force` permits the update.
- Add capped `gomoufox eval --arg-file` input so JSON arguments can stay out of
  process argument lists. Daemon requests receive the JSON value, not the
  client file path.
- Refresh the hash-locked Python dependencies used by the legacy sidecar
  release gate.

## v0.1.27

- Require exact 100% Go statement coverage in private and public fast and
  release gates, including platform-specific branches exercised on Linux and
  macOS.
- Allow `ebay` and `ap-news` to remain shared blocked outcomes in release
  parity checks while keeping runtime mismatches and failed targets blocking.
- Give built-binary CLI integration tests a separate cold-build timeout so a
  slow hosted runner does not consume the MCP interaction timeout.

## v0.1.24

- Add `--allow-localhost` to browser CLI commands so explicit localhost and
  loopback HTTP(S) targets reach the browser filtering proxy, while broader
  private networks and metadata endpoints stay blocked.
- Remove the ineffective `--allow-private-ips` CLI flag and return marked
  filtering-proxy blocks as exit 8 errors instead of successful page content.

## v0.1.23

- Build with Go 1.26.6 to fix five reachable standard-library
  vulnerabilities found by the public release gate.

## v0.1.22

- Recognize the upstream `camoufox-bin` executable in Linux managed browser
  archives, with regression coverage for executable discovery.
- Publish a Linux amd64 container image at `ghcr.io/ehmo/gomoufox` with the
  pinned node-direct runtime preinstalled.
- Let `gomoufox serve` read its bearer token from
  `GOMOUFOX_DAEMON_TOKEN`, while keeping `--auth-token` as the explicit
  override.
- Build and exercise the container daemon before release publication, then
  publish versioned and latest image tags with registry provenance and SBOM
  attestations.

## v0.1.21

- Fix clean node-direct installs so `launchServer.js` resolves the pinned
  `playwright-core` package without an ambient `node_modules`. Existing caches
  repair on the next install check.
- Bind node-direct and Python launch servers to IPv4 loopback, preventing
  dual-stack port collisions from routing WebSocket clients to unrelated
  localhost services.
- Add an isolated managed-browser launch gate to nightly CI and release
  validation, including a weekly cold install and an exact JavaScript-written
  page marker.
- Force Homebrew tap trust enforcement in the public release canary.
- Refresh the hash-locked Python dependencies used by the legacy sidecar
  release gate.
- Confirm a mismatched real-site retry once in the opposite runtime order,
  while keeping persistent Go/Python drift fail-closed.
- Align the named release shared-block baseline with the checked 100-site
  benchmark, including recurring Etsy parity, while keeping zero failures.
- Balance release benchmark evidence across both Go-first and Python-first
  runtime order, with both harnesses constrained to generated Linux personas.
- Reuse one recorded persona across both benchmark runtimes and apply its
  fingerprint without random merge values.
- Keep node-direct launch add-ons aligned with the Python launch path by
  loading only add-ons supplied through `WithAddons`.
- Keep generated node-direct personas aligned with the pinned browser version,
  default font set, custom font options, and partial fingerprint overrides.
- Launch node-direct through the pinned Playwright server entry point with
  bounded Node heap settings.
- Bound realpass page and browser shutdown, terminate the affected sidecar
  process group after a timeout, and record a failed partial report.

## v0.1.20

- Add native HAR recording across the Go API, interactive `gomoufox record`
  CLI, and gated MCP `browser_har_start`/`browser_har_stop` tools. Metadata
  capture allowlists standard fields, redacts their values, and drops unknown
  fields by default, but remains sensitive. Full capture requires explicit
  opt-in and preserves request and response content.
- Add `browser_fetch_form`, a gated MCP multipart upload tool that sends files
  from `--session-dir` through the browser context without inline file bytes,
  plus binary-safe response encoding and stricter fetch header redaction.
- Refresh bundled Python requirement locks used by the legacy sidecar release
  gate.
- Pin the legacy Python sidecar and Python parity runner to gomoufox's
  manifest-verified v135 browser tree instead of Camoufox's moving global
  download.
- Assemble the pinned Playwright 1.57 driver from checksum-verified official
  npm and Node.js artifacts after the legacy Playwright driver CDN was retired,
  and share that managed driver between node-direct and Python runtimes.
- Build with Go 1.26.5 to incorporate the standard-library fix for
  `GO-2026-5856` (`CVE-2026-42505`).
- Upgrade `golang.org/x/net` to v0.56.0 and
  `github.com/go-jose/go-jose/v3` to v3.0.5 so the release does not retain
  dormant vulnerable module versions.

## v0.1.18

- Add `gomoufox mcp --allow-localhost` for explicit loopback HTTP(S) targets
  while preserving private-network, metadata, DNS-rebinding, and redirect
  guardrails.

## v0.1.17

- Fix node-direct MCP sessions that use persistent profiles, OS persona, or
  browser-context locale options, preventing `browser_start_failed` on the
  first navigation.
- Normalize CLI `--profile` paths before launch so relative profiles no longer
  reach Playwright as invalid `userDataDir` values.
- Refresh bundled Python requirement locks used by the legacy sidecar release
  gate.

## v0.1.16

- Add native browser download support to the Go API and MCP server, including
  an opt-in `browser_download` tool that saves only under `--session-dir`.

## v0.1.14

- Fix `gomoufox open` human-login launches that need profile, locale, or
  humanize launch options by selecting the Python sidecar instead of the
  node-direct runtime.
- Treat manual browser window closure as successful completion for
  `gomoufox open --save-session --wait`, so the storage state is still written
  after the operator logs in and closes the window.
- Document the human-login session handoff across CLI help, MCP guidance,
  bundled agent skills, generated agent contracts, README, and the public
  mirror.

## v0.1.13

- Fix MCP client compatibility by accepting reserved `params._meta` on
  `tools/call` and removing JSON Schema combinators from advertised tool
  input schemas.
- Restore browser interaction reliability by skipping falsy fingerprint screen
  samples, decoding snapshot element resolvers, including small snapshot
  element lists in `structuredContent`, and fixing `browser_wait_for`
  `url_contains`.
- Make text-heavy MCP tool responses fall back to text content instead of
  emitting metadata-only `structuredContent`.

## v0.1.12

- Fix `gomoufox setup --features mcp --yes` so existing MCP config files are
  merged instead of failing with a raw `path exists` error.

## v0.1.11

- Improve human CLI help with grouped commands, `-h`, `-v`, and `gomoufox
  version`.
- Add `gomoufox setup` for guided runtime, doctor, and agent skill plus MCP
  setup.

## v0.1.10

- Fix the generated Homebrew formula to install binaries from the release
  archive's top-level directory, and add release audit coverage for that path.

## v0.1.9

- Add `gomoufox agents install` to install bundled Agent Skills and guarded
  MCP stdio configuration for Codex, Claude, Cursor, and Gemini.

## v0.1.8

- Remove Python from the default node-direct install path for public consumers,
  including CLI, MCP, skills, and doctor flows.
- Route node-direct Playwright use through one managed runtime driver cache and
  reject stale managed launch-server scripts.
- Fix the managed launch server payload decoding path and hostile-page viewport
  metrics fallback.
- Validate the v0.1.8 release gate, no-Python release archive canary, and
  Homebrew formula install path.
- Update release coverage and binary-size floors to match the validated
  node-direct baseline.

## v0.1.7

- Clear checked-out release files before the public publish job runs
  `gh run download`, so the candidate artifact can extract without file
  collisions.

## v0.1.6

- Remove `actions/download-artifact` from the public publish job. The workflow
  now downloads the release candidate with `gh run download`, because the v7 and
  v8 action pins still emitted a `Buffer()` deprecation warning.

## v0.1.5

- Switch the public release workflow to the Node 24-compatible
  `actions/download-artifact` v7 pin after the v8 pin emitted a runtime
  `Buffer()` deprecation warning.

## v0.1.4

- Update the public release workflow to the Node 24-compatible
  `actions/download-artifact` v8 pin.

## v0.1.3

- Harden the public release audit with bounded transient Homebrew install
  retries, cleanup before retry, deterministic failure fail-fast behavior, and
  unsafe checksum asset-name rejection.
- Split private/public release workflow privileges so read-only gates run
  before deploy keys or write-scoped release tokens are available.
- Keep the public publication path faster by deferring duplicate coverage and
  vulnerability checks to the public release gate while still running package,
  contract, docs, agent contract, test, vet, and CLI smoke checks before tagging.
- Add private scheduled and public manual Go/Python benchmark workflows with
  loop caps, retained artifacts, and workflow summaries.
- Add Python 3.9 CI coverage for the public audit retry path.
- Install the pinned `uv 0.11.19` lock generator in private CI before running
  the release gate.
- Make Python lock generation platform-stable by omitting resolver provenance
  annotations from generated lock files.

## v0.1.2

- Add public release SBOM and provenance artifacts, plus GitHub artifact
  attestations in the release workflow.
- Add a reusable post-release public audit that verifies assets, checksums,
  attestations, archives, CLI discovery, MCP, skills, and the Homebrew path.
- Narrow the Homebrew formula to browser-supported hosts: macOS Apple Silicon
  and Linux amd64.
- Add Python-removal readiness reporting so node-direct cannot replace Python
  until it beats Python on correctness, resources, timing, and report tokens.
- Add release-gate checking for hash-locked Python requirement freshness, with
  the lock generator pinned to `uv 0.11.19`.
- Install the pinned lock generator in the private public-release workflow.
- Generate the public Homebrew formula before public contract checks during
  publication.
- Make sidecar diagnostics test logging race-safe under `go test -race`.

## v0.1.1

- Replace the `go-readability` dependency chain with gomoufox's built-in
  article/main Markdown extractor.
- Lower the Linux `gomoufox` release binary from 11,038,846 bytes to 9,732,222
  bytes in the release gate.
- Refresh the checked 100-target Go/Python Camoufox benchmark from the June 8,
  2026 release gate: 95 passed, 5 shared blocked, 0 failed, and zero outcome
  mismatches.
- Keep benchmark docs tied to the generated benchmark report and preserve the
  fingerprint-audit release guidance during benchmark refreshes.
- Generate and stage the Homebrew formula during public repo publication so new
  release tags do not require a manual formula edit before the public release
  workflow runs.

## v0.1.0

- Ship the first Go wrapper for the pinned Camoufox stack.
- Add the Go library, `gomoufox` CLI, and MCP server.
- Add URL guardrails for schemes, private IPs, redirects, and browser traffic.
- Add the managed Camoufox installer and sidecar lifecycle.
- Add release-size builds and 100% Go statement coverage.
- Confine daemon session import/export files and export profiles under
  `serve --session-dir`, with symlink checks, capped storage-state files, and
  safe `0600` writes.
- Redact `browser_snapshot` form values by default; `--allow-snapshot-values`
  plus `include_values` can return only short values classified as safe.
- Route MCP-owned helper scripts through a startup-probed internal helper
  evaluation path and remove the page-visible MCP helper object.
- Bound CLI and public Page fetch acquisition with stream reads, cap-aware
  cancellation, explicit truncation metadata, and copied error previews.
- Add checked agent-facing CLI/MCP discovery contracts and generated public
  snapshots for `gomoufox help --json --full`, `gomoufox help mcp --json`,
  and MCP `tools/list`.
- Add bounded MCP diagnosis tools for console/page errors, network summaries,
  and performance snapshots with redacted URLs, headers, and text.
- Add generated public CI and release validation.
- Add deterministic macOS/Linux release archives, checksums, and a Homebrew
  formula for the public repo.
- Add a public export contract so internal notes, agent files, local issue data,
  research notes, and test reports stay out of the public repo.
- Add installable `SKILL.md` agent skills plus `gomoufox skills export/install`
  so agents can load gomoufox guidance without npm, npx, or network fetches.
- Add a real MCP stdio integration test that runs the built `gomoufox` binary.
- Add Go/Python real-site parity gates for smoke, full, and soak release checks.
- Add the Go/Python real-site benchmark baseline.
- Add the 100-target Go/Python benchmark: same outcomes as Python Camoufox,
  lower RSS, lower CPU, and a smaller report-token footprint.
