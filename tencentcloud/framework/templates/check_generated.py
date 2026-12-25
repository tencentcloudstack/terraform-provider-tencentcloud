#!/usr/bin/env python3
"""One command for conventions section 7.D step 2 — the mechanical checks
that run on the final Go files right after `go vet` is clean (all of them
take seconds, none of them compiles):

    python3 tencentcloud/framework/templates/check_generated.py <generated .go file> [...]

It reports, in one summary (exit code 1 = fix and rerun):

    FMT       files that are not `gofmt -s` clean (fix: `gofmt -s -w <file>`)
    SYMBOLS   UNUSED private symbols and names that COLLIDE inside the package
              (check_go_symbols.py)
    SCHEMA    attribute flag combinations that Terraform / the framework
              reject when the schema is loaded (Required+Computed,
              Required+Optional, flag-less attributes), the project's hard
              rule that NO attribute carries a Default and no `*/schema/*default`
              package is imported (API defaults are
              described in Description only), and the UseStateForUnknown
              decision table (not used by default: recommended on a stable
              Optional+Computed+RequiresReplace attribute, used as needed on
              stable identifier attributes, reported anywhere else).
              Nested RequiresReplace
              and other non-UseStateForUnknown modifiers are legal and NOT reported;
              a nested UseStateForUnknown IS reported (see check_md_hcl.check_schema_flags).
              It also checks the schema-vs-write-path consistency of a managed
              resource (conventions 7.0 rule 17, check_md_hcl.
              check_write_coverage): an attribute Update modifies must not
              carry RequiresReplace, a RequiresReplace attribute must be sent
              by Create, every settable attribute must reach a write request,
              and an update-only attribute is flagged because a value set at
              creation is never applied). A configurable RequiresReplace
              attribute must be plan-stable when the user does not touch it
              (conventions 2 rule 6): Optional+Computed+RequiresReplace
              needs UseStateForUnknown, and a plain Optional+RequiresReplace
              attribute must not be refreshed by Read — otherwise EVERY plan
              replaces the resource
    MD        the sibling md vs its Go schema: every field's HCL form at its
              real path, unknown / missing Required / Computed-only fields,
              the action `config { }` wrapper, Import section vs the Go file,
              `=` alignment (pure python, no terraform binary needed),
              `terraform fmt` when the binary is installed, md structure, left
              `<...>` placeholders

The md section requires the sibling `<stem>.md` to exist next to the Go file
(it is a deliverable). Nothing is written; `check_md_hcl.py --draft` is the
tool that generates the md.
"""
import pathlib
import subprocess
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))

import check_go_symbols  # noqa: E402
import check_md_hcl  # noqa: E402


def main(argv):
    if not argv:
        print(__doc__)
        return 2
    files = [pathlib.Path(a) for a in argv]
    missing = [str(f) for f in files if not f.exists()]
    if missing:
        print("--- missing file(s): " + ", ".join(missing))
        return 2

    sections = []

    fmt = subprocess.run(["gofmt", "-s", "-l", *[str(f) for f in files]], capture_output=True, text=True)
    lines = [f"{f}: not gofmt -s clean (run: gofmt -s -w {f})" for f in fmt.stdout.split()]
    if fmt.returncode:
        lines.append("gofmt failed: " + fmt.stderr.strip())
    sections.append(("FMT", lines))

    sections.append(("SYMBOLS", [str(line) for line in check_go_symbols.check(files)]))

    schema, md = [], []
    for f in files:
        if f.name.endswith("_test.go"):
            continue
        for problem in check_md_hcl.check_pair(f):
            (schema if "schema: " in problem else md).append(problem)
    sections.append(("SCHEMA", schema))
    sections.append(("MD", md))

    total = 0
    for name, problems in sections:
        total += len(problems)
        print(f"--- {name}: {len(problems)} problem(s)")
        for line in problems:
            print("    ", line)
    if total:
        print(f"\nFAILED: {total} problem(s). Fix them all, then rerun this command (no Go step needs repeating "
              "unless Go code changed — in that case go back to `go vet`).")
        return 1
    print("--- OK: formatting, symbols, schema flags and sibling md are clean.")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
