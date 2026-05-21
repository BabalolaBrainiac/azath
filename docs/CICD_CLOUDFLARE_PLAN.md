# Azath — Production CI/CD, Cloudflare Infra & Release Plan

Status: v2.2 — validator pass 2 run 2026-05-21.

## Validator Pass 2 (post second execution batch)

### Newly green
- `internal/scanner/pool.go` and `pool_bench_test.go` removed.
- `internal/cloud/` compiles cleanly.
- `internal/watcher/watcher.go` and `internal/onboarding/welcome.go` emoji-clean.
- All four CCI contexts (`azath-cloudflare`, `azath-github`, `azath-registry`, `azath-signing`) exist.
- CLI subcommands and install-router scaffolding present.

### Still failing

**B1. Build broken in 7 packages (the executor reported 3):** `internal/auth/sso.go`, `internal/logging/logging.go`, `internal/onboarding/welcome.go`, `internal/output/help.go`, `internal/output/printer.go`, `internal/profiler/profiler.go`, `internal/tui/interactive.go`. The duplicate `Error` declaration at `logging.go:446` is still present.

**B2. Emojis still in 6 files** (§0.2 violation):
- `internal/features/pro.go` lines 426, 431, 450, 455, 461, 467
- `internal/tui/interactive.go` lines 81, 125, 143, 263 (overlaps with B1 — fix in same pass)
- `internal/mcp/server.go` lines 79, 83, 147, 150
- `internal/output/printer.go` lines 474–475 (MoonSpinner, StarSpinner — overlaps with B1)
- `internal/compliance/reports.go` line 693 (HTML template)
- `internal/theme/design.go` lines 68–70 (comment-only, but removed per the rule)

**B3. Stubs now 3 (was 2):**
- `internal/cli/cmd_watch.go:49` — `// w.Stop() // TODO: implement watcher stop`
- `internal/licensing/manager.go:598` — online validation TODO
- `internal/tier/tier.go:584` — crypto sig verification TODO

**B4. CCI config validate unverified.** The CLI returned `Invalid token provided` — CCI CLI is not authenticated locally. Local-only validation: install `circleci-cli` token via `circleci setup` (interactive, human-driven) then re-run `circleci config validate .circleci/config.yml`. Until that returns clean, treat the file as unverified.

### `wrangler.jsonc` gitignore question — answered: NO

Both `web/wrangler.jsonc` and `workers/install-router/wrangler.jsonc` were audited. They contain only declarative non-secret config (worker name, route patterns, R2 binding name, environment label, public GitHub repo identifier). Wrangler's design forbids secrets in this file:

| Sensitivity tier | Where it lives |
|---|---|
| Runtime secrets (API keys, tokens) | `wrangler secret put <NAME>` — encrypted in Cloudflare, never on disk |
| Local dev overrides | `.dev.vars` (already gitignored) |
| Per-developer wrangler tweaks | `wrangler.jsonc.local` (already gitignored) |
| Cloudflare auth | `CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID` — CCI contexts |
| Declarative config (worker name, routes, bindings) | `wrangler.jsonc` — committed |

Gitignoring `wrangler.jsonc` would break CCI deploys; the file IS the deploy spec. The validator instead enforces a content rule: `grep -E "(api[_-]?key|secret|token|password)\s*[:=]\s*\"[^$]" workers/*/wrangler.jsonc web/wrangler.jsonc` must return empty. Current scan: empty (pass).

### Recommendation: theme consolidation + emoji removal in one PR

The theme-API consolidation pass and the emoji removal overlap on the same three files (`internal/output/printer.go`, `internal/tui/interactive.go`, `internal/theme/design.go`). Touching them once is cheaper than twice. Single PR scope:

1. `internal/theme/design.go`: add `Dim(text string) string` method mirroring `Primary`, `Info`, etc. Strip emoji characters from comments.
2. `internal/theme/design.go` `Icons` struct: add `Info string` field (or rename callsites to use an existing icon).
3. `internal/output/printer.go`:
   - Change `theme.Color`-typed fields receiving method results to `string`-typed fields. The `theme.Color` type stays for raw color codes; methods return rendered strings.
   - Replace `MoonSpinner` / `StarSpinner` with ASCII alternatives (`["|", "/", "-", "\\"]` or `[".", "o", "O", "@", "*"]`).
4. `internal/output/help.go`: replace `NewBannerWithTheme` with `NewBanner` taking a `*theme.DesignSystem` arg, or add the constructor; align `t.Dim` callsites with new method.
5. `internal/tui/interactive.go`: same `t.Dim` fix; replace emoji markers with ASCII (`OK FAIL *`).
6. `internal/onboarding/welcome.go`: add `theme` import, add `tierMgr *tier.Manager` field, change `features.Tier` → `tier.Tier`.
7. `internal/logging/logging.go`: remove the duplicate `Error` at line 446.
8. `internal/auth/sso.go`, `internal/profiler/profiler.go`: align with theme API.
9. `internal/features/pro.go`: replace emoji characters with plain text labels (`PRO`, `AI`, `DOCS`, `THEMES`).
10. `internal/mcp/server.go`: replace emoji characters with plain prefixes (`OK:` / `ALERT:`).
11. `internal/compliance/reports.go`: replace emoji in HTML title with text or an SVG asset.
12. `internal/cli/cmd_watch.go:49`: either implement `Stop()` on the watcher or remove the stub line entirely (no commented dead code).

Acceptance: `go build ./...` and `go vet ./...` both return empty; emoji grep returns empty; stub grep returns only the two licensing TODOs (which are addressed by the license-api work that follows).

### After this PR is green
Proceed to: online license validation (`workers/license-api/` + crypto verify), then test buildout, then `.goreleaser.yml`, then end-to-end.

### Validator answer to "continue or handle differently?"
Continue — single combined PR per the 12-step list above. The theme refactor is small in scope once you commit to: `Color` stays as the string alias type; `DesignSystem` gains a `Dim()` method; everything that was assigning method results into `Color`-typed fields switches to `string`-typed fields. No deeper rework needed.

---



## Execution Status (validator-verified)

Validator does not trust the executor's self-report; the table below is what the checks actually show.

### Passing gates
| Check | Result |
|---|---|
| Boundary: no `.tf` files in azath | PASS |
| Hardcode scan (CCI/wrangler/configs) | PASS |
| Agent files tracked | PASS (none) |
| `.github/workflows/` deleted | PASS |
| `.github/actions/azath-scan/` retained | PASS |
| CLI file scaffolding present (`cmd/azath/main.go` + 14 subcommands + helpers) | PASS (presence only — not yet compiling) |
| Install worker source + tests present | PASS (not yet executed) |
| Web app: `wrangler.jsonc`, `next.config.ts` headers, `sitemap.ts`, `robots.ts`, `layout.tsx` metadata | PASS (presence only — not yet built) |
| `.circleci/config.yml` file present | PASS (presence only — see failure below) |

### Failing gates (must fix before any phase advance)

