Provides a resource to manage a Demo widget. <!-- The first line IS the Go schema.Schema.Description; the draft copies it verbatim. -->

Example Usage

```hcl
resource "tencentcloud_demo_widget" "example" {
  name    = "tf-test-widget"
  zone_id = "zone-12345"
  remark  = "created by terraform"
  tags    = ["team-a", "team-b"]

  timeouts {
    create = "15m"
    update = "15m"
    delete = "15m"
  }
}
```

<!-- TEMPLATE: this file is GENERATED — never hand-write it. This template only
     shows the target shape; the real file comes from the Go schema.

     1. Once the Go file compiles, run
          python3 tencentcloud/framework/templates/check_md_hcl.py --draft <file.go> --write
        The script never overwrites an existing md: after a schema change, move
        the old md away first and regenerate.
     2. Replace every `<...>` placeholder with an obviously-fake value (never
        real credentials).
     3. Trim the optional attributes you do not want to show; add dependency
        resources when the example needs them.
     4. Run check_generated.py: it reports a leftover placeholder and any
        disagreement between the md and the Go schema.

     What the draft derives from the Go schema, so it cannot disagree with it:
     - every attribute's HCL form at its real path — a type named *Attribute
       ALWAYS takes `=` (`x = { ... }`, `x = [ ... ]`, `x = "v"`); a type named
       *Block / the `Blocks:` map NEVER does (`timeouts { ... }`);
     - the timeouts block with the stages and default values the Go file declares;
     - the action `config { ... }` wrapper: EVERY input, timeouts included, goes
       inside it — an action block without `config` is invalid HCL;
     - the version NOTE for action ("Terraform 1.14 and later") and ephemeral
       resource ("Terraform 1.10 and later"), and nothing else;
     - the Import section ONLY when the Go file supports import, worded by id
       shape: single id "using the id"; composite id "using the composite id
       <seg>#<seg>" with the parent first; form-B configuration "using any
       non-empty id".
     `--skeleton <file.go>` lists the form of every field path on its own.

     HARD RULES: the standard structure only — one-line description, version
     NOTE (action / ephemeral only), Example Usage, Import. Never add a NOTE, an
     API-call restriction or a caveat of your own: report such findings in the
     final summary instead. Underscores stay only in code references (the type
     name in the import command, composite-id segment names), never in prose.
     Blank line after every heading and before every fence; the Example Usage
     fence is ```hcl; the terraform import fence is a bare ``` with no `$`
     prefix; the example is `terraform fmt` clean. All of this is checked by
     `check_md_hcl.py` through `check_generated.py`. -->

Import

Demo widget can be imported using the id, e.g.

```
terraform import tencentcloud_demo_widget.example widget-12345
```
