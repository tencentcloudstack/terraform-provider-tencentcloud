# Framework reference code templates

This directory holds the **code convention templates** for the four
terraform-plugin-framework reference types (Resource / Data Source / Action /
Ephemeral Resource). They are learning assets for the AI code-generation
skills (`.codebuddy/skills/tf-fw-codegen*`), NOT business code.

## Why the `.go.tmpl` extension

Template files contain placeholder identifiers (fictional product `demo`)
and `// TEMPLATE:` decision notes, so they intentionally do **not** compile.
The `.tmpl` suffix keeps `go build ./...`, `go vet` and the repo lint scripts
from picking them up.

## Files

| File | resource_type | Purpose |
|---|---|---|
| `service_template.go.tmpl` | (shared by all) | Service layer skeleton. SDK calls NEVER go directly into lifecycle methods; they are wrapped in `service_tencentcloud_<product>.go` with retry + logging. |
| `general_template.go.tmpl` | `general` | Full CRUD managed resource: real cloud id or composite id, import support, refresh pattern. |
| `config_template.go.tmpl` | `config` | Configuration living on a parent resource: the locator input IS the state id (never a fixed constant), Create/Update share one apply path, Read refreshes with cloud truth, no-op Delete, pre-write existence warning. |
| `global_config_template.go.tmpl` | `config` (form B: account-level / global singleton) | Configuration whose UPDATE write request carries NO unique-instance locator: the state id is minted with `fwHelper.BuildToken()` at the end of Create (never a fixed constant, never a cloud response), Read never uses or recomputes the id, otherwise identical to the locator variant. |
| `attachment_template.go.tmpl` | `attachment` | Bind/unbind relation: bind APIs in create, unbind APIs in delete, composite `parent#child` id, no-op Update (force-recreate). |
| `datasource_template.go.tmpl` | `datasource` | Query data source: query inputs + computed list outputs. |
| `datasource_test_template.go.tmpl` | `datasource` | Unit test (gomonkey): tftypes raw config + ReadRequest stubs + service pagination test. |
| `action_template.go.tmpl` | `action` | One-shot operation: Invoke only, NO state — no `id`, no outputs, input attributes + `timeouts` block only. |
| `ephemeral_resource_template.go.tmpl` | `ephemeral_resource` | Ephemeral resource: Open (from `api.read`), sensitive values, optional Close. |
| `resource_test_template.go.tmpl` | `general` | Unit test (gomonkey): tfsdk plan/state helpers + full CRUD case matrix incl. async wait and timeout cases. |
| `config_test_template.go.tmpl` | `config` | Unit test: shared write path, locator-as-id, drift-visible Read / import fill, plan-equality apply, not-found sentinel, no-op Delete. |
| `global_config_test_template.go.tmpl` | `config` (form B: account-level / global singleton) | Unit test: provider-minted token id (never a constant, shape asserted but never its value), no locator attribute, import accepts any non-empty id, drift-visible Read, plan-equality apply, no-op Delete. |
| `attachment_test_template.go.tmpl` | `attachment` | Unit test: composite id, bind/unbind, parent-describe not-found, ImportState. |
| `action_test_template.go.tmpl` | `action` | Unit test: tftypes Config only (no plan/state), schema shape, async wait and timeout cases. |
| `ephemeral_test_template.go.tmpl` | `ephemeral_resource` | Unit test: tftypes Config + Result, sensitive output, every input reaches the request. |
| `sibling_md_template.md` | (shared by all) | Format of the mandatory sibling `<stem>.md` file consumed by `make doc`. |
| `verify_templates.py` | (tooling, not a template) | Gate: instantiates every `*.go.tmpl` in a throw-away package against a stub SDK and the REAL vendored framework — `go vet`, unused/colliding symbol check, `gofmt -s`, the sibling-md rules `make doc` enforces, the input validator self-test, then RUNS every test template and probe. Self-cleaning. |
| `validate_input.py` | (tooling, not a template) | Reference validator of the codegen JSON input (main skill step 1, checks 1-8): blocks illegal input BEFORE any file is written. `--selftest` runs the real inputs and ~30 illegal mutations; `--repo .` adds the repository-conflict checks. |
| `check_go_symbols.py` | (tooling, not a template) | Reports UNUSED private symbols and name COLLISIONS with sibling files of the same package. Run on every generated Go file. |
| `check_generated.py` | (tooling, not a template) | The single mechanical check for generated Go files (conventions 7.D step 2): `gofmt -s` cleanliness, unused/colliding symbols, attribute flag combinations that Terraform / the framework reject when the schema is loaded (Required+Computed, Required+Optional, flag-less attributes), the project hard rule that no attribute carries a `Default` (API defaults are described in Description only), the `UseStateForUnknown` default policy (none at all; only the top-level `id` is pre-approved), and the sibling md vs its Go schema — one command, one summary, no compilation. Nested `RequiresReplace`/other modifiers are legal and deliberately not reported. |
| `check_md_hcl.py` | (tooling, not a template) | Checks a resource's sibling md against its Go schema, PATH-aware: HCL form per schema type at every depth (`*Attribute` => `name = ...`, `*Block` => `name { }`), fields that do not exist in the schema, missing Required fields, Computed-only fields, the example block for the resource's TypeName, `=` padding (pure python, always on; `terraform fmt` additionally when the binary is installed), and md structure (blank lines, bare import fence, description wording, version NOTE, Import section vs the Go file — `fw.WithImportByID`, the `ResourceWithImportState` assertion OR a hand-written `ImportState`). Run on every generated Go file before `make doc`; `--all` audits every shipped framework md (informational); `--draft <file.go> [--write]` GENERATES the whole sibling md from the Go schema (every field's form, timeouts stages/defaults, the action `config { }` wrapper, version NOTE, Import section) with `<name>` placeholders — use it instead of hand-writing the md; `--skeleton <file.go>` lists the HCL form of every field path. |

One implementation template and one test template per codegen
`resource_type` (the file names match the six JSON `resource_type` values),
plus the shared service layer and sibling md. `config` has two pairs: form A
(the parent-locator variant) and form B (`resource_id` = `fwHelper.BuildToken()`,
used when the UPDATE write request carries no unique-instance locator).

Apply vs Read (all resource kinds): the Create/Update read-back merges into
the PLANNED model — a known planned value stays verbatim, only an unknown
planned value (a Computed attribute, or an Optional+Computed attribute
omitted from the configuration) adopts the cloud value, because Terraform
core fails an apply whose final state differs from a known plan value. Read
refresh records the cloud truth (`fwHelper.*OrPrev`) so drift shows up in the
next plan. Never call the Read refresh from the apply path.

Plan modifiers: a top-level attribute's own modifiers always run; a modifier
declared on a CHILD of a `*NestedAttribute` / `*NestedBlock` runs only while
the parent object's plan is known and non-null (the framework recurses via
NestedAttributeObjectPlanModify / NestedBlockObjectPlanModify), so it cannot
cover the "whole object omitted" case — use the parent attribute for that.
`UseStateForUnknown` is NOT used by default: every Computed /
Optional+Computed attribute except `id` may be planned "(known after apply)",
and the apply read-back resolves it. Only `id` is pre-approved (a stable
identity); any other
field needs an explicit user request and a documented reason. Nested
Optional+Computed leaves never need it: a nested computed leaf with a null
config is not marked unknown, so its plan keeps the prior state value.