1. **`.circleci/config.yml` does not parse.** YAML anchor at line 292 (`filters: &release-filters { tags: ... }`) is malformed. Inline-flow anchor with embedded regex confuses the YAML parser. Run `circleci config validate .circleci/config.yml` to reproduce. Fix: extract the filters into a top-level YAML anchor block above `workflows:` (`x-release-filters: &release-filters`) or duplicate inline.
2. **Go build broken across 6 packages, not 2 as reported.**
   - `internal/scanner/pool_bench_test.go:175` — `BenchmarkPatternMatching` redeclared (collision with `engine_bench_test.go`). Phase-2 dedup deleted neither `pool.go` nor `pool_bench_test.go` — both still tracked. Fix: delete both files.
   - `internal/logging/logging.go:446` — `Error` redeclared (duplicate function at lines 188 and 446). Fix: remove the second definition.
   - `internal/theme/` API drift. `t.Dim` referenced by `internal/output/help.go`, `internal/output/printer.go`, `internal/tui/interactive.go` — does not exist (only `Dimf` exists). `t.Icons.Info` referenced — `Icons` struct has no `Info` field. `t.Primary` and `t.Info` are now methods returning `string`, but `printer.go` assigns them to `theme.Color`-typed fields. The severity-dedup phase touched theme without rippling out. Fix: decide canonical theme API and update all consumers in one pass. Recommended: keep `Color` as a string type, add `Dim(text string) string` method on `DesignSystem` mirroring `Primary`, fix `printer.go` callsites to assign method-return strings into string-typed fields (not `theme.Color`).
   - `internal/output/help.go:82` — `NewBannerWithTheme` undefined. Either add the constructor or change to existing `NewBanner` API.
   - `internal/onboarding/welcome.go` — `theme` package import missing; `w.tierMgr` field missing on `WelcomeFlow`; `features.Tier` undefined.
   - `internal/cloud/sync.go` — `SyncFindings(*ScanResult)` calls don't match signature `SyncFindings(ctx, []scanner.Finding)`; `ProjectConfig` type undefined; `Client.SyncProjectConfig` method missing; `features.IsAvailable` undefined. Fix: pick one cloud sync API contract and align both sides. The executor's "added missing fields/methods" claim is incomplete.
3. **Two genuine stubs remain — violates §0.3.**
   - `internal/licensing/manager.go:598` — `// TODO: Implement online validation`
   - `internal/tier/tier.go:584` — `// TODO: Implement cryptographic signature verification`
   The plan's no-stubs rule requires either real implementations or full removal of the surface. These cannot ship as TODOs. Per §8.5: online validation hits `https://api.azath.sh/v1/license/validate` (worker in `workers/license-api/`); crypto verification uses Ed25519 against embedded pubkey.
4. **Emojis present in tracked code — violates §0.2.** `internal/watcher/watcher.go` contains emoji characters. Phase-0 cleanup did not strip these. Fix: replace with plain ASCII or boxing characters. `test/e2e/e2e_test.go:453` contains Unicode in a test-data string — this is acceptable (test payload), document it as such or move into `testdata/`.

### Not yet done (per plan, still pending)

- Phase 6: `.goreleaser.yml` updates for CircleCI-sourced signing creds and multi-OS matrix completion.
- Phase 7: Compilation fixes (item 2 above).
- Phase 8: Test buildout — 22 packages still at 0% coverage; coverage gate at 70% will fail.
- Phase 9: `workers/license-api/` (D1-backed) — depends on infra `module "d1"` declaration.
- Phase 10: End-to-end release dry-run (`goreleaser release --snapshot --skip=publish`).
- Infra repo work (human owns):
  - `backend.tf` switch to `cloud { organization = "babalolaope"; workspaces { name = "azathsh" } }` with `required_version = "1.15.4"`.
  - HCP workspace `azathsh` creation + variables population.
  - New module `modules/worker-routes-only/`.
  - `workers.tf`: add `module "web_frontend"` (from existing `workers-frontend` module); replace `install_worker` content-bearing module with route-only module.
  - `dns.tf`: remove Vercel apex/www/docs records.
  - `main.tf`: KV namespace `RATE_LIMIT_KV`, D1 instance for license API.
  - `terraform init -migrate-state` from legacy `cloudflare-azath-prod` to `azathsh`.

### Recommended next sequence (smallest blockers first)

1. **Fix `.circleci/config.yml` YAML** — extract `&release-filters` to a top-level `x-release-filters:` anchor. Re-run `circleci config validate`. (~10 min)
2. **Strip emojis from `internal/watcher/watcher.go`** — global replace with plain prefixes (`WARN`, `DIR`, `OK`, ALERT title, etc.). (~10 min)
3. **Delete `internal/scanner/pool.go` and `internal/scanner/pool_bench_test.go`** — Phase-2 dedup completion. Run `go test ./internal/scanner/...` to confirm engine-based replacements cover what pool tests asserted. If anything is uniquely tested by pool, migrate that test into `engine_bench_test.go` with a non-colliding name. (~20 min)
4. **Remove duplicate `Error` in `internal/logging/logging.go`** — keep the one with the richer signature; update callers. (~10 min)
5. **Theme API consolidation pass** — add `Dim(text) string` method; align `printer.go` and `help.go` field types; add `Icons.Info` field or pick a different icon. Recompile `internal/output`, `internal/tui` to green. (~30–45 min)
6. **`internal/onboarding/welcome.go` fixes** — add `theme` import, add `tierMgr *tier.Manager` field on `WelcomeFlow`, replace `features.Tier` with `tier.Tier`. (~15 min)
7. **`internal/cloud/sync.go` API reconciliation** — define `ProjectConfig`, add `SyncProjectConfig` method on `Client`, fix all `SyncFindings` callsites to pass `(ctx, findings)`, add `features.IsAvailable` (or replace with `tier.Manager.IsAvailable`). (~45 min)
8. **`go build ./...` and `go vet ./...` must both return zero output.** Validator re-runs.
9. **Implement (not stub) online license validation and cryptographic signature verification** per §8.5. The online path needs `workers/license-api/` and TF D1 declaration in the infra repo — coordinate the two PRs. The crypto path is fully in-repo: Ed25519, embed pubkey at `internal/licensing/pubkey.pem` via `go:embed`. (~3–4 h including tests)
10. Only after build is green: begin Phase 8 test buildout per §12.

### Don't touch yet
- `.goreleaser.yml` rework (Phase 6) is downstream of the binary actually building.
- Test coverage push (Phase 8) is downstream of compilation.
- Final validation (Phase 10) is downstream of everything.

### Validator's answer to "shall I continue with Phase 7?"
Yes — but the Phase 7 scope is wider than the executor reported. Use the 10-step sequence above. Do not start tests, `.goreleaser.yml`, or license-api until step 8 (`go build` green) passes.

---


Execution model: human + secondary LLM execute; Claude validates each phase.
Scope: Two repos — **`azath`** (all app code: Go CLI, web Next.js, install Worker TS, scripts, .circleci) and **`opeyemi/infra`** (all Terraform: state in HCP Terraform, every Cloudflare resource declared and managed). No infra files of any kind live in `azath`. CI is **CircleCI only**. The only GitHub Actions artifact kept is `.github/actions/azath-scan/` (consumed by external repos). No stubs anywhere: every code path is fully implemented at merge time. No hardcoded secrets, account IDs, project IDs, tokens, domains, or paths in any tracked file.

---

## 0. Ground Rules (non-negotiable, apply everywhere)

