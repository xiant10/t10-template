# Changelog

What each release of the template changes, newest first, and what a project must do when `make template-update` brings it in. `make template-update` merges the latest release, `v<x.y.z>`, and prints the part of this file it added.

Releases are git tags on the template; how to make one, and how a project takes it, is [`docs/template-updates.md`](docs/template-updates.md). A change that needs nothing from a project bumps the last number; one that asks a project to do something bumps the middle one and says what under **In a project**.

## v0.16.0 (Dec 4, 2026)

- **t10-modkit v0.9.0**, with **`ontology/search`**: a search's filter, sort, cursor and free text, compiled to SQL over a module's map of properties to columns (`search.Compile`) or run over rows in memory (`search.Rows`), in the same order: by the sort property, then by ID, both in the sort's direction. A module no longer writes its own paging.
- **The scaffold's example shows the current ontology:** `note.edit` declares `When` its note is open; the note's state moves by `Transitions` (`archive`, and `reopen`, which only people take); `note.archive` became `note.move`, whose `to` picks a step; one `facts` function feeds `View` and the search, which uses `search.Rows`. So `make contract` on a new module runs the suite's when, open-values and transition checks instead of skipping them.
- **New modules keep drafts and undo entries in their database:** `main.go` makes their tables in the module's schema and uses `proposals.Postgres` and `undo.Postgres`, so a draft outlasts a restart.
- **The ontology conformance suite** (`platform/tests/ontology/`) first checks that `ontology.conformance.json`'s `forbidden`, `wrong_state` and `apply` fixtures fit, and names the fixture, its record and the rule it breaks when one doesn't.

**In a project:** in each module, `go get github.com/xiant10/t10-modkit@v0.9.0 && go mod tidy` in `modules/<id>/src/`, then `make contract MODULE=<id>`: a fixture the new first check names is one that only passed by chance before. Existing modules keep working as they are. To drop a module's own search code, replace its filter, sort and cursor with `search.Rows` or `search.Compile` ([`docs/module.md`](docs/module.md#model-its-ontology)), and a module still on the memory stores moves to `proposals.Postgres` and `undo.Postgres` as the scaffold's `main.go` does.

## v0.15.0 (Dec 3, 2026)

