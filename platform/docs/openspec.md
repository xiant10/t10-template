# Specs with OpenSpec

A project plans its changes as specs with [OpenSpec](https://github.com/Fission-AI/OpenSpec) before writing code, so the developer and the coding agent agree on what a module or the site should do, and the specs stay true as the code changes.

## Who owns what

| Path | Owner | Is |
| --- | --- | --- |
| `openspec/` | project | `config.yaml`, the context every proposal gets; `specs/`, how the project behaves today; `changes/<name>/`, each planned change, moved to `changes/archive/` once built |
| `.agents/skills/openspec*/`, `.claude/skills/openspec*` | template | The OpenSpec skills; `.claude/skills/` links to `.agents/skills/` |

The template ships `openspec/` empty, as a starting point: `make template-update` brings it into a project that doesn't have it, then leaves it alone (`lib.OWNED`). The skills are the template's, so a newer OpenSpec reaches every project with a template update. Don't run `openspec update` in a project: `make check` warns about the skills it rewrites.

## Setting up

The skills call the `openspec` CLI, which needs Node 20.19 or newer:

```sh
npm install -g @fission-ai/openspec@2.2.0
openspec --version          # 2.2.0
openspec list               # no changes yet, on a fresh project
```

It sends anonymous usage stats; `export OPENSPEC_TELEMETRY=0` turns them off.

Then add what an agent can't learn from the code to `context:` in `openspec/config.yaml`: the business, who uses each module, constraints. The template's starting context already says which paths a change may touch.

## A change

In Claude Code:

1. `/openspec-explore` (optional): think the idea through against the code.
2. `/openspec-propose <idea>`: writes `openspec/changes/<name>/` with the proposal, spec deltas, design and tasks. Review and edit them before any code.
3. `/openspec-apply-change`: works through the tasks. Each ends with the `make` target that proves it.
4. `/openspec-archive-change`: once `make verify` passes, merges the spec deltas into `openspec/specs/` and moves the change to `changes/archive/`.

Commit the change folder with the code, so a pull request carries its proposal. `openspec list` and `openspec validate --all` show where changes stand.

### An example

```text
/openspec-propose a crm module: contacts and companies, and a tool for the agent to find a contact
```

writes `openspec/changes/add-crm-module/`:

| File | Says | You |
| --- | --- | --- |
| `proposal.md` | Why, what changes, what's out of scope | Check the scope |
| `specs/crm/spec.md` | Requirements, each with `#### Scenario:` WHEN/THEN cases | Check the behaviour; these become `openspec/specs/crm/spec.md` |
| `design.md` | How: `make new-module ID=crm`, the ontology, permissions | Check it uses the template's wiring, not edits to `platform/` |
| `tasks.md` | Checkbox tasks, each ending in a `make` target | Check every task can be proved |

Edit any of them by hand, or say what to change and `/openspec-update-change` keeps them consistent. Then `/openspec-apply-change` builds it, ticking tasks as `make test MODULE=crm` and `make verify` pass, and `/openspec-archive-change` folds `specs/crm/spec.md` into `openspec/specs/` and moves the change to `changes/archive/<date>-add-crm-module/`.

### Without Claude Code

The CLI works on its own, and other agents read the same folders:

```sh
openspec list                         # changes in progress
openspec show add-crm-module          # one change
openspec validate add-crm-module      # its specs are well formed
openspec archive add-crm-module       # merge its specs and archive it
```

## Updating the skills (in the template)

```sh
openspec update             # rewrites .agents/skills/ and .claude/skills/
```

Then release the template as usual ([`template-updates.md`](template-updates.md)), with the OpenSpec version in this file and in `CHANGELOG.md`.