1. **Zero hardcoded values.** Account IDs, zone IDs, workspace IDs, project IDs, tokens, domains, image names, file paths that vary between environments — all sourced from CCI contexts (CI/CD), HCP Terraform workspace variables (infra), `.env`/`.dev.vars` (local dev, gitignored). Tracked files reference `${VAR}` / `var.foo` only. Any file that must hold a real value gets `.gitignore`d and ships a `.example` sibling.
2. **No emojis.** Code, comments, commits, PRs, docs, CI output, terminal strings, log messages — none.
3. **No stubs.** A merged PR cannot leave a `TODO`, `unimplemented`, `not yet supported`, or "Phase 2" placeholder behind. If a feature can't ship now, it gets removed entirely (delete the surface) — never feature-flagged-off, never returning `ErrNotImplemented`. The exception is licensed features that gate on tier: those return a documented `ErrFeatureRequiresTier` error from a fully implemented gate path, which is not a stub.
4. **Claude never runs git operations.** When git is needed, Claude prints the exact command for the human to run. CCI runs git via its own checkout step — that's fine.
5. **Validator (Claude) approval per phase.** Each phase has acceptance gates. The validator runs the checks and posts a per-phase exit report on the PR. No phase advances on failing gates.
6. **Agent artifacts gitignored.** `.claude/`, `.cursor/`, `AGENTS.md`, `CLAUDE.md`, `CLAUDE.local.md`, `.aider*`, `.continue/`, `.codeium/`, `.openhands/`, `.windsurfrules`, `agent-logs/`. Same rule both repos.
7. **Releases are pre-releases until cutover.** All initial tags use a `-test.N` suffix (`v0.5.0-test.1`). GitHub release is marked `--prerelease=true`. Homebrew/Scoop bump PRs open as drafts. Docker `:latest` is never updated by test tags. R2 mirror uses a `releases/test/` prefix. Removing the prerelease gate is a separate, explicit decision later.

---

## 1. Repo Responsibility Split

| Concern | `azath` repo | `opeyemi/infra` repo |
|---|---|---|
| Go CLI (`cmd/`, `internal/`) | yes | no |
| Web app (`web/`) | yes | no |
| Install Worker source (`workers/install-router/`) | yes (TS source + tests + `wrangler.jsonc`) | no |
| Wrangler config files (`wrangler.jsonc`) | yes (commit non-secret config; secrets via CCI context) | no |
| `.circleci/config.yml` | yes | yes (separate pipeline for TF plan/apply) |
| Terraform — Cloudflare DNS, Workers routes, R2, WAF, zone settings, security | no | **yes** (`cloudflare/projects/azath/`) |
| Terraform state | no | HCP Terraform workspace `azathsh` |
| CCI context vars | consumed | consumed |
| GoReleaser config | yes (`.goreleaser.yml`) | no |
| GitHub Actions | only `.github/actions/azath-scan/` | none |
| Release scripts (`install.sh`, `install.ps1`) | yes (`scripts/`) | no |
| Homebrew tap | `homebrew-azath/` (or separate `homebrew-azath` repo) | no |
| Scoop manifest | `scoop/` | no |

**Boundary enforcement:** the validator runs `git ls-files | grep -E '\.tf$|\.tfvars$'` against `azath` after every PR; non-empty = fail. Conversely, `infra` must not contain Go source, TS source, or Wrangler configs for app workers (it manages routes/bindings, not scripts).

---

## 2. Variables, Identifiers & Contexts (reference only — never tracked literally)

These values are referenced by the variable names below in all configs. The actual values live in CCI contexts and HCP Terraform variables. This section exists so the executor can populate the right places — it is not itself a tracked config.

### GitHub
- Org slug: `BabalolaBrainiac`
- CCI org integration: GitHub org
- CircleCI org ID: provided in your kickoff (used only by CCI personalization; nothing references it in code)

### CircleCI
- Org slug: `github/BabalolaBrainiac`
- Project: `azath`
- Required contexts (create if absent):
  - `azath-cloudflare` — all Cloudflare and release secrets (see Section 9)
  - `azath-github` — GH tokens for releases and tap PRs
  - `azath-registry` — Docker Hub + GHCR creds
  - `azath-signing` — Cosign keypair

### HCP Terraform (Terraform Cloud)
- Org name: `babalolaope`
- Workspace: `azathsh` (NEW; replaces the legacy `cloudflare-azath-prod` workspace once cut over)
- Terraform version pin: `1.15.4` (matches your provided block)
- Execution mode: Remote (TF runs in HCP, not on CCI runners)
- VCS-driven? **No** — CLI-driven from CCI `terraform plan`/`apply` jobs in `opeyemi/infra` (matches wardscribe pattern). Working directory: `cloudflare/projects/azath/`.
- Workspace-level variables (mark sensitive where appropriate):
  - `cloudflare_api_token` (sensitive, env var `TF_VAR_cloudflare_api_token`)
  - `cloudflare_account_id` (sensitive, env var `TF_VAR_cloudflare_account_id`)
  - `zone_id` (Terraform variable)
  - `environment` = `prod`
  - `latest_version` (Terraform variable; bumped by CCI release job via TF API or via separate wrangler secret push — see Section 6)

### Cloudflare (looked up at execution time, set as TF vars / CCI env vars; never inlined)
- Account ID — set as `CLOUDFLARE_ACCOUNT_ID` (CCI) and `TF_VAR_cloudflare_account_id` (HCP)
- Zone ID for `azath.sh` — set as `TF_VAR_zone_id` (HCP)
- API token (scoped: Zone DNS Edit, Workers Scripts Edit, R2 Edit, Workers Routes Edit) — `CLOUDFLARE_API_TOKEN` (CCI) and `TF_VAR_cloudflare_api_token` (HCP)

### Domains
- Apex: `azath.sh`
- Staging: `staging.azath.sh`
- Binary CDN: `bin.azath.sh` (R2 custom domain, optional — install Worker can also front R2)

---

## 3. Terraform State (matches the user-provided block exactly)

Every project under `opeyemi/infra/cloudflare/projects/<name>/` pins state via the HCP Terraform `cloud {}` block. Wardscribe currently uses the older `backend "remote"` form; for `azath` we adopt the newer `cloud {}` block per your kickoff. Functionally equivalent state location, modern syntax.

**File: `opeyemi/infra/cloudflare/projects/azath/backend.tf`** (replace the existing `backend "remote"` block):

```hcl
terraform {
  required_version = "1.15.4"

  cloud {
    organization = "babalolaope"

    workspaces {
      name = "azathsh"
    }
  }
}
```

No values beyond the org name and workspace name appear in this file. Both are project identifiers, not secrets. Provider versions move to `versions.tf` (already exists).

**Cut-over from `cloudflare-azath-prod` → `azathsh`:**
1. In HCP Terraform UI, create workspace `azathsh` under org `babalolaope`. Execution mode: Remote. Working directory: `cloudflare/projects/azath`.
2. Bind workspace variables listed in Section 2 (no values committed; entered through HCP UI or via `tfe` provider in a bootstrap script — see Section 11).
3. State migration: in `opeyemi/infra/cloudflare/projects/azath/`, run `terraform init -migrate-state`. Human executes; Claude prints command. Confirm prompts. Resulting state lives in the new workspace.
4. Old workspace `cloudflare-azath-prod` is archived (do not delete until 7 days post-cutover; rollback safety).

---

## 4. Infra Repo Changes (`opeyemi/infra/cloudflare/projects/azath/`)

All Cloudflare resources for azath live here. The validator confirms zero infra files exist in the `azath` repo after this phase.

### 4.1 `backend.tf` — replaced with the `cloud {}` block above.

### 4.2 `versions.tf` — bump Cloudflare provider if needed
Match wardscribe (`~> 5.3` minimum). Validator confirms.

### 4.3 `variables.tf` — no new variables required
`cloudflare_account_id`, `zone_id`, `cloudflare_api_token`, `environment`, `latest_version` already exist. `latest_version` becomes runtime-bumped (see 4.6).

### 4.4 `workers.tf` — split install worker into TF-managed bindings + wrangler-managed script; add web frontend module

Pattern: TF owns routes + bindings + DNS placeholders; **wrangler (from CCI in the azath repo) deploys the script content**. This is the same split the `workers-frontend` module already implements.