## Template conventions

- The fictional example uses product `demo`, SDK version `v20230101`, resource
  `widget`, type name `tencentcloud_demo_widget`. Substitute real values when
  generating code.
- `// TEMPLATE:` comments mark decision points that the generator (AI) must
  resolve; strip them from generated code.
- All templates are abstractions of reviewed, shipped implementations. When
  updating a template, keep it consistent with the patterns documented in
  `tencentcloud/framework/README.md` and the `tf-fw-codegen-common` skill.

## Maintenance rules

- **Every change to a `*.go.tmpl` file MUST be followed by**
  `python3 tencentcloud/framework/templates/verify_templates.py` and the run
  must end with `OK`. `gofmt -e` only proves syntax; wrong framework API
  usage (a `Computed` field in an action schema, `resp.State` on an action,
  a block placed in `Attributes`, a missing import, a redeclared named
  result) only fails at build time of a generated resource. A template that
  does not pass this gate must not be committed.
- When a repo-wide convention changes (e.g. the `fw` helper package, retry
  timeouts, registry wiring), update the matching template in the same change.
- `verify_templates.py` also enforces the DOC invariants (no stale framework
  claim about nested plan modifiers, no retired form-B term, no
  `resource/schema/*default` inside non-resource templates, one single form-B
  literal). When a rule changes, propagate it to every copy — the gate fails on
  leftovers instead of letting them resurface in a later review.
- Keep templates minimal: one representative field of each kind (required /
  optional+computed / computed / list-nested / sensitive), not every possible
  attribute shape.