- **t10-modkit v0.8.0** (`T10_MODKIT` in `platform/foundation/versions.env`, which `make new-module` writes into a new module's `go.mod`). Since v0.6.1 the ontology library:
  - **says what would fit when it refuses a call:** a parameter error names the `allowed` values or the format `expected`, a stale revision the current `revision`, and an unknown type, action or property the known ones. A generated tool's error keeps its first line, `code: message`, with these details after it inside `<module_record>`;
  - **lets an action declare what it needs and offers:** `When` (a core enum property's values it needs, refused as `wrong_state` with `needs`) and `Open` (the values of a parameter open on this object now, listed on its action entry and enforced);
  - **declares lifecycles as transitions:** a type's `Transitions` of an enum property, in code or a tenant layer, and a parameter with `Transition: "<property>"` that picks one. The library offers only those open from the object's state, checks after apply that the property ended at the transition's `to`, and keeps one marked `Agent: ontology.Never` away from agents;
  - **serves a tenant layer that breaks a rule without the broken parts**, marked `partial`, instead of failing every call for that tenant, with `Options.Report` to log them and `CheckTenant` to refuse such configuration when it's saved.
- **The ontology conformance suite** (`platform/tests/ontology/`, which `make contract` runs) is the workspace's current one. It checks all of the above, and now also that a `label` parameter's values leave the object's enum properties the same.

**In a project:** in each module, `go get github.com/xiant10/t10-modkit@v0.8.0 && go mod tidy` in `modules/<id>/src/` (`make check` warns about each module behind). Then `make contract MODULE=<id>` for each. A parameter whose value decides where an enum property ends up, such as the stage a deal moves to, is no longer a `label`: declare the lifecycle as `Transitions` and the parameter as `Transition: "<property>"`, raise the module's ontology version and re-pin `ontology.json` ([`docs/module.md`](docs/module.md) and the workspace's `guides/use-the-ontology.md`). A module whose tenants save configuration that becomes its tenant layer calls `ontology.CheckTenant` when it's saved.
## v0.14.8 (Dec 3, 2026)

- **CI doesn't run `make smoke`'s Workbench browser check** (`.github/workflows/t10-template.yml`: `make verify SMOKE_UI=0`). It's for `make verify` and `make smoke` on a machine; v0.14.7's CI run timed out in it although it passes locally, with or without a module.
- When that check fails, it now says which step (opening From a template, picking Software delivery, naming it, going on to Teammates) and what the page showed.

**In a project:** nothing. A project's `ci.yml` that runs `make verify` itself, rather than calling `t10-template.yml`, adds `SMOKE_UI=0`.

## v0.14.7 (Dec 3, 2026)

- **`make smoke` checks Workbench in a real browser** (`platform/foundation/hooks/smoke.py`, on local): it signs in as the bootstrap admin, draws the tenant's home, and opens New work group from a template through to its Teammates step, which must offer an agent; it cancels there, so it makes nothing, and fails on any JavaScript error. It runs `workbench-ui.cjs` in Playwright's image (`mcr.microsoft.com/playwright:v1.49.1-noble`, by digest) with `--network host`, so nothing needs installing; the first run pulls about 2 GB. `SMOKE_UI=0` skips it.
- Until now `make smoke` only asked Workbench for `/readyz`: v0.14.6's Teammates fix, for one, had no check that a person would see it.

**In a project:** nothing. `make verify` runs it from here on; a machine without `--network host` (Docker Desktop before 4.34 on macOS) sets `SMOKE_UI=0`.

## v0.14.6 (Dec 3, 2026)

- **Tenants can build agent teammates on Ti** (`platform/foundation/agent-routes.json`: `tenant_agents.teammates`). Without it, Workbench's New work group stopped at Teammates with "This tenant has no agent that can be a teammate", because no agent allowed them.
- **Server pins** are unchanged: v0.14.5's are still each foundation image's `latest`.

**In a project:** a deployment that's already running keeps the agent catalog it published first. Take this with `make routes-publish` (on a server, with its `ENV`), then check that New work group's Teammates step offers "In t10". A project whose `site/agent-routes.json` overrides Ti's `tenant_agents` adds `"teammates": true` there.

## v0.14.5 (Dec 3, 2026)

- **Server pins** (`platform/foundation/config/server/versions.env`) are Dec 3's `latest`, which has:
  - collab's work groups and team hand-offs, with a team's lifecycle;
  - workflow branches: a stage may go on to one of several ways, each with a "when", and the holder picks one when passing;
  - Workbench's workflow editor on a page of its own, which flags a stage that would cross to another way;
  - a task's stage shown more clearly;
  - agent teammates on Ti that write and send again.
- **The automations component sends collab its run results** (`RUN_RESULTS: collab=http://t10-collab:8082`): how each firing about a collab item ended goes back to collab, which shows a stalled agent on the task.

**In a project:** nothing. A server override of a foundation image in `site/config/server/versions.env` keeps its old pin; remove it to take these.

## v0.14.4 (Nov 30, 2026)

- **OpenSpec, for planning a change as specs before code.** `openspec/` holds a project's specs and changes and is the project's own (`lib.OWNED`), shipped empty with a starting `config.yaml` that says which paths a change may touch. The skills for Claude Code (`/openspec-propose`, `/openspec-apply-change`, `/openspec-archive-change` and the rest) are the template's, in `.agents/skills/` with links from `.claude/skills/`, from OpenSpec 2.2.0. How to use it is [`docs/openspec.md`](docs/openspec.md).

**In a project:** nothing. To use the skills, `npm install -g @fission-ai/openspec@2.2.0` (Node 20.19 or newer), and add the project's own context to `openspec/config.yaml`.

## v0.14.3 (Nov 30, 2026)

- **`make lint` passes again.** Two lines from v0.14.1, `make check`'s fresh-checkout warning and `make new-module`'s next steps, were longer than ruff's 170 characters. What they print is unchanged.
- **Running `make test-template` on macOS with Docker Desktop:** the tests make their projects under `TMPDIR`, which is in `/private/var/folders`, a folder Docker Desktop doesn't share by default. sops then runs in a container that sees an empty folder, and the secrets tests fail with `could not read config file: open site/secrets/.sops.yaml`. Run it as `TMPDIR=~/<a folder> make test-template`, or share `/private/var/folders` in Docker Desktop.

**In a project:** nothing.

## v0.14.2 (Nov 30, 2026)

From a project's first module with undoable actions:

- **The scaffold's conformance fixture works once a module has an undo action.** `ontology.conformance.json`'s `out_of_scope` token is `person@usr_other:`, another person without permissions, instead of `person:`, the same person without them. The undo and Done for you lists are each person's own, so with an `undo` case the suite failed "GET /v1/undo lists another person's undo" and "GET /v1/done lists another person's entry". The scaffold's notes have no undo action, so the checks were skipped and this never showed.
- **`module.md`** says which fixtures the suite applies without an `Idempotency-Key` (`forbidden`, `wrong_state`, `apply`, `undo.dependent`), so they can't be `undoable` actions, and how to name an `undo.dependent` for an action that creates a record (`$newest:<type>`).

**In a project:** nothing for modules made from now on. A module made earlier whose fixtures name an `undo` action sets `out_of_scope` to `person@usr_other:` in its own `src/ontology.conformance.json`, which `make template-update` doesn't touch.

## v0.14.1 (Nov 30, 2026)

What a first project made from the template ran into:

- **`make doctor` checks buildx.** A module's Dockerfile uses `RUN --mount`, which needs BuildKit and so the buildx plugin; without it `make test` failed at the first build with a message about BuildKit. Doctor now fails with how to install it.
- **`make fmt`** runs gofmt on each module in Docker, which `make test`'s first step demands.
- **`make update-ontology`** writes `src/module/ontology.json` from a module's code, in Docker: `UPDATE_ONTOLOGY=1 go test` never reached the container `make test` runs in.
- **`make check` on a fresh checkout** warns, instead of failing, that local's secrets don't exist yet: `make up` makes them.
- **`module.md`** has "Replacing the example": the five files that name the scaffold's notes, and what the conformance fixtures must satisfy (`person` is an administrator, `search.expect` is a total, `$first:` follows the default sort).
- **`make new-module`** names those files and the new commands in its next steps.

**In a project:** nothing. Install buildx if `make doctor` says so.

## v0.14.0 (Nov 29, 2026)

- **`T10_MODKIT` is `v0.6.1`**, with the foundation's ontology work since `v0.3.1`:
  - **More generated tools:**
    - `<id>_links` pages one link;
    - `<id>_activity` answers the person's open drafts and what agents did for them;
    - `<id>_withdraw` undoes what an agent applied, or drops a draft.
  - **Richer answers:**
    - `<id>_get` carries each link's `total` and first objects;
    - every answer carries `titles` for its references;
    - `<id>_search` takes free text `q` (a type's `TextSearch`) and answers a `total`;
    - `<id>_describe` answers `tool_prefix`;
    - properties may carry a `description`, and tenant properties a `variant` (`VariantBy`).
    - An agent's search lists only the actions allowed now.
  - **Act without asking:** an agent whose grant holds `<id>:apply` applies a `propose` action with `<id>_act`, with no draft, while the person has turned the module on under Workbench's Settings. auth-server drops `<id>:apply` from the chain otherwise. `<id>_act` is listed whenever an action isn't `never`, and `_describe` marks `agent_applies`. The manifest lists `auto_apply`, and the module answers `GET /v1/done` (Workbench's Done for you) and `GET /v1/undo`, which name the agent. The undo store gains `ontology_done`, a migration the module runs at start.
  - **Fixes:**
    - tool results are the `<module_record>` text alone, with no `structuredContent`, which Claude Code showed in its place;
    - `module.Fake` accepts `Bearer agent-read` and `Bearer agent-apply`.
- **The runtimes hold collab's ontology grants.** Ti, agent-pi, t10-automations and t10-livekit-agent request `work:propose`, `work:act` and `work:apply`, as the foundation's `clients.yaml` does, so their `work_*` ontology tools work. Ti and automations keep `work:write` and `work:send`; agent-pi and livekit drop `work:write`, as in the foundation. The same goes for `GRANT_ACTIONS` in Ti's and agent-pi's Compose service.
- **`make check`** knows the new tools:
  - `<id>:read` for `_links` and `_activity`;
  - `<id>:propose` for `_withdraw`;
  - `<id>:act` for `_act` when an action is `undoable` or the agent block holds `<id>:apply`.

  `make contract` skips calling `<id>_act` when the catalog has no `<id>:act`.
- **`make contract`'s ontology suite is the workspace's at `3a58b3d`**, with checks for links, `total`, lean actions, withdraw, and, given `tokens.agent_apply`, auto-apply and `/v1/done`. The scaffold's `ontology.conformance.json` names `agent-apply`.
- **Server pins** (`platform/foundation/config/server/versions.env`) are Nov 29's `latest`, which has the above, Claude through ai-gateway-llm's `/v1/messages`, and collab's ontology.

**In a project:**
- In each Go module's folder, run `go get github.com/xiant10/t10-modkit@v0.6.1 && go mod tidy`; `make check` warns while it's behind. Then run `make test`. A module with `TestOntologyIsPinned` may need `make update-ontology` if it adopts descriptions or variants.
- Add `"agent_apply": "agent-apply"` to `tokens` in a module's `src/ontology.conformance.json` for the new `make contract` checks.
- A module that wants assistants to apply its `propose` actions without asking adds `<id>:apply` and `<id>:act` to its catalog's `agent` block. Without them its actions stay drafts, and Workbench's switch for it changes nothing.
- A server override of a foundation image in `site/config/server/versions.env` keeps its old pin; remove it to take these.

## v0.13.1 (Nov 27, 2026)

- **`T10_MODKIT` is `v0.3.1`**: running a module alone, `Bearer person@<user>[:<perms>]` is another person in the same tenant. A module whose records are each person's own, such as a sales rep's book, names it as the suite's out-of-scope token, since `person:` is the same person without permissions.
- **`make contract`'s ontology suite skips the `undo_conflict` check when `undo` has no `dependent`**: for a module where nothing can depend on its undoable action. It used to fail. `platform/tests/ontology/` is the workspace's suite at the commit `SOURCE` names.

**In a project:** nothing is required. A module may move to `v0.3.1` with `go get github.com/xiant10/t10-modkit@v0.3.1 && go mod tidy` in its folder when it needs the new token; `make check` warns while it's behind.

## v0.13.0 (Nov 27, 2026)

- **`T10_MODKIT` is `v0.3.0`**, with the ontology's review fixes:
  - an action's `Idempotency-Key` is claimed before the action runs, so two requests with one key never both apply it: the second answers 409 `request_in_progress`. A key covers the module, so the same key on another action is 409 `idempotency_conflict`;
  - a draft keeps its object's revision, and confirming it after the object changed is 409 `stale_revision`, with the draft left open;
  - an undo that was interrupted can be run again;
  - an apply or undo answer leaves out the object when its descriptor can't be read, and `AddObject` refuses a sensitive or undeclared `DefaultSort`.

  `undo.Postgres` and `proposals.Postgres` gain migrations, which run with the module's own on start.
- **The scaffold's `ontology.conformance.json` names `agent_read_only`** (`agent-read`, an agent whose grant holds only `<id>:read`), so `make contract` checks that `_propose` needs `<id>:propose`. Without it, that check skips.

**In a project:** in each module in `modules/<id>/src/` that serves an ontology, run `go get github.com/xiant10/t10-modkit@v0.3.0 && go mod tidy`, and add `"agent_read_only": "agent-read"` to the `tokens` in its `ontology.conformance.json`. A module with an `undoable` action must write its compensating change at most once per `Undoing.ID` in `Revert`, and answer `ontology.ErrUndone` when it already did. A module that implements `ontology.UndoStore` or `ProposalStore` itself, instead of using `undo` and `proposals`, follows the new methods in t10-modkit's v0.3.0 release notes. Check with `make test MODULE=<id>` and `make contract MODULE=<id>`. A module without an ontology needs nothing; `make check` warns while it requires an older t10-modkit.

## v0.12.1 (Nov 27, 2026)

- **`T10_MODKIT` is `v0.2.1`**, which fixes a crash in `v0.2.0`: a module running with auth-server panicked on every person's request, because `module.Auth` read the agent of a person's own token. `make verify`'s smoke test found it in CI. `v0.2.1` changes nothing else.
- **The scaffold's example pages by the cursor's sort value and ID**, not by finding the cursor's row again. A note that was edited, archived or hidden between pages made the next page start from the top and repeat the first. The comment shows the same condition in SQL. `TestSearchPagesByCursor` covers it.
- **`make contract`'s ontology suite reaches the module on Linux**, such as in CI: its container shares the machine's network there, since `host.docker.internal` doesn't reach a server that listens only on `127.0.0.1`. Docker Desktop keeps using `host.docker.internal`. In `v0.12.0` every suite check failed with `fetch failed` on Linux.
- **`make contract`'s ontology suite calls the agent tools over MCP**, as an agent does: they must be listed the same with no token and an agent's, answer inside `<module_record>`, leave never-tier actions out of describe and refuse to draft them, mask every sensitive value, refuse a filter or sort on one, and need their grant action. Checks a module has nothing for (no sensitive property, no never-tier action) skip and say so. `platform/tests/ontology/` is the workspace's suite at the commit `SOURCE` names.

**In a project:** in each module in `modules/<id>/src/` that requires t10-modkit `v0.2.0`, run `go get github.com/xiant10/t10-modkit@v0.2.1 && go mod tidy`; `make check` warns about one that doesn't. Nothing else is required. A module whose search was copied from the scaffold's before this release should page the same way. A module whose tools mask sensitive values only in their descriptions, not in their answers, now fails `make contract`.

## v0.12.0 (Nov 26, 2026)

Modules are ontology-first: a new module declares its records and actions as an ontology, which t10-modkit serves to apps and agents, and the gates check it against the t10 workspace's ontology contract.

- **The scaffold serves an ontology.** `ontology.go` declares an example object type, `note` (private to its author until shared, kept in memory), and three actions agents may draft, `note.create`, `note.edit` and `note.archive`, and `m.NewOntology` serves them beside `module.Module`: the descriptor at `/v1/ontology`, the object, action, undo and proposal routes, and the `<id>_describe`, `_search`, `_get` and `_propose` tools. The manifest lists the `ontology` feature. The pack has `module/ontology.json`, the published core, which `TestOntologyIsPinned` keeps equal to the code (`UPDATE_ONTOLOGY=1` writes it), and the catalog's `agent` block gains `<id>:propose`. `T10_MODKIT` is `v0.2.0`, which has `NewOntology`, `Caller.Agent`, the manifest's `features`, and generated tools that answer `invalid_arguments` to a missing required argument.
- **`make contract` runs the ontology conformance suite** when the module's manifest lists `ontology`: the workspace's `contracts/ontology/` suite, copied in `platform/tests/ontology/`, in `NODE_IMAGE` (`node:24-alpine`, pinned by digest in `versions.env`), with the fixtures the module's `ontology.conformance.json` names. A module whose manifest doesn't list it skips the suite and says so.
- **`make check` fails when a generated tool's grant action isn't in the catalog's `agent` block**: `<id>:read`, `<id>:propose`, and `<id>:act` when `module/ontology.json` has an `undoable` action, naming the tool and the action.
- **`platform/docs/module.md` has "Model its ontology"**: the method (objects, links and actions first; core or tenant layer; derived values; tiers; private rows), sales as the worked example, and what each gate checks. `platform/tests/fixtures/sales-ontology.json` is that example as a descriptor, with a made-up example company's pack as its tenant layer, and `make test-template` runs the descriptor checks on it.
- **`make new-module` refuses an ID with a dash** for a module whose code is in the project, since its ontology's module name and action prefix take none. A module in its own repo may still have one.

**In a project:** nothing is required, and a module without an ontology keeps working: `make contract` skips the suite for it. To give an existing module in `modules/<id>/src/` an ontology:

1. `go get github.com/xiant10/t10-modkit@v0.2.0 && go mod tidy` in the folder.
2. Add an `ontology.go` declaring its records and actions over its own store (the scaffold's, `platform/scripts/scaffold/go/ontology.go`, shows how), and call it after building the `module.Module` in `main.go`; the manifest then lists the feature.
3. Add `<id>:propose`, and `<id>:act` if an action is `undoable`, to the `agent` block of `module/permissions/<id>.yaml`.
4. Add `module/ontology.json` with a test like the scaffold's `TestOntologyIsPinned`, and `ontology.conformance.json` naming its fixtures.

Then `make check`, `make contract MODULE=<id>` and `make verify`.

## v0.11.0 (Nov 26, 2026)

The template's Go kit is gone: what every module answers comes from t10-modkit, a public Go module, imported by tag (upstream U16). A module's image builds from its own folder, with no copy of anything beside it.

- **Modules require `github.com/xiant10/t10-modkit` at `T10_MODKIT`** (`platform/foundation/versions.env`, `v0.1.0`). `t10kit/module` is `github.com/xiant10/t10-modkit/module`, with the same API, built on t10-modkit's own packages; its account menu has no language or theme switch, since a person chooses both on the account page, as in every t10 app (`POST /frame/language` and `/frame/theme` still work). The verifier is t10-modkit's copy of auth-server's, kept equal by the t10 workspace's checks.
- **No `kit` build context.** The scaffold's `go.mod` has no `replace`, its Dockerfile builds on `golang:1.27.4-alpine` from its own folder, and Compose, `make alone`, `make test` and `make release` pass no `kit` context. The build stage has `git`, so a tag Go's proxy hasn't fetched yet still downloads; `go.sum` pins every hash.
- **`platform/kit/` is deleted**, and the docs point at t10-modkit's [`docs/api.md`](https://github.com/xiant10/t10-modkit/blob/main/docs/api.md). `make test-template` builds a scaffolded module instead of testing a kit, whose tests now run in t10-modkit's CI.
- **`make check` warns on a module behind the template's t10-modkit tag**, naming the module, both versions and the command that moves it.

**In a project,** for each `modules/<id>/src/` made before this release:

1. Change every import of `t10kit/...` to `github.com/xiant10/t10-modkit/...` (`t10kit/module` becomes `github.com/xiant10/t10-modkit/module`).
2. In its `go.mod`: set `go 1.27.4`, remove the `replace t10kit => ...` line and `t10kit v0.0.0` from `require`, then run `go get github.com/xiant10/t10-modkit@v0.1.0 && go mod tidy` in the folder.
3. In its `Dockerfile`: use `golang:1.27.4-alpine`, delete `COPY --from=kit . /kit/`, delete each `go mod edit -replace t10kit=/kit &&`, and add `RUN apk add --no-cache git` before `COPY go.mod go.sum ./` (or take the scaffold's, `platform/scripts/scaffold/go/Dockerfile`, keeping the module's own lines).
4. A module that set the menu's `Lang`, `Here`, `LanguageAction` or `ThemeAction` on a `frame.Menu` itself drops them.

Then `make verify`.

## v0.10.1 (Nov 21, 2026)

- **`make test-template` passes in a project with encrypted secrets.** Its throwaway copies kept the project's `site/secrets/.sops.yaml`, so they encrypted a server environment's secrets and five tests failed reading `site/secrets/prod.env` (from kuaidan-sales, whose CI failed once it committed `.sops.yaml`).

**In a project:** nothing.

## v0.10.0 (Nov 20, 2026)

What a review against kuaidan-sales's findings turned up: servers run pinned images again, `make test` runs a module's database tests, and the kit gives a module its own token and its tenants' members.

- **A server runs each foundation image by digest; local follows `latest`** (kuaidan-sales's finding 13). Since Nov 18 the foundation followed `latest` everywhere, though `design.md` said every image was pinned, so a server ran whatever was pushed last at its next pull. `versions.env` is now layered like settings, `config/<layer>/versions.env` after each part's own, and `foundation/config/server/versions.env` pins every foundation image as `sha-<commit>@<digest>` for dev and prod (auth-server at `sha-f1e0b06`, which starts without LiveKit, upstream U10 and U15, so without the `livekit` component auth-server no longer gets placeholder LiveKit values). `make check ENV=<env>` fails on a server image without a digest. `make pin ENV=prod WRITE=1` moves a server's pins to today's `latest` and never rewrites a line that follows `latest`. `POSTGRES_IMAGE` is pinned by digest too, and `lib.py version` takes the environment: `version ENV NAME`.
- **`make test` runs a module's database tests** (finding 17). It runs the `test` stage as a container beside a throwaway Postgres, with `TEST_DATABASE_URL` naming an empty database of the module's own, and prints how many tests skipped. The scaffold's test stage checks `gofmt`, compiles each package's tests with Go's caches, and is labelled `t10.test=run`; its `server_test.go` has `testDB(t)`, which skips without `TEST_DATABASE_URL`. A Dockerfile without the label is tested as before, while it builds. The kit's own tests check `gofmt` too.
- **`module.Service`: a module's own token, and its tenants' members** (findings 16, 26). `Auth.ServiceToken(ctx)` is the kit's cached, renewed service token, exported, for every client that calls as the module, and `Auth.Members(ctx, tenant)` reads a tenant's active members and their org units from auth-server. `Fake` answers both, for tests and `make alone`, so a module gets them from whichever `NewAccess` made: `access.(module.Service)`.
- **`make seed-demo` goes on when the sample accounts exist** (finding 12), so each part's hooks still run; `make verify` seeds twice to keep it so. Upstream U19 asks `authctl samples-add` to answer 0 then.
- **`NO_COMMIT=1 make template-update`** stops with the merge staged, so a project can commit it with the work its notes ask for (finding 18).

**In a project:**

1. A module in its own repo whose `versions.env` still says `latest` fails `make check` on a server: pin it to `sha-<commit>@<digest>` (`make pin ENV=prod` shows the digest for a public image). A foundation image the project overrode in `site/versions.env` no longer reaches its servers, since the template's server pins come after it: move that line to `site/config/server/versions.env` (or `site/config/local/versions.env` for this machine only), pinned by digest for a server. If `site/` set `LIVEKIT_*` for auth-server only to get past the placeholders, drop it.
2. For each `modules/<id>/src/Dockerfile` made before this release, replace its `test` stage with the scaffold's (`platform/scripts/scaffold/go/Dockerfile`, from `FROM build AS test` to the blank line before `FROM alpine`), and run `gofmt -w` on the module if `make test` names files. A database test that read its own variable, such as `SALES_TEST_DATABASE_URL`, reads `TEST_DATABASE_URL`. Until then, `make test` tests the module as before.
3. A module that gets its own service token, or reads `/v1/org/members`, can use `module.Service` instead.
4. A script that calls `lib.py version NAME` calls `lib.py version <env> NAME`.

Then `make verify`.

## v0.9.3 (Nov 19, 2026)

- **Speech recognition through ai-gateway-llm works on a project's provider** (kuaidan-sales's finding 11). The gateway's `stt` provider was DashScope at a fixed private address, `ws://10.212.15.97:9997/ws`, with a `DASHSCOPE_API_KEY` no secret gave it, so a module's voice through `/v1/audio/realtime` couldn't work. Its address is now `STT_WS_URL` in `foundation/config/ai-gateway-llm.env`, DashScope's realtime endpoint by default, and its key is a new optional secret, `SPEECH_API_KEY`, or `LLM_API_KEY` without one (the template's model provider is DashScope too).

**In a project:** nothing. One that patched `ws_url` in `platform/foundation/config/ai-gateway-llm/config.yaml` takes the template's file on conflict (`git checkout --theirs` it); a `site/config/ai-gateway-llm.env` that sets `STT_WS_URL` and a `secrets.json` entry giving ai-gateway-llm `DASHSCOPE_API_KEY` can stay, or go if they match the defaults. Set `SPEECH_API_KEY` with `make secrets-set` only when speech uses another key than the models.

## v0.9.2 (Nov 19, 2026)

- **`make smoke` expects a tool call only from an agent that has the modules' tools**: one whose `agent.json` lists an `mcpServers` URL ending `/mcp/modules`. A module agent another service calls, such as one that only extracts, has none, and with the scripted model failed "its tool call reached … through ai-gateway-tools" (from kuaidan-sales, whose `sales-capture` agent is one).

**In a project:** nothing. With `SCRIPTED=1`, such an agent is still checked to answer a turn.

## v0.9.1 (Nov 19, 2026)

- **`make test-template` passes in a project.** Its throwaway copies kept the project's `site/config/`, so a project that moved its ports or dropped a component failed `test_golden` and `test_tools_only` in CI. They start from the template's settings now (from kuaidan-sales, whose CI failed on every push since v0.9.0).

**In a project:** nothing. CI's `checks / template` job passes again.

## v0.9.0 (Nov 17, 2026)

What building a real module on the template turned up (kuaidan-sales's `site/docs/template-findings.md`, 1–10): a web app's sign-in works, it opens where Workbench sends it and looks like Workbench, sign-out ends every app, and `make smoke` signs in as a browser does. And a way for every project to report what it finds.

- **Web sign-in fixed** (finding 1). The kit sent `/auth/login` to `<issuer>/authorize`, which auth-server doesn't serve, so every web app's sign-in ended on a 404. It's `/v1/authorize` now, and `/auth/login` passes `tenant` on to it.
- **An app's home is `/t/<tenant>/`** (finding 2). Workbench and auth-server's Apps list open an app there, and the scaffold now routes it (`GET /t/{tenant}/{$}`), with its bare address sending a person to their tenant's. [`module.md`](docs/module.md#its-web-app) says so.
- **Notifications** (finding 3). The kit answers Workbench's bell, `GET /v1/notifications` and `POST /v1/notifications/read`: empty until a module sets `Module.Notifier`.
- **Pages that look like Workbench** (findings 4, 5). `t10kit/frame` is t10-modkit's frame (the rail, Apps list and account menu), and `t10kit/module` draws a page in it: `s.View(r, c)` reads the person's language, theme, name and Apps list from auth-server, `s.Page(w, r, v, module.Page{…})` draws the body inside the frame, and `module.Styles` is Workbench's tokens and base elements, light and dark. `Module.Sections` are the app's sections, served at `GET /v1/me/nav` and in the manifest's `app.nav`; the account menu's language and theme save through `POST /frame/language` and `/frame/theme`. `s.Token(r)` is the person's own token. The manifest gains `app.label_zh` (`Module.LabelZH`). The scaffold's placeholder page uses all of it.
- **Sign-out ends every app** (finding 6). `POST /auth/logout` now asks auth-server for a sign-out ticket and sends the browser on to end the sign-in and every t10 app's session, as the other apps do; auth-server returns it to the kit's `GET /signed-out`.
- **`PersonPage`** (finding 8): `Person` for a page a browser opens. One that isn't signed in, or whose session ended, goes to sign-in and back; one signed in to another tenant than `/t/{tenant}/` names signs in to that one, once.
- **Who sees an app** (finding 7). auth-server lists an app only for people holding one of its module's permissions, so the scaffold's catalog now has `<id>:use` and a `member` template granting it. Upstream U18 asks auth-server for an app every member sees.
- **`PORT_OFFSET`** (finding 9). One setting in `site/config/settings.env` moves every local port and `localhost` address the template and modules set, such as `PORT_OFFSET=10000` for a second project on the machine; `generated/<env>/ports.env` holds what it moved. `make alone` runs on a port free when it starts, instead of the local port + 10000, which could pass 65535 or clash with another project.
- **Browser sign-in in `make smoke`** (finding 10). For each module with `web`, it follows `/auth/login` through auth-server's `/v1/authorize` and sign-in page to the callback, and checks the app's `/t/<tenant>/` answers 200.
- **Reporting findings.** [`template-updates.md`](docs/template-updates.md#reporting-what-a-project-finds) says how a project writes down what it finds about the template, in `site/docs/template-findings.md`, which a new project starts with, and how the template takes it back.

**In a project:**

1. For each module with `web`: route its app's home at `GET /t/{tenant}/{$}` (see `platform/scripts/scaffold/go/server.go`), with `s.PersonPage` in place of `s.Person` on its pages, or `make smoke`'s new browser check fails. Optionally draw its pages with `s.View` and `s.Page`, list them in `Module.Sections`, and set `Module.LabelZH`.
2. If you patched `platform/kit/go/module/web.go` for the sign-in address or added a `Token` method, take the template's file on conflict (`git checkout --theirs platform/kit/go/module/web.go`): both are in the kit now. A frame copied into a module can go, for `t10kit/frame`. A module's own sign-out continuation to `/v1/signout` can go too: `/auth/logout` does it, and `?next=` is used only standalone.
3. If its app's users hold none of the module's permissions, add one they all get (as the scaffold's `<id>:use` and `member` template), or they won't see it in their Apps list.
4. If you moved local ports one by one in `site/config/local/settings.env` to run beside another project, you can replace them with `PORT_OFFSET` in `site/config/settings.env`.
5. Copy `site/docs/template-findings.md` from the template if you want the starter file (`git show template/main:site/docs/template-findings.md`); a project that already keeps one adds a **Status** column.

Then `make verify`.

## v0.8.1 (Nov 17, 2026)

A stable signing key on local, so `make reload` no longer breaks a module for minutes, and the last paths from before v0.7.0.

- **auth-server keeps its signing key on local.** `AUTH_SIGNING_KEY_CURRENT` is now made for every environment, not only dev and prod. Without it, auth-server's dev mode made a new key at every start, so restarting it (as `make reload` does after a pack change) signed out every session and voided each service's cached token until it expired: a module answered 503 and `make smoke` failed for up to five minutes.
- **Docs.** `new-project.md`, `design.md` and the comments in `new-module.py`, `release.sh`, `reload.sh`, `render.py` and `seed-demo.sh` gave module code at `src/<id>/` or `src/<SRC>/`; it's `modules/<id>/src/`. The old-path check in `make test-template` now catches `src/<anything>` and `src/crm` too.

**In a project:** nothing to do. The next `make up` adds the key to `site/secrets/local.env` (and `k8s-local.env` with `ENV=k8s-local`) and restarts auth-server with it, which signs everyone out once. Check with `make verify`.

## v0.8.0 (Nov 17, 2026)

A module's Dockerfile no longer depends on the project's layout, CI is split so a project can add its own jobs, and the docs say where things are since v0.7.0.

- **A module's Dockerfile builds anywhere.** The scaffold's Dockerfile copies the `kit` build context to `/kit` and points `go.mod`'s `replace t10kit` at it during the build, so moving the template's files or the module's folder no longer means editing every module's Dockerfile. `go.mod` keeps its relative `replace` for builds and editors on this machine.
- **CI the project owns.** The checks are now a reusable workflow, `.github/workflows/t10-template.yml`, which the template updates. `.github/workflows/ci.yml` is now the project's (`lib.OWNED`): it calls the checks, and a project adds its own jobs there, such as a release or a deploy, with `needs: checks`.
- **Pack or folder.** [`docs/module.md`](docs/module.md#its-pack-or-its-folder) says which of a module's `secrets.json`, `init-db.sh` and `hooks/` go in its pack and which in `modules/<id>/`. `make check` warns when a module has `init-db.sh` in both, since only the folder's runs.
- **Docs.** Every path from before v0.7.0 (`src/<id>/`, `../../kit/go`, `scripts/compose.sh` in the `project.mk` example) is now its `platform/` or `modules/<id>/src/` path, and four broken links are fixed, including the one in the README `make new-module` writes. `make test-template` now fails on a broken link or an old path in the docs.
- `ruff.toml` moved to `platform/ruff.toml`. A project's own ignore rules go in `site/.gitignore` or `modules/<id>/.gitignore`, so the root `.gitignore` stays the template's.

**In a project:** in each `modules/<id>/src/Dockerfile` made before this release, set `WORKDIR /src`, change `COPY --from=kit . /w/platform/kit/go/` to `COPY --from=kit . /kit/`, and start both `RUN` lines that call `go mod download` and `go build` with `go mod edit -replace t10kit=/kit && ` (compare with `platform/scripts/scaffold/go/Dockerfile`). Replace `.github/workflows/ci.yml` with the template's, adding back any job of your own below `checks`: `make template-update` keeps your copy, since it's now the project's. Then `make verify`.

## v0.7.0 (Nov 17, 2026)

Repository layout under `platform/` and co-located modules under `modules/<id>/`, synthesized OAuth clients and scripted wiring, self-contained module packs, per-agent action scoping, and web sign-in in the Go kit ([`docs/module.md`](docs/module.md)).

- **Cleaner repository layout (`platform/` and `modules/<id>/src/`).** The template's files now live under `platform/` (`platform/foundation/`, `platform/scripts/`, `platform/kit/`, `platform/docs/`, `platform/tests/`, `platform/CHANGELOG.md`), and each module's code lives inside its own folder at `modules/<id>/src/` (removing the top-level `src/` directory). A project's root holds only `platform/`, `modules/`, `site/`, `Makefile` and `README.md`, and `lib.OWNED` is `("README.md", "modules", "site")`.
- **Standard OAuth clients, runtimes, accounts and scripted wiring.** `platform/scripts/wiring.py` now generates each module's standard `clients.yaml` additions from its `CAPABILITIES` and `AGENTS` (its `<service>-web` OAuth client for `web`, each agent's `agent-ti-<agent>` runtime for `agent`, and `runtime_grants` for `tools`), its `SERVICE_ACCOUNTS` (`SERVICE` and each agent's runtime), and its `standard/scripted.yml` (`SCRIPTED_TOOL` in `module.env`, default `<id>_whoami`). A scaffolded module no longer needs `clients.fragment.json`, `compose/scripted.yml`, or `SERVICE_ACCOUNTS` in `module.env`; existing ones still work and merge over the standard entries.
- **Self-contained module packs.** A module's pack (`modules/<id>/src/module/`, or `/module` in its image) can now hold its own `secrets.json`, `init-db.sh` (mounted into `<id>-db` and in `make alone`) and `hooks/<event>.sh` or `.py`, layered just before `modules/<id>/`'s own. `make alone` also gives throwaway values to any secrets the module declares, and layers `site/config/` settings for its service.
- **Per-agent action scoping and multi-audience grants.** `AGENT_ACTIONS_<AGENT>` in `module.env` restricts one agent and its runtime to a subset of the module's tool actions; `GRANT_AUDIENCES` adds extra audiences when a module's agent calls another module's tools.
- **Web sign-in and session cookies in `t10kit/module`.** `Module.Register` now serves `GET /auth/login`, `GET /auth/callback` (PKCE + code exchange using `AUTH_WEB_CLIENT_SECRET`, sealed in an AES-GCM cookie with `<ID>_SESSION_KEY`) and `POST /auth/logout`, and `Module.Person` accepts either a `Bearer` token or the session cookie (with same-origin checks on state-changing requests). In standalone mode (`make alone`), `GET /auth/login` signs in immediately, and `Fake` accepts `Bearer person:<perms>` and `Bearer agent:<perms>` to test non-admin permissions. `Auth` caches the service's own token until 30s before expiry.
- **Deploy, reload and Kubernetes.** `make deploy` publishes `agent-routes.json` on the server after starting the stack; `make reload` rebuilds all of a module's `SERVICES` and restarts `ai-gateway-tools` and `workbench` when its pack changes; `platform/scripts/kube.py` carries Compose's `mem_limit` to Kubernetes `resources.limits.memory`.

**In a project:** move each module's code from `src/<id>/` into `modules/<id>/src/`, set `SRC=src` in `modules/<id>/source.env`, update `replace t10kit` in `modules/<id>/src/go.mod` to `../../../platform/kit/go`, and in `modules/<id>/src/Dockerfile` set `WORKDIR /w/modules/module/src` and `COPY --from=kit . /w/platform/kit/go/`. Optionally, delete `modules/<id>/src/module/clients.fragment.json`, `modules/<id>/compose/scripted.yml`, and `SERVICE_ACCOUNTS` from `module.env`.

## v0.6.0 (Nov 16, 2026)

Extending without editing the template: every part adds to the foundation the same way, a module says what it has, and a project has its own hooks and commands ([`docs/guide.md`](docs/guide.md#what-a-part-adds), [`docs/module.md`](docs/module.md#what-it-has)).

- **Every part adds the same way.** Any part, `site/` included, can have `clients.json`, `agent-routes.json`, `permissions/`, `public.json` and `part.env` (additions to the foundation's lists, `WORKBENCH_URLS` and the like). So a project adds its own OAuth client, such as a mobile or mini-program app, a catalog or an agent route in `site/`, without a module. A client or runtime with `"_merge": true` changes one already defined, such as adding a redirect URI to `t10-workbench`. A module's additions from its pack come just before its own folder's, so `modules/<id>/` and `site/` can change them too. `runtime_grants` are given once every part is in, so one can name a runtime a later part defines.
- **A module says what it has.** `module.env` gets `CAPABILITIES`, of `web`, `tools`, `agent` and `database`, and each one adds only its own wiring, secrets, list entries, checks and smoke steps. A module without `web` needs no public address, web client or session key; one without `tools` isn't on the tools gateway or in the harnesses' grants. `AGENTS` lists several agents, each with its own runtime, route, grant and secret (`<AGENT>_AUTH_CLIENT_SECRET` beyond the first). `SERVICES` adds services from the same image, such as a worker, with the standard settings, secrets and server limits. `REQUIRES` names components or modules it needs, which `make check` and every command enforce.
- **Pack versions.** `PACK_VERSION=1` in `module.env` says which pack format it's written in; the template refuses one it can't read, so a module in its own repo can't silently meet a template that reads its pack differently. A pack without it, or without `CAPABILITIES`, reads as before (web, tools, a database unless `DATABASE=false`, an agent when `AGENT` is set).
- **Hooks for every part.** `hooks/<event>.sh` or `.py` in any part, run in part order: `post-up` (after `make up`), `seed-demo`, `smoke`, `check`, `pre-deploy` and `post-deploy`. `scripts/hook.py` runs them; a `smoke` or `check` hook in Python gets the same helpers a module's `hooks/smoke.py` always had.
- **A project's own commands.** The Makefile includes `site/project.mk` and each `modules/<id>/module.mk`, which are the project's, and `make help` lists their targets. `make help` now prints names correctly whatever files it reads.
- **Layers for an environment.** `LAYERS=server,staging` in `site/config/<env>/settings.env` sets the layers it reads, keeping `local` or `server` first; without it, its shape's as before.
- **One list of what a project owns,** `lib.OWNED`, which `make template-update` and `make check` both read.
- **Scaffolds by language.** `scripts/scaffold/src/` is now `scripts/scaffold/go/`, and `make new-module SCAFFOLD=<lang>` picks one; `go` is the default and the only one so far.
- Components' `component.env` is now `part.env`, as for every part.
- With several modules, the scripted model calls the tool of the module a turn names (`make smoke` puts `[<id>]` in its prompt), so each module agent's turn reaches its own module; before, every agent called the first module's tool, which its grant refuses.
- `make check` stops with one clear failure when the bundle doesn't render, such as for a new module whose secrets `make up` hasn't made yet.

**In a project:** add `PACK_VERSION=1` and `CAPABILITIES=web,tools,agent,database` (without what the module doesn't have) to each `src/<id>/module/module.env`, and for a module with `DATABASE=false`, drop that line and leave `database` out of `CAPABILITIES`; `make contract` now requires both keys, and refuses `DATABASE` beside `CAPABILITIES`. Optionally, replace `AGENT`, `AGENT_TITLE` and `AGENT_RUNTIME` with `AGENTS=<agent>` and `AGENT_TITLE_<AGENT>=…` as `make new-module` now writes; the old keys still work. A module in its own repo gets the same keys in its image's pack with its next release. Move anything a project kept in an edited template file (a Makefile target, a client added to `foundation/clients.json`, a step added to a script) to `site/project.mk`, `site/clients.json` or `site/hooks/`. Check with `make contract MODULE=<id>` for each module, then `make verify`.

## v0.5.0 (Nov 16, 2026)

Kubernetes on this machine ([`docs/guide.md`](docs/guide.md#kubernetes-on-this-machine)).

- **`ENV=k8s-local`** runs the whole stack on this machine's Kubernetes, such as Docker Desktop's: `make up`, `seed-demo`, `smoke`, `check`, `verify`, `reload`, `ps` and `logs` work as on `local`. It's in a namespace of its own, `<PROJECT_NAME>-k8s-local`, on ports 36xxx and 35xxx, so it runs beside `local` and beside a workspace's own cluster deployment.
- **Made from Compose.** `TARGET=k8s` has `scripts/kube.py` turn `docker compose config` on the bundle into Kubernetes objects (`generated/<env>/kustomization.yaml`, `k8s/`), so nothing is written twice. Secrets become one Secret per service, made in memory, never on disk. `make check` builds the objects with kustomize and checks no secret is in them.
- A part's `k8s/<layer>/` is a kustomize component for what's particular to Kubernetes.
- `make new-module` gives a module a k8s-local port, `PORT` + 18000.
- The scripted model is on by itself on any local-shaped environment without `LLM_API_KEY`, not just `local`.

**In a project:** to run `k8s-local` with a module made before this release, give it a port that doesn't clash with `local`'s: `modules/<id>/config/k8s-local/settings.env` with `<ID>_PORT` and `<ID>_PUBLIC_URL` on `PORT` + 18000, as `make new-module` now writes. Without it, `k8s-local` uses the module's `local` port, which works while `local` isn't running. A project with its own `site/config/k8s-local/` isn't affected otherwise.

## v0.4.0 (Nov 16, 2026)

Running a server ([`docs/guide.md`](docs/guide.md#running-a-server)).

- **Backups.** A `backup` service dumps every database daily on a server (`BACKUP_EVERY`, `BACKUP_KEEP_DAYS`). `make backup`, `make backup-pull` (checked, then encrypted with age for the keys in `site/secrets/.sops.yaml`, into `backups/<env>/`), and `make restore FILE=… CONFIRM=<env>`.
- **Logs and memory.** Every service on a server rotates its logs and has a memory limit (`LOG_MAX_SIZE`, `LOG_MAX_FILES`, `MEM_LIMIT`, `MEM_LIMIT_LARGE`); `make check` fails for a service without them.
- **Server commands run on the host.** `make ps`, `logs`, `down`, `backup` and `rotate` with a server's `ENV` run there over SSH; `DEPLOY_SSH` holds ssh options. `make down-all` on a server needs `CONFIRM=<env>`.
- The model gateway's audit is on a volume, so it outlives the container.

**In a project:** a module's own Compose service that isn't from the standard wiring needs `logging` and `mem_limit` in that module's `compose/server.yml`, as `foundation/compose/server.yml` does, or `make check` fails for a server.

## v0.3.0 (Nov 16, 2026)

A module is proven alone before it meets the foundation ([`docs/integration.md`](docs/integration.md)).

- **`make alone MODULE=<id>`** runs a module's service by itself, with its own Postgres and no foundation. With `T10_STANDALONE=1`, the kit (`module.NewAccess`) stands in for auth-server: `Bearer person` is a tenant admin, `Bearer agent` an agent holding the catalog's actions. It refuses to start beside `AUTH_ISSUER`.
- **`make contract MODULE=<id>`** checks a module's pack and, run alone, everything its service must answer, including that each tool is callable with the catalog's actions.
- **`make verify`** runs the gates in order: `test`, each module's `contract`, then the full stack.

**In a project:** a module made before this release: in its `main.go`, call `module.NewAccess(moduleID, service)` instead of `module.NewAuth`, so `make contract` can run it alone. A module in its own repo that doesn't use the kit answers `T10_STANDALONE=1` as `docs/integration.md` says.

## v0.2.0 (Nov 16, 2026)

Server secrets: encrypted, per service, and rotatable.

- **Each service gets only its own secrets.** A secret's `env` in `secrets.json` says which service gets it under which variable; `render.py` writes `secrets/<service>.env`. No foundation Compose file holds a secret any more, and `make check` fails on one there (warns in a project's).
- **Encrypted server secrets** with SOPS and age: `make secrets-key`, `secrets-init`, `secrets-set`, `secrets-edit`. `site/secrets/<env>.enc.env` is committed; values are decrypted in memory only.
- **Rotation**: `make rotate NAME=… ENV=… APPLY=1` for `replace`, `account:<name>` and `signing-key` secrets. The signing key is generated (`es256`).
- auth-server is recreated whenever `clients.yaml` changes (`T10_CLIENTS_SHA`).

**In a project:**

1. Run `make secrets-key` once, commit `site/secrets/.sops.yaml`, then `make secrets-init ENV=<env>` for each server environment to encrypt its `<env>.env`, and commit `<env>.enc.env`. Run `make secrets-key BREAKGLASS=1` and keep the printed key offline.
2. A Compose file of yours that writes `${SECRET}` still works; `make check` warns. Move it to an `env` entry in that part's `secrets.json`.

## v0.1.0 (Nov 16, 2026)

The first release. What every module shares now comes from the template, so a template update reaches every module.

- **Generated module wiring.** `scripts/render.py` writes each module's standard Compose wiring from its `module.env` (`scripts/wiring.py`): its database one-shot, its accounts, its agent, its service and what waits for it. Its standard secrets come from there too. A module's folder holds only what's particular to it: `make new-module` writes 7 small files where it wrote 13. `DATABASE=false` in `module.env` leaves the database out.
- **One place for a module's grants.** What its agent tools need is said once, in its catalog's `agent` block. The harnesses, its agent's grant and the runtimes in `clients.yaml` all get it from there. `GRANT_ACTIONS` and `GRANT_AUDIENCE` in `module.env` are optional.
- **The Go kit, `kit/go/`.** The token verifier, auth, MCP and the routes every module answers moved out of each module's code into `t10kit/module`, which a module imports. A module's code is its `main.go`, its tools, its web app and their tests.
- **`make new-module ID=crm`** is enough: `SERVICE` defaults to `t10-<id>`, `PORT` to the next free one from 18100, and the code goes in `src/<id>/`, beside `modules/<id>/`.
- **Scripted model by itself.** On local, with no `LLM_API_KEY`, every command uses the scripted model; `SCRIPTED=` turns it off.
- **New commands.** `make doctor` (Docker, Compose, Python, free ports), `make lint` (ruff and shellcheck, in Docker) and `make test-template` (the template's own tests in `tests/`, and the kit's).
- **CI.** `.github/workflows/ci.yml` lints, runs the template's tests, and runs `make verify` on the project's modules (or, in the template, a scaffolded one).
- **Releases.** `make template-update` takes the latest release unless given `REF=`, and prints what this file says about it.
- The empty Kubernetes skeleton (`foundation/k8s/`, `site/k8s/`, each module's `k8s/`) is gone until Kubernetes is built (`docs/plan.md`, phase E).

**In a project** made before this release:

1. For each module whose code is in `src/`: delete from `modules/<id>/compose/base.yml` what the standard wiring now does (the `<id>-db` and `<id>-seed` one-shots, `auth-server`, `t10-agents`, `agent-ti`, `ai-gateway-tools` and `workbench`, and the service's image, `env_file`, standard environment, healthcheck and `depends_on`); keep only what's particular to it. Delete `compose/local.yml` (unless it adds more than the port and build), `init-db.sh` (unless it does more than make the database and login), the standard entries in `secrets.json`, and `k8s/`. `make config-show`, `docker compose config` (`scripts/compose.sh config`) and `make verify` show the result is the same.
2. To move its code onto the kit: replace its `auth.go`, `mcp.go` and `verifier/` with the kit, as `scripts/scaffold/src/` does (`main.go`, `server.go`, `tools.go`, `go.mod` with `replace t10kit => ../../kit/go`, and the `Dockerfile`'s `COPY --from=kit`). Until then it keeps building as it is, apart from its local build, which now passes the kit as a build context it doesn't use.
3. A module in its own repo needs nothing: its folder's files still override the standard wiring, and the same names are used.