```hcl
# Install router: routes + R2 binding owned in TF; script deployed by wrangler in azath/workers/install-router/.
# Script name in this file must match `name` in azath/workers/install-router/wrangler.jsonc.
module "install_worker_routes" {
  source = "../../modules/worker-routes-only"  # new module — see 4.7

  account_id       = var.cloudflare_account_id
  zone_id          = var.zone_id
  worker_name      = "azath-install-router"

  r2_bucket_bindings = [
    {
      name        = "BINARIES_BUCKET"
      bucket_name = module.r2_binaries.name
    }
  ]

  plain_text_bindings = [
    { name = "ENVIRONMENT",    text = "production" },
    { name = "LATEST_VERSION", text = var.latest_version },
    { name = "GITHUB_REPO",    text = "BabalolaBrainiac/azath" },
  ]

  routes = [
    "azath.sh/install*",
    "azath.sh/install.sh*",
    "azath.sh/install.ps1*",
    "azath.sh/version*",
    "azath.sh/latest*",
    "azath.sh/download*",
    "azath.sh/releases/*",
    "azath.sh/v*/*",
    "www.azath.sh/install*",
    "www.azath.sh/install.sh*",
    "www.azath.sh/install.ps1*",
    "www.azath.sh/version*",
    "www.azath.sh/latest*",
    "www.azath.sh/download*",
    "www.azath.sh/releases/*",
    "www.azath.sh/v*/*",
  ]
}

# Frontend web worker: DNS placeholders + apex/www route bindings.
# Script `azath-web` deployed by wrangler in azath/web/.
module "web_frontend" {
  source = "../../modules/workers-frontend"

  account_id  = var.cloudflare_account_id
  zone_id     = var.zone_id
  apex_domain = "azath.sh"
  worker_name = "azath-web"
  include_www = true
}

# Staging frontend: separate worker name, separate DNS.
resource "cloudflare_dns_record" "staging_frontend" {
  zone_id = var.zone_id
  name    = "staging.azath.sh"
  type    = "AAAA"
  content = "100::"
  proxied = true
  comment = "CF Workers placeholder for azath-web-staging"
}

resource "cloudflare_workers_route" "staging_frontend" {
  zone_id = var.zone_id
  pattern = "staging.azath.sh/*"
  script  = "azath-web-staging"
}
```

### 4.5 `dns.tf` — remove Vercel records for apex/www/docs

Delete:
- `azath.sh` A → `76.76.21.21` (Vercel)
- `www.azath.sh` CNAME → `cname.vercel-dns.com`
- `docs.azath.sh` CNAME → `cname.vercel-dns.com` (replaced by Workers; either subroute under `azath-web` or its own worker — see open decisions)
- `status.azath.sh` if Vercel-hosted; replace with hosted status page CNAME or remove

The apex and www placeholders are now created inside `module "web_frontend"`. Imports note the removal:

```hcl
# REMOVED records — apex + www are now managed by module.web_frontend
# Run `terraform state rm` for the old IDs after import is no longer needed.
```

Keep: `api.azath.sh`, `bin.azath.sh`.

### 4.6 `latest_version` update path

Two acceptable patterns; pick one in execution:

**Option A — TF-driven (recommended for auditability):** CCI release job calls HCP Terraform API to update the `latest_version` workspace variable, then triggers an apply. The apply re-binds the install worker with the new `LATEST_VERSION` plain text binding. Adds one extra TF run per release; gives a clean audit trail.

**Option B — Wrangler-driven (matches existing pattern):** CCI release job runs `wrangler secret put LATEST_VERSION --name azath-install-router` after the binary release. TF binding is initial-set-only; subsequent changes happen out-of-band. Simpler, but TF state drifts.

Decision: **Option A**. Use the `tfe` provider from a small bootstrap script (`opeyemi/infra/scripts/bump-azath-latest.sh`) which CCI invokes with `HCP_TF_TOKEN` (in `azath-cloudflare` context). Drift checks pass.

### 4.7 New module: `opeyemi/infra/cloudflare/modules/worker-routes-only/`

The existing `modules/worker` deploys the script content. We need a parallel module that **only manages routes + bindings**, never the script. Create:

```
modules/worker-routes-only/
  main.tf         # cloudflare_workers_route resources + cloudflare_workers_script_subdomain disabled
  variables.tf    # account_id, zone_id, worker_name, r2_bucket_bindings, plain_text_bindings, kv_bindings, routes
  outputs.tf      # route IDs
  versions.tf     # cloudflare ~> 5.3
  README.md       # usage: pair this with a wrangler-deployed script
```

Bindings (`r2_bucket_bindings`, `plain_text_bindings`, `kv_bindings`) attach via `cloudflare_workers_script` resource with `dispatch_namespace` unset and `content` referencing a tiny placeholder bootstrap script that wrangler overwrites. **Alternative cleaner approach:** declare bindings inside `wrangler.jsonc` (Wrangler 4+ supports declarative bindings via the config file) and let TF own *only* routes + DNS. This is the simpler and recommended pattern with current Cloudflare tooling.

**Decision: keep TF strictly for routes + DNS; declare bindings in `wrangler.jsonc` in azath repo.** The `worker-routes-only` module collapses to:

```hcl
# modules/worker-routes-only/main.tf
resource "cloudflare_workers_route" "this" {
  for_each = toset(var.routes)
  zone_id  = var.zone_id
  pattern  = each.value
  script   = var.worker_name
}
```

Bindings, secrets, R2 mounts — all in `wrangler.jsonc` and CCI-applied via `wrangler deploy`. Validator confirms no `bindings` in TF for app workers.

### 4.8 `imports.tf`

Update import block list to reflect the new resources and remove old Vercel records. Run `terraform plan` after import; expect zero drift.

### 4.9 Acceptance gate (Phase 4 — infra)

- `terraform fmt -check -recursive` clean.
- `terraform validate` passes for `cloudflare/projects/azath/`.
- `terraform plan` against workspace `azathsh` shows the additions (web_frontend module, install worker routes via new module) and the deletions (Vercel apex/www/docs DNS records). No unexpected changes.
- `terraform apply` succeeds; HCP run history records it.
- Validator confirms zero infra files in `azath` repo.

---

## 5. Azath Web App — Cloudflare Workers (no Vercel)

### 5.1 `web/package.json`

Add devDependencies (latest at execution time): `@opennextjs/cloudflare`, `wrangler`. Scripts:

```json
{
  "scripts": {
    "dev": "next dev --turbopack",
    "build": "next build",
    "build:cf": "opennextjs-cloudflare build",
    "deploy:preview": "wrangler deploy --env preview",
    "deploy:staging": "wrangler deploy --env staging",
    "deploy:production": "wrangler deploy",
    "lint": "next lint",
    "test:unit": "vitest run",
    "test:e2e": "playwright test"
  }
}
```

### 5.2 `web/wrangler.jsonc`

```jsonc
{
  "$schema": "node_modules/wrangler/config-schema.json",
  "name": "azath-web",
  "main": ".open-next/worker.js",
  "compatibility_date": "2025-12-01",
  "compatibility_flags": ["nodejs_compat"],
  "assets": {
    "directory": ".open-next/assets",
    "binding": "ASSETS"
  },
  "observability": { "enabled": true },
  "routes": [
    { "pattern": "azath.sh", "custom_domain": true },
    { "pattern": "www.azath.sh", "custom_domain": true }
  ],
  "env": {
    "staging": {
      "name": "azath-web-staging",
      "routes": [{ "pattern": "staging.azath.sh", "custom_domain": true }]
    },
    "preview": {
      "name": "azath-web-pr-${CIRCLE_PR_NUMBER}",
      "workers_dev": true
    }
  }
}
```

`account_id` not in this file — sourced from `CLOUDFLARE_ACCOUNT_ID` env at deploy time.

`compatibility_date` set at execution to the latest stable Cloudflare compatibility date (look it up via wrangler at execution time; do not assume — record it in the PR).

### 5.3 `web/next.config.ts`

```typescript
import type { NextConfig } from "next";
import { initOpenNextCloudflareForDev } from "@opennextjs/cloudflare";

if (process.env.NODE_ENV === "development") {
  initOpenNextCloudflareForDev();
}

const nextConfig: NextConfig = {
  poweredByHeader: false,
  compress: true,
  productionBrowserSourceMaps: false,
  images: { unoptimized: true },
  async headers() {
    return [
      {
        source: "/(.*)",
        headers: [
          { key: "X-Frame-Options",          value: "DENY" },
          { key: "X-Content-Type-Options",   value: "nosniff" },
          { key: "Referrer-Policy",          value: "strict-origin-when-cross-origin" },
          { key: "Strict-Transport-Security",value: "max-age=63072000; includeSubDomains; preload" },
          { key: "Permissions-Policy",       value: "camera=(), microphone=(), geolocation=()" },
          { key: "Content-Security-Policy",  value: "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; font-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'" },
        ],
      },
    ];
  },
};

export default nextConfig;
```

Strip any `export const runtime = "edge"` from pages — OpenNext owns the runtime.

### 5.4 SEO — fully implemented (no stubs)

- `web/src/app/layout.tsx` exports a real `metadata` object with title template, description, OG, Twitter, canonical, robots.
- `web/src/app/sitemap.ts` and `web/src/app/robots.ts` implemented.
- `web/src/app/og/route.tsx` generates OG images via `next/og`.
- Every page exports its own metadata.

### 5.5 `web/.gitignore` additions

```
.open-next/
.wrangler/
.dev.vars
wrangler.jsonc.local
*.tsbuildinfo
playwright-report/
test-results/
```

### 5.6 Preview deploys

Every PR opens a worker named `azath-web-pr-${CIRCLE_PR_NUMBER}` at `*.workers.dev`. CCI job posts the URL as a PR comment. Workers expire 14 days after PR close via a cleanup job (Section 7.5).

---

## 6. Install Worker — fully implemented (no stubs)

Location: `azath/workers/install-router/`. Replaces the prior pattern of pulling the script file from a relative path into TF.

### 6.1 Structure
```
workers/install-router/
  src/
    index.ts            # full router
    routes.ts           # route table + handlers
    cache.ts            # CF cache helpers
    security.ts         # rate limit + headers
    r2.ts               # R2 fetch + checksum verification
  test/
    index.test.ts       # vitest + miniflare
    routes.test.ts
    r2.test.ts
  package.json
  tsconfig.json
  vitest.config.ts
  wrangler.jsonc
```

### 6.2 `wrangler.jsonc`

```jsonc
{
  "$schema": "node_modules/wrangler/config-schema.json",
  "name": "azath-install-router",
  "main": "src/index.ts",
  "compatibility_date": "2025-12-01",
  "compatibility_flags": ["nodejs_compat"],
  "observability": { "enabled": true },
  "r2_buckets": [
    { "binding": "BINARIES_BUCKET", "bucket_name": "azath-binaries" }
  ],
  "vars": {
    "ENVIRONMENT": "production",
    "GITHUB_REPO": "BabalolaBrainiac/azath"
  }
}
```

`LATEST_VERSION` lives in TF workspace variable (Section 4.6) — wrangler reads it from a worker secret set during deploy:

```bash
echo "$LATEST_VERSION" | wrangler secret put LATEST_VERSION
```

The CCI release job sets `LATEST_VERSION` from the just-published Git tag, then triggers the HCP Terraform apply that re-syncs the variable.

### 6.3 Router behaviour (every route fully implemented)

| Route | Behavior |
|---|---|
| `GET /install.sh` | Stream from R2 key `install.sh`, content-type `text/plain`, cache 1h edge / 1d browser |
| `GET /install.ps1` | Same, PS1 file |
| `GET /latest` | 302 to `https://github.com/${GITHUB_REPO}/releases/tag/${LATEST_VERSION}` |
| `GET /version` | 200 JSON `{ version, released_at }` from R2 `latest.json` |
| `GET /releases/:tag/:asset` | Stream binary from R2 `releases/${tag}/${asset}`; include `X-Checksum-SHA256` header from R2 metadata |
| `GET /v:tag/:os/:arch/:asset` | Same as above; legacy URL pattern |
| `GET /download` | Detect OS/arch via UA + `Sec-CH-UA-Platform`; 302 to correct asset for `LATEST_VERSION` |
| any other path | 404 with security headers; never proxies arbitrary R2 paths |

Rate limit: 60 req/min per IP via `cf.colo` + KV (KV namespace `RATE_LIMIT_KV`, bound in `wrangler.jsonc`, declared in TF as zero-resource — KV namespace itself created in TF: `module "kv_rate_limit"` in `cloudflare/projects/azath/main.tf`).

Security headers on every response: `Strict-Transport-Security`, `X-Content-Type-Options`, `X-Frame-Options DENY`, `Referrer-Policy strict-origin-when-cross-origin`.

SHA256 verification: install scripts download asset + `${asset}.sha256` and check before exec. The worker exposes the .sha256 file alongside.

### 6.4 Tests (every handler covered)

- Each route: happy path + 404 + method-not-allowed.
- R2 missing key → 404 with structured body.
- Rate limit: 60th req succeeds, 61st returns 429.
- `/download` UA detection: matrix of 12 UA strings (macOS Safari, macOS Chrome, Linux Firefox, Windows Edge, Linux x86, Linux arm64, WSL, etc.).
- SHA256 header propagation.
- Cache headers correctness per route class.
- Fuzz: malformed paths (`../`, double-encoded, very long, embedded NUL).

---

## 7. CircleCI Pipeline (azath repo)

### 7.1 Structure

`.circleci/config.yml` runs four workflows: `pr`, `main`, `release`, `nightly`. Contexts gate all secret access. Validator confirms no secrets appear as YAML literals.

### 7.2 Executors

- `go-linux` — `cimg/go:1.23` (the Go pin in `go.mod`)
- `node-linux` — `node:20-bookworm-slim` (glibc; wardscribe learned alpine breaks OpenNext)
- `machine-linux` — `ubuntu-2404:current` for Docker buildx
- `go-macos` — macos executor with Xcode 15 for darwin binary cross-compile validation
- `go-windows` — windows-server-2022 for windows smoke test

### 7.3 Jobs (every job fully wired — no `echo TODO`)

| Job | Purpose |
|---|---|
| `lint` | golangci-lint + go vet + gofmt + staticcheck |
| `test-unit` | `go test -race -count=1 -coverprofile=coverage.out ./...`; fail if total <70% |
| `test-integration` | `go test -tags integration -race -timeout=10m ./...` (real git/temp dirs) |
| `test-fuzz` | 60s per fuzz target (patterns, entropy, paths) |
| `test-web` | `cd web && npm run lint && npm run test:unit` |
| `test-install-worker` | `cd workers/install-router && npm test` (vitest + miniflare) |
| `security-scan` | `govulncheck`, `trivy fs --severity HIGH,CRITICAL`, plus `azath self-scan` (build snapshot binary, scan repo) |
| `build-matrix` | `goreleaser build --snapshot --clean`; produces all-OS binaries; persists `dist/` |
| `e2e` | Playwright against snapshot binary + locally-built web preview |
| `deploy-frontend-preview` | `cd web && npm run build:cf && wrangler deploy --env preview`; post URL as PR comment |
| `deploy-frontend-staging` | On non-main PR merges to a release branch (optional) |
| `deploy-frontend-production` | main only: `wrangler deploy` (production env) |
| `deploy-install-worker` | main + release: `cd workers/install-router && wrangler deploy` |
| `release-binaries` | Tag only: `goreleaser release --clean` produces signed multi-OS binaries, creates GH release with `--prerelease` for `-test.*` tags |
| `release-r2-mirror` | Tag only: upload `dist/*` to `azath-binaries/releases/${TAG}/` and (for prod tags) `azath-binaries/releases/latest/` |
| `release-bump-tf-var` | Tag only: call HCP TF API to set `latest_version` workspace variable; trigger apply |
| `release-homebrew` | Tag only: bump formula in `homebrew-azath` tap (draft PR if `-test.*`) |
| `release-scoop` | Tag only: bump manifest (draft PR if `-test.*`) |
| `release-docker` | Tag only: multi-arch buildx push to Docker Hub + GHCR; `:latest` only for non-test tags |
| `preview-cleanup` | Nightly: list preview workers, delete those whose PR closed >14d ago |

### 7.4 Workflows

```yaml
workflows:
  pr:
    jobs:
      - lint:                    { context: azath-cloudflare, filters: { branches: { ignore: main } } }
      - test-unit:               { context: azath-cloudflare, filters: { branches: { ignore: main } } }
      - test-integration:        { context: azath-cloudflare, filters: { branches: { ignore: main } } }
      - test-fuzz:               { context: azath-cloudflare, filters: { branches: { ignore: main } } }
      - test-web:                { context: azath-cloudflare, filters: { branches: { ignore: main } } }
      - test-install-worker:     { context: azath-cloudflare, filters: { branches: { ignore: main } } }
      - security-scan:           { context: azath-cloudflare, filters: { branches: { ignore: main } } }
      - build-matrix:            { context: azath-cloudflare, filters: { branches: { ignore: main } }, requires: [lint, test-unit] }
      - e2e:                     { context: azath-cloudflare, filters: { branches: { ignore: main } }, requires: [build-matrix, test-web] }
      - deploy-frontend-preview: { context: azath-cloudflare, filters: { branches: { ignore: main } }, requires: [test-web] }

  main:
    jobs:
      - lint:                       { context: azath-cloudflare, filters: { branches: { only: main } } }
      - test-unit:                  { context: azath-cloudflare, filters: { branches: { only: main } } }
      - test-integration:           { context: azath-cloudflare, filters: { branches: { only: main } } }
      - test-web:                   { context: azath-cloudflare, filters: { branches: { only: main } } }
      - test-install-worker:        { context: azath-cloudflare, filters: { branches: { only: main } } }
      - security-scan:              { context: azath-cloudflare, filters: { branches: { only: main } } }
      - e2e:                        { context: azath-cloudflare, filters: { branches: { only: main } }, requires: [test-web] }
      - deploy-frontend-production: { context: azath-cloudflare, filters: { branches: { only: main } }, requires: [lint, test-unit, test-web, e2e, security-scan] }
      - deploy-install-worker:      { context: azath-cloudflare, filters: { branches: { only: main } }, requires: [test-install-worker, security-scan] }

  release:
    jobs:
      - lint:                  { context: azath-cloudflare, filters: &rf { tags: { only: /^v[0-9]+\.[0-9]+\.[0-9]+(-test\.[0-9]+)?$/ }, branches: { ignore: /.*/ } } }
      - test-unit:             { context: azath-cloudflare, filters: *rf }
      - test-integration:      { context: azath-cloudflare, filters: *rf }
      - security-scan:         { context: azath-cloudflare, filters: *rf }
      - release-binaries:      { context: [azath-cloudflare, azath-github, azath-registry, azath-signing], filters: *rf, requires: [lint, test-unit, test-integration, security-scan] }
      - release-r2-mirror:     { context: azath-cloudflare, filters: *rf, requires: [release-binaries] }
      - release-bump-tf-var:   { context: azath-cloudflare, filters: *rf, requires: [release-r2-mirror] }
      - deploy-install-worker: { context: azath-cloudflare, filters: *rf, requires: [release-bump-tf-var] }
      - release-homebrew:      { context: [azath-cloudflare, azath-github], filters: *rf, requires: [release-binaries] }
      - release-scoop:         { context: [azath-cloudflare, azath-github], filters: *rf, requires: [release-binaries] }
      - release-docker:        { context: [azath-cloudflare, azath-registry, azath-signing], filters: *rf, requires: [release-binaries] }

  nightly:
    triggers:
      - schedule:
          cron: "0 4 * * *"
          filters: { branches: { only: main } }
    jobs:
      - preview-cleanup: { context: azath-cloudflare }
      - security-scan:   { context: azath-cloudflare }
```

### 7.5 Preview cleanup

Nightly job lists workers matching `azath-web-pr-*`, fetches GH PR state for each `${PR_NUMBER}`, deletes workers for closed PRs older than 14 days.

### 7.6 Multi-OS binary matrix (in `.goreleaser.yml`, executed by `release-binaries`)

Targets:
- linux/amd64, linux/arm64, linux/arm/v7, linux/386
- darwin/amd64, darwin/arm64
- windows/amd64, windows/arm64, windows/386
- freebsd/amd64

For each: static build (CGO_ENABLED=0), ldflags inject `Version`, `Commit`, `BuildDate`. Cosign keypair sign blob + cert. Syft SBOM (SPDX JSON). SHA256SUMS aggregate.

### 7.7 Acceptance gates (Phase 7)

- A trivial PR triggers all `pr` jobs; all green; preview URL posted; manual visit confirms 200 + security headers.
- Merge to main triggers production deploy; `https://azath.sh` returns 200 with full security header set; install worker deploy succeeds.
- Tag `v0.5.0-test.1` triggers release workflow; GH release marked pre-release; all 10 binaries attached + signatures + SBOM; R2 mirror populated under `releases/v0.5.0-test.1/`; Homebrew + Scoop PRs are drafts; Docker images tagged `0.5.0-test.1` but `latest` unchanged.

---

## 8. Go CLI — fully implemented (no stubs)

### 8.1 `cmd/azath/main.go`

Cobra root + every subcommand wired:

```
init scan scan-all check watch version mcp login push compliance policy audit config patterns
```

Each subcommand in `internal/cli/cmd_<name>.go`. Global flags: `--format`, `--config`, `--no-color`, `--verbose`, `--profile`, `--json`.

### 8.2 Scanner consolidation
- Keep `internal/scanner/engine.go` (worker pool + atomic metrics + progress).
- Delete `scanner.go` and `pool.go` once their unique capabilities are merged in. Validator confirms `git ls-files internal/scanner/scanner.go internal/scanner/pool.go` is empty.

### 8.3 License manager consolidation
- Keep `internal/licensing` (RSA/ECDSA signing). Delete `internal/license`. Migrate any unique helpers across.

### 8.4 Severity type unification
- Canonical `internal/scanner/severity.go`. `internal/theme` consumes it as a parameter.

### 8.5 Features that previously had stubs — fully implemented now (no deferral)

| Feature | Implementation |
|---|---|
| OS keychain (cloud/auth.go) | `github.com/zalando/go-keyring` with AES-GCM file fallback when keyring is unavailable (e.g. headless Linux). File location: `~/.azath/credentials.enc`, key derived from machine-id; chmod 0600. Unit + integration tests. |
| Cryptographic license validation | Ed25519. Embed public key (`internal/licensing/pubkey.pem`) via `go:embed`. Private key only in CCI `azath-signing` context. License file is JSON `{payload, signature}`, signature over canonical JSON of payload. |
| Online license validation | Implement against the licensing endpoint `https://api.azath.sh/v1/license/validate`. The endpoint itself: implement a Cloudflare Worker at `api.azath.sh/license/*` backed by D1 (declared in TF, see 8.5.a). |
| Document scanning (PDF/DOC/XLS) | Use `github.com/ledongthuc/pdf` for PDF; `github.com/nguyenthenguyen/docx` for DOCX; `github.com/xuri/excelize/v2` for XLSX. Each format extracts text → feeds the scanner pipeline. Tests with golden documents under `testdata/docs/`. |
| AWS credential revocation | AWS SDK v2: `iam.UpdateAccessKey(Status=Inactive)`. Requires the caller's own AWS creds; documented as "remediation runs in your AWS account, not ours." Tests with localstack. |
| Slack token revocation | `auth.revoke` API call. Tests with httptest. |
| GitHub token revocation | `DELETE /applications/{client_id}/token`. Tests with httptest. |
| Compliance finding collection / metrics | Wire to scanner result store; deterministic counts/severity breakdown; golden file tests for each framework (SOC2, ISO 27001, GDPR, PCI-DSS, HIPAA, NIST CSF). |

8.5.a — D1 for license API: declared in `opeyemi/infra/cloudflare/projects/azath/main.tf` via existing `modules/d1`. Schema migrations in `azath/workers/license-api/migrations/`. Worker code in `azath/workers/license-api/`.

### 8.6 Acceptance gates (Phase 8)
- `azath --help` lists all 14 commands.
- Every subcommand has at least one E2E test.
- Coverage ≥70% overall, ≥90% on `scanner`, `licensing`, `policy`, `remediation`.
- `go vet` + `staticcheck` clean.
- No `TODO`, `unimplemented`, `not yet supported`, or `panic("stub")` in tracked Go files outside `testdata/`.

---

## 9. CircleCI Contexts (no values in any file)

### `azath-cloudflare`
- `CLOUDFLARE_API_TOKEN` — wrangler + R2 + KV
- `CLOUDFLARE_ACCOUNT_ID`
- `HCP_TF_TOKEN` — for the `release-bump-tf-var` job

### `azath-github`
- `GITHUB_TOKEN` — release create
- `GITHUB_USER` — GHCR login
- `TAP_GITHUB_TOKEN` — homebrew tap + scoop bucket PRs

### `azath-registry`
- `DOCKERHUB_USER`
- `DOCKERHUB_TOKEN`
- `GHCR_TOKEN`

### `azath-signing`
- `COSIGN_PRIVATE_KEY`
- `COSIGN_PASSWORD`
- `LICENSE_SIGNING_PRIVATE_KEY` (Ed25519, used for offline license issuance — only used when the license-issuance service runs in this pipeline; if license issuance is separate, this lives in that pipeline only)

The validator runs `grep -rE "(api[_-]?key|secret|token|password)\s*[:=]\s*[\"'][^$\\{]" .circleci/ wrangler*.jsonc next.config.* infra/` after every PR; non-empty = fail.

Existing CCI context values may be retrieved by CLI at execution time:
- `circleci context list github/BabalolaBrainiac`
- `circleci context show github/BabalolaBrainiac azath-cloudflare` (lists var names; values masked)

If a context doesn't yet exist, the human creates it (UI or `circleci context create`); secondary LLM populates vars from the dashboard or a local password manager. Claude never prints retrieved secret values.

---

## 10. GitHub Actions Cleanup

Delete:
- `.github/workflows/pr.yml`
- `.github/workflows/release.yml`
- `.github/workflows/nightly.yml`
- `.github/workflows/update-taps.yml`

Keep:
- `.github/actions/azath-scan/` (composite action consumed by external repos via `BabalolaBrainiac/azath@vX.Y.Z`).

Validator: `ls .github/workflows/ 2>/dev/null` empty; `.github/actions/azath-scan/action.yml` exists; README badge swapped to CCI.

---

## 11. Secret Hardening & Gitignore (`azath` repo)

### 11.1 `.gitignore` (additions, append to existing)

```gitignore
# Credentials anywhere in tree
**/.env
**/.env.*
!**/.env.example
**/*.pem
!**/testdata/**/*.pem
!internal/licensing/pubkey.pem
**/*.key
!**/testdata/**/*.key
**/*credentials*.json
**/*service-account*.json
**/secrets.yml
**/secrets.yaml
**/secrets.json

# Agent / assistant artifacts
.claude/
.cursor/
.aider*
.windsurfrules
.continue/
.codeium/
.openhands/
AGENTS.md
CLAUDE.md
CLAUDE.local.md
.agent/
agent-logs/

# Build / coverage / profiling
coverage.out
coverage.html
profile.out
*.prof
/bin/
/build/
/dist/

# Wrangler
.wrangler/
.dev.vars
**/wrangler.jsonc.local

# CircleCI local
.circleci/local.env

# OpenNext
.open-next/

# Test results
playwright-report/
test-results/
```

### 11.2 Existing secret-like file cleanup

- `test_secret.js` at repo root → move to `testdata/secrets/test_secret.js`. Replace any UUID-shaped or real-looking value with `example-do-not-use`.
- Run `azath self-scan` after move; validator confirms zero findings outside `testdata/`.

### 11.3 Pre-commit + CI self-scan

`scripts/pre-commit.sh` and the `security-scan` CCI job both run `azath scan-all --exclude testdata/ --exit-code-on-finding`.

### 11.4 Mirror rule in `opeyemi/infra` repo

Same `.gitignore` additions (agent files + credential patterns). Plus:

```gitignore
# Terraform local
*.tfstate
*.tfstate.backup
.terraform/
.terraform.lock.hcl  # exception: COMMIT this file (lock; not secret) — remove this line if you want to commit
backend-config.hcl
*.tfvars
!*.tfvars.example
crash.log
crash.*.log
```

(The repo already has these — confirm.)

---

## 12. Testing Buildout (extensive, edge cases explicit)

### 12.1 Per-package matrix (azath repo)

| Package | Required test types |
|---|---|
| scanner (engine) | unit + benchmark + fuzz on `Scan`, `ScanReader` |
| scanner/patterns | unit, table-driven; every pattern: positive + negative + near-miss + base64 variant + hex variant + URL-encoded variant |
| scanner/validators | unit + property tests (`testing/quick`) for Luhn, JWT |
| scanner/entropy | unit + fuzz on input bytes |
| config | unit + golden files (YAML/JSON/TOML/INI/XML/.env) |
| git | integration: real `git init` in `t.TempDir()`; cases: no commits, detached HEAD, conflict markers, very large staged diff |
| cloud | unit + `httptest` mock backend |
| auth | unit (SAML 2.0 + OIDC parsers against golden assertions) |
| compliance | golden file per framework |
| audit | append-and-verify HMAC chain, CEF + LEEF format checks |
| features | tier gate matrix, ErrFeatureRequiresTier path |
| formats | SARIF 2.1.0 schema-validated output (JSON Schema) |
| licensing | sign + verify, expiry, tamper, wrong key, missing payload |
| logging | level filtering, structured fields |
| mcp | integration: spawn server, JSON-RPC tool calls, cancellation |
| onboarding | per-tier text |
| output | golden snapshots per theme |
| policy | rule eval edge cases: nil, empty, conflicting, deeply nested |
| profiler | smoke: start/stop, output file exists, non-empty |
| remediation | state machine: every transition + every provider (AWS/Slack/GitHub/Jira/Webhook) |
| telemetry | opt-in default off, path sanitization correctness |
| theme | color mapping |
| tier | gate matrix |
| tui | bubbletea model transitions (snapshot) |
| version | ldflags injection (build with -ldflags, assert version) |
| watcher | integration: real temp dir, fsnotify events, debounce |
| cmd/azath | E2E: spawn binary, assert stdout/stderr/exit code, every subcommand |
| workers/install-router | vitest + miniflare, every route |
| web | vitest unit + Playwright E2E |

### 12.2 Edge cases (explicit, not "etc.")

- Empty files, single-byte files, files >100MB (streaming), trailing-newline-missing, mixed LF/CRLF/CR.
- Binary files (PNG header, ELF, PE) — must skip with no false positives.
- Files with patterns inside comments, string literals, multi-line literals, heredocs.
- Unicode: secrets containing non-ASCII chars (Greek, Cyrillic, Han); filenames with emoji/RTL/BiDi/zero-width chars.
- Symlinks (followed by config) vs not; broken symlinks; symlink loops; hardlinks.
- Files inside `.git/` excluded by default.
- Deeply nested directories (>30 levels), very wide directories (>20k files), permission-denied dirs.
- Race: scan-while-mutating; watcher restarts mid-write.
- Cancellation: `ctx.Done` mid-scan; worker pool drains; no goroutine leaks (`uber-go/goleak`).
- False positives by spec: UUIDs (v1/v4/v7), Git SHAs, base64 of small inputs, color hex codes (`#RRGGBB`), MAC addresses, timestamps.
- True positives at boundaries: secret as first byte of file; secret as last byte without trailing newline; secret split across UTF-8 boundary; secret containing the file's path separator chars.
- Config: missing config (defaults), malformed YAML (line + col in error), conflicting CLI vs config (CLI wins, logged at debug).
- Git: detached HEAD, empty repo, only-binary diff, merge-conflict markers in staged file.
- Install worker: malformed paths, double-encoded URLs, very long paths (>4KB), embedded NUL.

### 12.3 Coverage targets

- Overall ≥70%.
- `scanner`, `licensing`, `policy`, `remediation`, `workers/install-router` ≥90%.
- Fuzz: each fuzz target runs 60s on PR, 10m nightly, no new corpus crashes.

---

## 13. Execution Sequence

```
[infra]   1. Create HCP TF workspace `azathsh` (org babalolaope), bind workspace vars (Sec 2).
[infra]   2. Add `modules/worker-routes-only/` module.
[infra]   3. Update cloudflare/projects/azath/{backend,workers,dns,main}.tf for split + cloud{} block + web_frontend module + KV namespace + D1 + remove Vercel records.
[infra]   4. Run `terraform plan` → expect additions + Vercel record deletions.
[infra]   5. Human runs `terraform init -migrate-state`, then `terraform apply`.
[azath]   6. .gitignore expansion (Sec 11).
[azath]   7. Move test_secret.js into testdata/secrets/; sanitize value.
[azath]   8. cmd/azath/main.go + internal/cli/* subcommand wiring; scanner/license/severity dedup.
[azath]   9. Implement every previously-stubbed feature (Sec 8.5).
[azath]  10. workers/install-router/ full implementation + tests.
[azath]  11. workers/license-api/ (D1-backed) full implementation + tests.
[azath]  12. web/ — OpenNext adapter, wrangler.jsonc, next.config.ts headers, SEO completion.
[azath]  13. .goreleaser.yml — keypair cosign signing, multi-OS matrix, dist persistence.
[azath]  14. .circleci/config.yml — full workflows (pr/main/release/nightly).
[azath]  15. Delete .github/workflows/* (keep .github/actions/azath-scan/).
[azath]  16. Update README badges and install instructions.
[ccci ]  17. Create CCI contexts azath-cloudflare, azath-github, azath-registry, azath-signing; populate vars (no values in repo).
[azath]  18. Open PR → validator runs `pr` workflow → preview deploy live.
[azath]  19. Merge to main → validator runs `main` workflow → production live.
[azath]  20. Human tags v0.5.0-test.1 → release workflow → GH prerelease, R2 mirror, draft Homebrew/Scoop PRs, Docker test tag.
[ops  ]  21. Validate end-to-end: `curl -sSL https://azath.sh/install.sh | sh` on clean macOS/Linux/WSL VMs; verify SHA256; verify binary `azath version` matches tag.
```

Steps 1–5 are blocking for 12, 18–20. Step 8 unblocks 9–14. Steps 10, 11, 12 can run in parallel after 8.

---

## 14. Validator Workflow (Claude's role)

Per PR, before approving advance:

1. **Boundary check.** `git -C azath ls-files | grep -E '\.tf$|\.tfvars$' || true` — must be empty. `git -C opeyemi/infra ls-files | grep -E '\.(go|tsx?|jsx?)$' | grep -v scripts/ || true` — must be empty.
2. **Hardcode check.** `grep -rE "(api[_-]?key|secret|token|password)\s*[:=]\s*[\"'][^$\\{]" .circleci/ web/wrangler.jsonc workers/*/wrangler.jsonc next.config.* cloudflare/projects/` returns empty.
3. **Stub check.** `grep -rnE "TODO|FIXME|unimplemented|stub|not yet supported|panic\\(\"stub\"\\)" --include='*.go' --include='*.ts' --include='*.tsx' . | grep -v testdata/ | grep -v _test.go` — must be empty.
4. **Emoji check.** `grep -rPn '[\x{1F300}-\x{1FAFF}]|[\x{2600}-\x{27BF}]' . --include='*.go' --include='*.ts' --include='*.tsx' --include='*.md' --include='*.yml' --include='*.yaml'` — must be empty (testdata/ excluded).
5. **Static analysis.** `go vet ./...`, `staticcheck ./...`, `gofmt -l .`, `golangci-lint run`, `cd web && npm run lint`.
6. **Tests.** `make test`, `make test-race`, `make coverage`. Enforce per-package thresholds in 12.3.
7. **Secret scan.** Snapshot build then `./bin/azath scan-all --exclude testdata/`; zero findings.
8. **CI dry-run on release phases.** `goreleaser release --snapshot --skip=publish` succeeds for tag-shaped commits.
9. **Terraform.** `terraform fmt -check -recursive`, `terraform validate`, `terraform plan` clean (no drift).
10. **Phase exit report.** Validator posts a 5–10-line PR comment summarizing checks run, passed, deferred (with link to follow-up), and any caveats.

If any check fails: comment file:line + fix instruction. Phase does not advance.

---

## 15. Open Decisions

Answer before kicking off (capture answers in the first PR description):

1. Confirm CircleCI context name set: `azath-cloudflare`, `azath-github`, `azath-registry`, `azath-signing`. Or consolidate to one?
2. Apex canonicalization: `azath.sh` canonical, `www` 301-redirect; or both as separate canonical domains? Default: apex canonical.
3. Preview deploy domain: `*.workers.dev` (default) or `pr-N.staging.azath.sh` (requires wildcard custom domain in TF)?
4. R2 bucket finalization: `azath-binaries` (prod) + `azath-binaries-staging` (dev) — confirm these names match what's already in TF state.
5. Cosign mode: keypair (assumed; supports CircleCI cleanly) vs keyless OIDC via GitHub. Default: keypair.
6. License-issuance pipeline: separate repo or under `workers/license-api/` in azath? Default: in azath.
7. Old HCP workspace `cloudflare-azath-prod`: archive after 7 days post-cutover, then delete? Default: yes.
8. Homebrew tap location: `azath/homebrew-azath/` subdirectory (current) or separate `BabalolaBrainiac/homebrew-azath` repo (cleaner)? Default: separate repo for cleaner `brew tap` UX.
9. Confirm `-test.N` suffix policy. Alternative: `-rc.N`, `-beta.N`. Default: `-test.N` per kickoff.

---

End of plan v2.
