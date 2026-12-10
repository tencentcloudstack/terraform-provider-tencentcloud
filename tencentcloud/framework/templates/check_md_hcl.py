#!/usr/bin/env python3
"""Check that the `Example Usage` HCL of a framework resource's sibling md
uses the HCL form its schema attribute types REQUIRE.

Why this exists: in terraform-plugin-framework the HCL syntax of a field is
decided by its Go schema type, and writing the wrong form is a hard Terraform
error ("Unsupported block type" / "Unsupported argument"):

    schema type                                          HCL form
    ---------------------------------------------------  ----------------------
    SingleNestedAttribute, ObjectAttribute,
    MapAttribute, MapNestedAttribute                     name = { ... }
    ListNestedAttribute, SetNestedAttribute,
    ListAttribute, SetAttribute                          name = [ ... ]
    SingleNestedBlock, ListNestedBlock, SetNestedBlock,
    anything registered under `Blocks:` (e.g. timeouts)  name { ... }
    String/Int64/Int32/Float64/Float32/Number/Bool       name = <scalar>

The schema is parsed from the Go file into a TREE and every field of the
example is resolved along its PATH, so the checker also reports:

    - fields that do not exist in the schema (at any depth, incl. map values
      and list elements), which is what a wrong block/attribute form produces;
    - Required fields missing from the example;
    - Computed-only fields set in the example;
    - an example without a block for the resource's own TypeName;
    - `=` padding that `terraform fmt` would change (checked in pure python, so
      it runs even where the `terraform` binary is absent; the binary, when
      installed, additionally checks indentation);
    - attribute flags Terraform / the framework reject (Required+Computed,
      Required+Optional, flag-less attributes), a `Default` on any attribute
      and any `*/schema/*default` import, the UseStateForUnknown decision
      table (conventions section 2 rule 5), and the schema-vs-write-path
      consistency of a managed resource (conventions section 7.0 rule 17);
      nested non-UseStateForUnknown `PlanModifiers` are legal — the framework
      executes them while the parent object plan is known — so they are NOT
      reported;
    - md structure: blank line after every heading, ```hcl for the example,
      a BARE ``` for the `terraform import` command (no `$` prefix, the
      resource's own type name), the one-line description without underscores,
      the version NOTE for action / ephemeral_resource only, and an Import
      section exactly when the Go file supports import (`fw.WithImportByID`,
      the `ResourceWithImportState` assertion, or a hand-written
      `ImportState` method).

Usage (repository root):

    python3 tencentcloud/framework/templates/check_md_hcl.py <file.go> [...]
    python3 tencentcloud/framework/templates/check_md_hcl.py --draft <file.go> [--write]   # generate the whole sibling md from the Go schema (placeholders `<name>` to replace)
    python3 tencentcloud/framework/templates/check_md_hcl.py --skeleton <file.go>   # HCL form of every field, BEFORE writing the md
    python3 tencentcloud/framework/templates/check_md_hcl.py --all     # audit every shipped framework md + the template/skill doc examples (informational)

For each <file.go> the sibling `<stem>.md` is checked. Exit code 0 = no
problem. In the normal flow run `check_generated.py` instead (conventions
section 7.D step 2 wraps this engine's MD section); run THIS script directly
only for --draft / --skeleton / --all or single-file debugging.
`verify_templates.py` runs the self-test and the template / skill-doc
examples.
"""
import json
import pathlib
import re
import shutil
import subprocess
import sys

sys.dont_write_bytecode = True

REPO = pathlib.Path(__file__).resolve().parents[3]

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import check_go_symbols  # noqa: E402  (strip_comments, for reading Go method bodies)

KIND_BY_TYPE = {
    "SingleNestedAttribute": "obj", "ObjectAttribute": "obj",
    "MapAttribute": "obj", "MapNestedAttribute": "obj",
    "ListNestedAttribute": "list", "SetNestedAttribute": "list",
    "ListAttribute": "list", "SetAttribute": "list",
    "SingleNestedBlock": "block", "ListNestedBlock": "block", "SetNestedBlock": "block",
    "StringAttribute": "scalar", "Int64Attribute": "scalar", "Int32Attribute": "scalar",
    "Float64Attribute": "scalar", "Float32Attribute": "scalar", "NumberAttribute": "scalar",
    "BoolAttribute": "scalar",
}
# Map-valued kinds: the keys inside the braces are user data, not schema names.
FREE_KEY_TYPES = {"MapAttribute", "MapNestedAttribute"}
FORM_HINT = {
    "obj": "name = { ... }",
    "list": "name = [ ... ]",
    "block": "name { ... }",
    "scalar": "name = <value>",
}

DECL_RE = re.compile(r'"(\w+)"\s*:\s*(?:\w+\.)?(\w+(?:Attribute|Block))\{')
# `"timeouts": fooTimeoutsBlock(ctx)` / `resourcetimeouts.Block(ctx, ...)` helpers.
HELPER_BLOCK_RE = re.compile(r'"(\w+)"\s*:\s*(?:\w+\.)?\w*Block\w*\(')
SKIP_TOP = {"resource", "data", "action", "ephemeral", "provider", "locals", "variable",
            "output", "terraform", "module", "list", "import", "moved", "removed"}

# ---------------------------------------------------------------------------
# Go schema parser: the `schema.Schema{...}` literal of a resource file -> tree.
# node = {type, kind, required, optional, computed, children, elem, opaque}
#   kind     obj | list | map | block | scalar | None (type unknown to this
#            checker: only the *Attribute `=` / *Block no-`=` rule applies)
#   children name -> node, one level down (Attributes / Blocks)
#   elem     node describing a list / map element (None for scalar elements)
#   opaque   the contents cannot be seen (helper-built block): never descend
# ---------------------------------------------------------------------------

_GO_HEAD_RE = re.compile(r"^(?:[\w.]+\.)?(\w+)\s*([{(])")
_GO_PAIRS = {"{": "}", "[": "]", "(": ")"}
_MAP_KINDS = {"MapAttribute", "MapNestedAttribute"}
_NESTED_KINDS = {"ListNestedAttribute", "SetNestedAttribute", "MapNestedAttribute"}


def _go_tokens(src):
    """Go source -> (kind, value) tokens. Comments are dropped, string and
    backtick literals become one `str` token, identifier runs become `word`
    tokens, every other character is its own kind."""
    out, i, n = [], 0, len(src)
    while i < n:
        c = src[i]
        if c.isspace():
            i += 1
        elif src.startswith("//", i):
            j = src.find("\n", i)
            i = n if j < 0 else j
        elif src.startswith("/*", i):
            j = src.find("*/", i)
            i = n if j < 0 else j + 2
        elif c in "\"`":
            j = i + 1
            while j < n and src[j] != c:
                j += 2 if c == '"' and src[j] == "\\" else 1
            out.append(("str", src[i + 1:j]))
            i = j + 1
        elif c.isalnum() or c in "._":
            j = i
            while j < n and (src[j].isalnum() or src[j] in "._"):
                j += 1
            out.append(("word", src[i:j]))
            i = j
        else:
            out.append((c, c))
            i += 1
    return out


def _go_close(tk, i):
    """Index of the token closing the bracket at tk[i]."""
    depth = 0
    for j in range(i, len(tk)):
        if tk[j][0] == tk[i][0]:
            depth += 1
        elif tk[j][0] == _GO_PAIRS[tk[i][0]]:
            depth -= 1
            if depth == 0:
                return j
    return len(tk) - 1


def _go_depth(tk):
    return sum(1 for k, _ in tk if k in "{[(") - sum(1 for k, _ in tk if k in "}])")


def _go_split(tk):
    """Split tokens at top-level commas (empty parts dropped)."""
    parts, cur = [], []
    for t in tk:
        if t[0] == "," and _go_depth(cur) == 0:
            if cur:
                parts.append(cur)
            cur = []
        else:
            cur.append(t)
    if cur:
        parts.append(cur)
    return parts


def _go_kv(tk):
    """`Key: value` / `"key": value` -> (key, value tokens)."""
    for i, t in enumerate(tk):
        if t[0] == ":":
            return tk[0][1], tk[i + 1:]
    return None, []


def _go_fields(tk, i):
    """Fields of the composite literal whose `{` is tk[i]."""
    return dict(_go_kv(p) for p in _go_split(tk[i + 1:_go_close(tk, i)]))


def _go_head(tk):
    """(last identifier, opening bracket) of a `Type{` literal or `Func(` call."""
    m = _GO_HEAD_RE.match("".join(v for _, v in tk))
    return (m.group(1), m.group(2)) if m else (None, None)


def _go_true(tk):
    return _go_text(tk) == "true"


def _go_text(tk):
    return "".join(v for _, v in tk or [])


def _go_last_word(tk):
    """Last dotted identifier of a value (`types.StringType` -> `StringType`)."""
    words = [v for k, v in (tk or []) if k == "word"]
    return words[-1].split(".")[-1] if words else None


def _go_var_maps(tk):
    """name -> tokens of every `NAME = map[...]...{...}` definition, i.e. the
    package-level attribute maps real resources share between several
    nested objects (`Attributes: agsCustomConfigurationAttributes`)."""
    out = {}
    for i in range(len(tk) - 3):
        if tk[i][0] == "word" and tk[i + 1][0] == "=" and tk[i + 2] == ("word", "map") and tk[i + 3][0] == "[":
            out[tk[i][1]] = tk[i + 2:]
    return out


_VAR_MAPS = {}


def _go_attrs(tk):
    """`map[...]...{...}` literal (or the NAME of such a package-level map)
    -> name -> node ({} when it is neither)."""
    out = {}
    if tk is not None and len(tk) == 1 and tk[0][0] == "word" and tk[0][1] in _VAR_MAPS:
        tk = _VAR_MAPS[tk[0][1]]
    i = next((k for k, t in enumerate(tk or []) if t[0] == "{"), None)
    if i is None:
        return out
    for part in _go_split(tk[i + 1:_go_close(tk, i)]):
        key, val = _go_kv(part)
        if key is not None:
            out[key] = _go_node(val)
    return out


def _go_nested(tk):
    """NestedAttributeObject / NestedBlockObject literal -> an `obj` node with
    the merged Attributes + Blocks children (None when absent)."""
    if tk is None or _go_head(tk)[0] not in ("NestedAttributeObject", "NestedBlockObject"):
        return None
    fields = _go_fields(tk, next(i for i, t in enumerate(tk) if t[0] == "{"))
    children = _go_attrs(fields.get("Attributes"))
    children.update(_go_attrs(fields.get("Blocks")))
    return {"type": "NestedAttributeObject", "kind": "obj", "children": children}


def _go_node(tk):
    """Value tokens of one Attributes / Blocks entry -> node."""
    name, bracket = _go_head(tk)
    if name is None:
        return {"kind": None}
    if bracket == "(":
        # `"timeouts": fooTimeoutsBlock(ctx)` / `resourcetimeouts.Block(ctx, ...)`
        return {"type": "Block", "kind": "block", "opaque": True, "children": {}} if name.endswith("Block") else {"kind": None}
    fields = _go_fields(tk, next(i for i, t in enumerate(tk) if t[0] == "{"))
    node = {"type": name, "kind": KIND_BY_TYPE.get(name), "required": _go_true(fields.get("Required")),
            "optional": _go_true(fields.get("Optional")), "computed": _go_true(fields.get("Computed")),
            "children": {}, "elem": None, "elem_type": _go_last_word(fields.get("ElementType")),
            "requires_replace": "RequiresReplace" in _go_text(fields.get("PlanModifiers")),
            "uses_state_for_unknown": "UseStateForUnknown" in _go_text(fields.get("PlanModifiers")),
            "write_only": _go_true(fields.get("WriteOnly")),
            "plan_modifiers": _go_text(fields.get("PlanModifiers")),
            "has_default": any(k.startswith("Default") for k in fields)}  # Default / DefaultValue / ...
    if name in _MAP_KINDS:
        node["kind"] = "map"
    if name in ("SingleNestedAttribute", "SingleNestedBlock", "ListNestedBlock", "SetNestedBlock"):
        # nested BLOCK types keep their children in NestedObject: NestedBlockObject
        nested = _go_nested(fields.get("NestedObject")) if name != "SingleNestedAttribute" else None
        node["children"] = dict(nested["children"]) if nested else _go_attrs(fields.get("Attributes"))
        if not nested:
            node["children"].update(_go_attrs(fields.get("Blocks")))
        if not node["children"]:
            node["opaque"] = True  # a block whose body cannot be seen is never descended into
    if name == "ObjectAttribute":
        node["opaque"] = True  # its shape comes from AttributeTypes, not a nested Attributes map
    if name in _NESTED_KINDS:
        node["elem"] = _go_nested(fields.get("NestedObject"))
    return node


def parse_schema(go_src):
    """Root node of the `schema.Schema{...}` literal of a resource file
    (None when the file declares no schema literal)."""
    tk = _go_tokens(go_src)
    _VAR_MAPS.clear()
    _VAR_MAPS.update(_go_var_maps(tk))
    for i, t in enumerate(tk):
        if t[0] == "{" and i > 0 and tk[i - 1][0] == "word" and tk[i - 1][1].split(".")[-1] == "Schema":
            fields = _go_fields(tk, i)
            children = _go_attrs(fields.get("Attributes"))
            children.update(_go_attrs(fields.get("Blocks")))
            return {"type": "Schema", "kind": "obj", "children": children, "required": True}
    return None


def schema_kinds(go_src):
    """name -> set of kinds ({obj,list,block,scalar}); name -> True when ALL its
    declarations are map-valued (so the keys inside are free)."""
    kinds, free = {}, {}
    for name, typ in DECL_RE.findall(go_src):
        kind = KIND_BY_TYPE.get(typ)
        if kind is None:
            continue
        kinds.setdefault(name, set()).add(kind)
        free[name] = free.get(name, True) and typ in FREE_KEY_TYPES
    for name in HELPER_BLOCK_RE.findall(go_src):
        kinds.setdefault(name, set()).add("block")
        free[name] = False
    return kinds, free


def strip_line(line):
    """Drop comments and string contents so brackets inside strings are ignored."""
    out, i, in_str = [], 0, False
    while i < len(line):
        c = line[i]
        if in_str:
            if c == "\\":
                i += 2
                continue
            if c == '"':
                in_str = False
                out.append('"')
            i += 1
            continue
        if c == '"':
            in_str = True
            out.append('"')
        elif c == "#" or line[i:i + 2] == "//":
            break
        else:
            out.append(c)
        i += 1
    return "".join(out)


LITERAL_RE = re.compile(r'^(?:"|-?\d|true\b|false\b)')
KEY_RE = re.compile(r'^\s*("?[\w-]+"?)\s*(=)?\s*(.*)$')


def check_hcl(hcl, kinds, free):
    """Return a list of human-readable problems for one HCL snippet."""
    problems = []
    stack = ["top"]  # frame kinds: top / schema / free / list
    heredoc = None
    for no, raw in enumerate(hcl.splitlines(), 1):
        if heredoc:
            if raw.strip() == heredoc:
                heredoc = None
            continue
        m = re.search(r"<<-?\s*(\w+)\s*$", raw)
        line = strip_line(raw)
        if m:
            heredoc = m.group(1)
        text = line.strip()
        if not text:
            continue

        opener_kind = "schema"  # kind of the frame pushed by the first opener
        km = KEY_RE.match(line)
        keyed = bool(km) and text[0] not in "{}[]"
        if keyed:
            key = km.group(1).strip('"')
            has_eq = bool(km.group(2))
            rest = km.group(3).lstrip()
            frame = stack[-1]
            if frame == "schema" and key in kinds:
                if rest.startswith("{"):
                    form = "obj" if has_eq else "block"
                elif rest.startswith("["):
                    form = "list" if has_eq else None
                elif has_eq and LITERAL_RE.match(rest):
                    # Only a positively-identified scalar literal is judged;
                    # `null`, references (var.x / local.x) and function calls
                    # are valid for every schema type.
                    form = "scalar"
                else:
                    form = None
                if form is not None and form not in kinds[key]:
                    want = " or ".join(FORM_HINT[k] for k in sorted(kinds[key]))
                    got = {"obj": f"{key} = {{ ... }}", "list": f"{key} = [ ... ]",
                           "block": f"{key} {{ ... }}", "scalar": f"{key} = <value>"}[form]
                    problems.append(f"line {no}: `{key}` is written as `{got}` but its schema type requires `{want.replace('name', key)}`")
            if frame in ("top",) and key in SKIP_TOP:
                opener_kind = "schema"
            elif frame == "schema" and key in kinds and free.get(key) and has_eq and rest.startswith("{"):
                opener_kind = "free"

        # Walk the brackets of the line to maintain the frame stack.
        first = True
        for ch in line:
            if ch in "{[":
                if ch == "[":
                    kind = "list"
                elif first and keyed:
                    kind = opener_kind
                elif stack[-1] == "free":
                    kind = "schema"
                else:
                    kind = "schema"
                stack.append(kind)
                first = False
            elif ch in "}]":
                if len(stack) > 1:
                    stack.pop()
        # `key = value` inside a free (map) frame that opens an object holds schema-less data
        # only at the key level; its nested object is a normal object value.
    if len(stack) != 1:
        problems.append("unbalanced brackets in the HCL example")
    return problems


HCL_FENCE_RE = re.compile(r"```hcl\n(.*?)```", re.S)

# ---------------------------------------------------------------------------
# HCL example parser + schema-aware (PATH-aware) check
# ---------------------------------------------------------------------------
_HCL_TOKEN_RE = re.compile(
    r'"(?:[^"\\]|\\.)*"'      # string literal
    r"|//[^\n]*|#[^\n]*"       # comment
    r"|\n"                     # newline
    r"|[A-Za-z_][\w-]*"        # identifier
    r"|-?\d+(?:\.\d+)?"        # number
    r"|[{}\[\]=,.()]"
    r"|\S"
)
_HCL_HEREDOC_RE = re.compile(r"<<-?(\w+)\n[\s\S]*?\n[ \t]*\1[ \t]*(?=\n|$)")
_HCL_FORM = {"obj": "{ ... }", "map": "{ ... }", "block": "{ ... }", "list": "[ ... ]", "scalar": "<value>"}
_ROOT_KINDS = {"resource": "resource", "data": "datasource", "action": "action", "ephemeral": "ephemeral"}
META_ARGS = {"count", "for_each", "provider", "lifecycle", "depends_on", "locals", "provisioner"}


def _hcl_tokens(hcl):
    """HCL -> (kind, value, line) tokens; comments dropped, strings atomic."""
    hcl = _HCL_HEREDOC_RE.sub(lambda m: '"heredoc"' + "\n" * m.group(0).count("\n"), hcl)
    out, line = [], 1
    for m in _HCL_TOKEN_RE.finditer(hcl):
        tok = m.group(0)
        if tok == "\n":
            line += 1
        elif tok.startswith(("//", "#")):
            continue
        elif tok.startswith('"'):
            out.append(("str", tok[1:-1], line))
        elif tok[0].isdigit() or tok[0] == "-":
            out.append(("num", tok, line))
        elif tok[0].isalpha() or tok[0] == "_":
            out.append(("id", tok, line))
        else:
            out.append((tok, tok, line))
    return out


def _hcl_skip_balanced(tk, i):
    """Index just past the group opened at tk[i] (`(` or `[`)."""
    depth = 0
    while i < len(tk):
        if tk[i][0] == "(":
            depth += 1
        elif tk[i][0] == ")":
            depth -= 1
            if depth == 0:
                return i + 1
        i += 1
    return i


def _hcl_parse_value(tk, i):
    """-> (form, children, next index); children = entries / (form, value) items."""
    if i >= len(tk):
        return None, [], i
    kind, value = tk[i][0], tk[i][1]
    if kind == "{":
        children, i = _hcl_parse_body(tk, i + 1, "}")
        return "obj", children, i
    if kind == "[":
        items, i = [], i + 1
        while i < len(tk) and tk[i][0] != "]":
            if tk[i][0] in ("nl", ","):
                i += 1
                continue
            if tk[i][0] not in ("str", "num", "id", "{", "["):
                i += 1  # stray token (masked value such as 100043****45)
                continue
            item_form, item_children, i = _hcl_parse_value(tk, i)
            items.append((item_form, item_children))
        return "list", items, i + 1
    if kind in ("str", "num"):
        return "scalar", value, i + 1
    if kind == "id":
        if value in ("true", "false"):
            return "scalar", value, i + 1
        if value == "null":
            return "null", None, i + 1
        i += 1  # reference / function call: skip the dotted chain and its arguments
        while i < len(tk) and tk[i][0] == ".":
            i += 2
        if i < len(tk) and tk[i][0] == "(":
            i = _hcl_skip_balanced(tk, i)
        return "ref", None, i
    return None, [], i + 1  # stray token: skip it


def _hcl_parse_entry(tk, i):
    line = tk[i][2]
    if tk[i][0] not in ("str", "id"):
        form, _, i = _hcl_parse_value(tk, i)
        return {"key": "", "eq": False, "form": form, "children": [], "line": line}, i
    key, i = tk[i][1], i + 1
    labels = []
    while i < len(tk) and tk[i][0] == "str":
        labels.append(tk[i][1])
        i += 1
    eq = i < len(tk) and tk[i][0] == "="
    if eq:
        i += 1
    form, children, i = _hcl_parse_value(tk, i)
    if not eq and form == "obj":
        form = "block"  # `name { ... }` / `resource "a" "b" { ... }`
    return {"key": key, "labels": labels, "eq": eq, "form": form, "children": children, "line": line}, i


def _hcl_parse_body(tk, i, closer):
    entries = []
    while i < len(tk):
        if tk[i][0] in ("nl", ","):
            i += 1
        elif closer is not None and tk[i][0] == closer:
            return entries, i + 1
        elif tk[i][0] in ("str", "id"):
            entry, i = _hcl_parse_entry(tk, i)
            entries.append(entry)
        else:
            # a stray token (e.g. the `*` of a masked value such as 100043****45): skip the line
            while i < len(tk) and tk[i][0] != "nl":
                i += 1
    return entries, i


def _check_body(entries, node, path, problems):
    """Check the HCL entries written under `node` against its children."""
    if node.get("opaque"):
        return
    children = node.get("children") or {}
    for e in entries:
        if not path and e["key"] in META_ARGS:
            continue  # count / for_each / lifecycle / depends_on ... are not schema attributes
        p = f"{path}.{e['key']}" if path else e["key"]
        child = children.get(e["key"])
        if child is None:
            problems.append(f"line {e['line']}: `{p}` does not exist in the schema")
            continue
        if child.get("computed") and not child.get("optional") and not child.get("required"):
            problems.append(f"line {e['line']}: `{p}` is Computed-only and must not be set in the example")
            continue
        form = e["form"]
        if form in (None, "ref", "null"):
            continue  # references / null / function results are valid for every schema type
        kind = child["kind"]
        if kind is None:
            if (form == "block") != child["type"].endswith("Block"):
                problems.append(f"line {e['line']}: `{p}` is written as `{_hcl_written(e)}` but its schema type "
                                f"{child['type']} requires `{p}{' { ... }' if child['type'].endswith('Block') else ' = ...'}`")
            continue
        if form != ("obj" if kind == "map" else kind):
            problems.append(f"line {e['line']}: `{p}` is written as `{_hcl_written(e)}` but its schema type "
                            f"{child.get('type') or 'Block'} requires "
                            f"`{p}{' { ... }' if kind == 'block' else ' = ' + _HCL_FORM[kind]}`")
            continue
        if kind == "obj":
            _check_body(e["children"], child, p, problems)
        elif kind == "block":
            _check_body(e["children"], child, p, problems)  # nested blocks: check their body too
        elif kind == "map":
            for v in e["children"]:
                if child.get("elem") is None or v["form"] in ("ref", "null"):
                    continue
                if v["form"] == "obj":
                    _check_body(v["children"], child["elem"], f"{p}.{v['key']}", problems)
                else:
                    problems.append(f"line {e['line']}: `{p}.{v['key']}` elements must be objects")
        elif kind == "list":
            for item in e["children"]:
                if child.get("elem") is None:
                    if item[0] == "obj":
                        problems.append(f"line {e['line']}: `{p}` elements must be scalar values")
                elif item[0] == "obj":
                    _check_body(item[1], child["elem"], f"{p}[]", problems)
                elif item[0] not in ("ref", "null"):
                    problems.append(f"line {e['line']}: `{p}` elements must be objects")
    for name, child in children.items():
        if child.get("required") and not any(e["key"] == name for e in entries):
            problems.append(f"`{path}.{name}` is Required but missing from the example" if path
                            else f"`{name}` is Required but missing from the example")


def _hcl_written(e):
    return f"{e['key']}{' = ' if e['eq'] else ' '}{_HCL_FORM.get(e['form'], '...')}"


def check_example(hcl, root, type_name, kind="resource"):
    """Return the schema-aware problems of one HCL snippet for the resource
    whose schema root / type name are given (line numbers are relative to
    the snippet). Terraform 1.14 actions take their inputs inside a nested
    `config { ... }` block of the `action` block, every other kind directly."""
    top, _ = _hcl_parse_body(_hcl_tokens(hcl), 0, None)
    problems, found = [], False
    for e in top:
        if e["form"] == "block" and _ROOT_KINDS.get(e["key"]) and e["labels"][:1] == [type_name]:
            found = True
            if kind == "action":
                configs = [c for c in e["children"] if c["key"] == "config" and c["form"] == "block"]
                if not configs:
                    problems.append(f"line {e['line']}: the inputs of an action block go inside a `config {{ ... }}` block")
                for config in configs:
                    _check_body(config["children"], root, "", problems)
            else:
                _check_body(e["children"], root, "", problems)
    if not found:
        problems.append(f"no `{type_name}` block in the example")
    return problems


def check_terraform_fmt(blocks):
    """`terraform fmt -` every HCL block; reports the blocks it would change.
    Skipped (no problems) when the `terraform` binary is not installed —
    `check_hcl_alignment` below covers the `=` padding unconditionally."""
    exe = shutil.which("terraform")
    if not exe:
        return []
    problems = []
    for block in blocks:
        try:
            out = subprocess.run([exe, "fmt", "-"], input=block, capture_output=True, text=True,
                                 timeout=30).stdout
        except (OSError, subprocess.SubprocessError):
            return []
        if out.strip() and out != block:
            problems.append("Example Usage is not `terraform fmt` clean (align `=` / indent as `terraform fmt` does)")
    return problems


_ALIGN_ATTR_RE = re.compile(r"^(\s*)([A-Za-z_][\w-]*)\s*=\s*(.*)$")
_OPEN = "{(["
_CLOSE = "})]"


def _strip_hcl_strings(line):
    """Drop string literals so brackets / `=` inside a value cannot confuse the
    alignment checker (HCL example strings do not span lines)."""
    out, i, n, quote = [], 0, len(line), None
    while i < n:
        c = line[i]
        if quote:
            if c == "\\":
                i += 2
                continue
            if c == quote:
                quote = None
        elif c in "\"'":
            quote = c
        else:
            out.append(c)
        i += 1
    return "".join(out)


def check_hcl_alignment(blocks):
    """`=` padding of every HCL block, WITHOUT the terraform binary so the rule
    holds in every environment (conventions section 6: the example must be
    `terraform fmt` clean).

    terraform fmt pads the `=` of a RUN of consecutive single-line attribute
    assignments to the longest key of that run. A blank line, a comment-only
    line, a nested block and a multi-line value all break the run (verified
    against terraform fmt, see _render). The example is edited by hand after
    `--draft` (placeholder values, trimming, dependency resources), so one
    inserted field leaves a misaligned run behind — the defect the ALB resource
    md shipped with in 2026-12.
    """
    problems = []
    for block in blocks:
        run, heredoc_end = [], None

        def flush():
            if len(run) < 2:
                run.clear()
                return
            indent, width = run[0][1], max(len(key) for _, _, key, _ in run)
            expected = indent + width + 1
            bad = [line_no for line_no, _, _, eq_col in run if eq_col != expected]
            if bad:
                problems.append(f"line {bad[0]}: a run of attributes is not `=`-aligned "
                                f"(pad every key of the run to the longest one, as `terraform fmt` does)")
            run.clear()

        for line_no, line in enumerate(block.splitlines(), 1):
            code = _strip_hcl_strings(line)
            if heredoc_end is not None:
                if code.strip() == heredoc_end:
                    heredoc_end = None
                continue
            m = _ALIGN_ATTR_RE.match(line)
            if not m:
                flush()
                continue
            value = m.group(3).strip()
            if value.startswith("<"):
                # `name = <<EOT`: a heredoc body is never aligned
                flush()
                heredoc_end = value.split("<<", 1)[1].lstrip("-").strip() or "EOT"
                continue
            if sum(code.count(o) for o in _OPEN) != sum(code.count(c) for c in _CLOSE):
                # a multi-line value (`= {`, `= [`, `= jsonencode({`) is never
                # aligned; its body lines are matched on their own
                flush()
                continue
            indent = len(m.group(1))
            if run and run[0][1] != indent:
                flush()
            run.append((line_no, indent, m.group(2), line.index("=")))
        flush()
    return problems


# ---------------------------------------------------------------------------
# Writing guide: the HCL form of every field, derived from the Go schema
# ---------------------------------------------------------------------------
_SCALAR_VALUE = {"StringAttribute": "string", "Int64Attribute": "number", "Int32Attribute": "number",
                 "Float64Attribute": "number", "Float32Attribute": "number", "NumberAttribute": "number",
                 "BoolAttribute": "bool"}
_ELEM_VALUE = {"StringType": "string", "Int64Type": "number", "Int32Type": "number", "Float64Type": "number",
               "Float32Type": "number", "NumberType": "number", "BoolType": "bool"}


def _flags(node):
    if node.get("required"):
        return "Required"
    parts = [k for k, f in (("Optional", "optional"), ("Computed", "computed")) if node.get(f)]
    return "+".join(parts) if parts else "-"


def schema_skeleton(go_src):
    """Line-by-line HCL writing guide for the Example Usage, derived from the
    Go schema: the exact form of every field at its real path (`= {` for
    object/map attributes, `= [` for list/set attributes, `name {` for
    blocks) with its flags. Write the example FROM this list; never decide
    the form by eye or from memory."""
    facts, root = go_facts(go_src), parse_schema(go_src)
    if root is None or not facts["type_name"]:
        return [f"(no schema.Schema literal / TypeName found in {facts})"]
    kind, type_name = facts["kind"], facts["type_name"]
    head = {"resource": f'resource "{type_name}" "example" {{', "datasource": f'data "{type_name}" "example" {{',
            "action": f'action "{type_name}" "example" {{', "ephemeral": f'ephemeral "{type_name}" "example" {{'}[kind]
    lines, depth = [head], 1
    if kind == "action":
        lines.append("\tconfig {  # Terraform 1.14: EVERY action input goes inside this block")
        depth = 2

    def tag(node):
        kind_ = node.get("kind")
        return "  # " + ", ".join([_flags(node)] + ([] if kind_ else ["unknown schema type"]))

    def walk(children, d):
        pad = "\t" * d
        for name, node in children.items():
            k = node.get("kind")
            if k == "block":
                lines.append(f"{pad}{name} {{ ... }}{tag(node)}  block: NO `=`")
            elif k == "scalar":
                lines.append(f"{pad}{name} = {_SCALAR_VALUE.get(node['type'], '...')}{tag(node)}")
            elif k == "obj":
                lines.append(f"{pad}{name} = {{{tag(node)}  attribute: ALWAYS `=`")
                walk(node.get("children") or {}, d + 1)
                lines.append(f"{pad}}}")
            elif k == "map":
                lines.append(f"{pad}{name} = {{{tag(node)}  attribute: ALWAYS `=`; keys are free")
                if node.get("elem"):
                    lines.append(f"{pad}\t<key> = {{")
                    walk(node["elem"].get("children") or {}, d + 2)
                    lines.append(f"{pad}\t}}")
                else:
                    lines.append(f"{pad}\t<key> = {_ELEM_VALUE.get(node.get('elem_type'), '...')}")
                lines.append(f"{pad}}}")
            elif k == "list":
                if node.get("elem"):
                    lines.append(f"{pad}{name} = [{tag(node)}  list of objects")
                    lines.append(f"{pad}\t{{")
                    walk(node["elem"].get("children") or {}, d + 2)
                    lines.extend([f"{pad}\t}},", f"{pad}]"])
                else:
                    lines.append(f"{pad}{name} = [{_ELEM_VALUE.get(node.get('elem_type'), '...')}, ...]{tag(node)}")
            else:
                lines.append(f"{pad}{name} = ...{tag(node)}")
    walk(root.get("children") or {}, depth)
    if kind == "action":
        lines.append("\t}")
    lines.append("}")
    return lines


# ---------------------------------------------------------------------------
# Draft generator: the WHOLE sibling md derived from the Go schema, so every
# field form, block, fence and blank line is right by construction. Values are
# `<name>` placeholders for the author to replace.
# ---------------------------------------------------------------------------
ACRONYMS = {"acl", "alb", "api", "as", "cbs", "cfs", "ci", "clb", "cls", "cdn", "cos", "db", "dns", "dts",
            "emr", "es", "fwm", "http", "https", "iam", "id", "ip", "kms", "nat", "nosql", "sdk", "sql",
            "ssl", "tcp", "tdmq", "teo", "tke", "udp", "vpn", "vpc", "waf"}
_PLACEHOLDER_RE = re.compile(r"<[a-z0-9_]+>")


def _human(type_name):
    """`tencentcloud_api_gateway_service_release` -> `API gateway service release`."""
    words = re.sub(r"^tencentcloud_", "", type_name).split("_")
    return " ".join(w.upper() if w in ACRONYMS else (w.capitalize() if i == 0 else w) for i, w in enumerate(words))


def _scalar_placeholder(node, name):
    if node["type"] in ("Int64Attribute", "Int32Attribute", "Float64Attribute", "Float32Attribute", "NumberAttribute"):
        return "0"
    return "false" if node["type"] == "BoolAttribute" else f"\"<{name}>\""


def _elem_placeholder(node, name):
    value = _ELEM_VALUE.get(node.get("elem_type"), "string")
    return {"number": "0", "bool": "false"}.get(value, f"\"<{name}>\"")


def _timeouts_lines(go_src):
    """Stages and default values of the `timeouts` block, read from the
    resourcetimeouts / actiontimeouts Opts literal and its descriptions."""
    lines = []
    for stage, key in (("create", "Create"), ("update", "Update"), ("delete", "Delete"), ("invoke", "Invoke")):
        if go_facts(go_src)["kind"] == "action":
            present = re.search(r"\bInvokeDescription\s*:", go_src) if key == "Invoke" else None
        else:
            present = re.search(rf"\b{key}\s*:\s*true\b", go_src)
        if not present:
            continue
        desc = re.search(rf"{key}Description\s*:\s*((?:\"(?:[^\"\\]|\\.)*\"\s*\+?\s*)+)", go_src)
        default = re.search(r"Default is `([^`]+)`", desc.group(1)) if desc else None
        lines.append(f"{stage} = \"{default.group(1) if default else '15m'}\"")
    return lines


def _render(children, go_src):
    """HCL lines of one object body, `=` aligned the way `terraform fmt` does.
    Computed-only attributes are never written in a configuration, so they
    are left out; everything else is shown in its schema-decided form."""
    items = []
    for name, node in children.items():
        if node.get("computed") and not (node.get("optional") or node.get("required")):
            continue
        kind = node.get("kind")
        if kind == "block":
            body = _timeouts_lines(go_src) if node.get("opaque") else _render(node.get("children") or {}, go_src)
            items.append(("raw", [f"{name} {{"] + [f"  {line}" for line in body] + ["}"] if body else [f"{name} {{}}"]))
        elif kind == "obj":
            items.append(("attr", name, ["{"] + _render(node.get("children") or {}, go_src) + ["}"]))
        elif kind == "map":
            if node.get("elem"):
                inner = ["<key> = {"] + [f"  {line}" for line in _render(node["elem"].get("children") or {}, go_src)] + ["}"]
                items.append(("attr", name, ["{"] + inner + ["}"]))
            else:
                items.append(("attr", name, ["{", f"<key> = {_elem_placeholder(node, name)}", "}"]))
        elif kind == "list":
            if node.get("elem"):
                inner = ["{"] + [f"  {line}" for line in _render(node["elem"].get("children") or {}, go_src)] + ["},"]
                items.append(("attr", name, ["["] + inner + ["]"]))
            else:
                items.append(("attr", name, [f"[{_elem_placeholder(node, name)}]"]))
        elif kind == "scalar":
            items.append(("attr", name, [_scalar_placeholder(node, name)]))
        else:
            items.append(("attr", name, ["..."]))
    # `terraform fmt` aligns `=` only across a RUN of consecutive single-line
    # attributes; a multi-line value (`= {`, `= [`) is never aligned and breaks
    # the run (verified against `terraform fmt`).
    out, run = [], []

    def flush():
        width = max([len(name) for _, name, _ in run] or [0])
        out.extend(f"{name.ljust(width)} = {value[0]}" for _, name, value in run)
        run.clear()

    for item in items:
        if item[0] == "attr" and len(item[2]) > 1:
            flush()
            out.append(f"{item[1]} = {item[2][0]}")
            # [opening bracket, ..., closing bracket]: the body is indented one
            # step, the closing bracket stays at the key's level
            out += [f"  {line}" for line in item[2][1:-1]] + item[2][-1:]
        elif item[0] == "attr":
            run.append(item)
        else:
            flush()
            out += item[1]
    flush()
    return out


def _import_segments(go_src, root):
    """(composite?, [segment names]): the id segments of a composite id are the
    Required + RequiresReplace string attributes, in schema order."""
    code = _go_text([(k, v + " ") for k, v in _go_tokens(go_src) if k != "str"])  # comments removed
    counts = ([int(n) for n in re.findall(r"IdParseErr\s*\(\s*[^,()]+,\s*(\d+)\s*\)", code)]
              + [len(_go_split(_go_tokens(part))) for part in re.findall(r"IdFormat\s*\(\s*([^()]*)\)", code)])
    count = max(counts or [1])
    if count < 2:
        return False, []
    segments = [name for name, node in root["children"].items()
                if node.get("required") and node.get("requires_replace") and node.get("type") == "StringAttribute"]
    return True, segments[:count] if len(segments) >= count else [f"segment_{i + 1}" for i in range(count)]


def draft_md(go_src):
    """(text, problems): a complete sibling md generated from the Go schema —
    description line, version NOTE (action / ephemeral only), Example Usage
    with every field in its schema-decided form, Import section exactly when
    the Go file supports import. `problems` is what the checker says about
    the draft once the `<...>` placeholders are replaced (placeholders left
    in the text are reported separately by the normal check)."""
    facts, root = go_facts(go_src), parse_schema(go_src)
    if root is None or not facts["type_name"]:
        raise SystemExit("cannot find the schema.Schema literal / resp.TypeName of this Go file")
    kind, type_name = facts["kind"], facts["type_name"]
    desc = re.search(r"Schema\{\s*Description:\s*((?:\"(?:[^\"\\]|\\.)*\"\s*\+?\s*)+)", go_src)
    description = "".join(json.loads(p) for p in re.findall(r'"(?:[^"\\]|\\.)*"', desc.group(1))) if desc else "<description>"

    body = _render(root["children"], go_src)
    if kind == "action":
        body = ["config {"] + [f"  {line}" for line in body] + ["}"]
    head = {"resource": "resource", "datasource": "data", "action": "action", "ephemeral": "ephemeral"}[kind]
    hcl = "\n".join([f'{head} "{type_name}" "example" {{'] + [f"  {line}" for line in body] + ["}"])

    lines = [description, ""]
    if kind in VERSION_NOTES:
        lines += [VERSION_NOTES[kind], ""]
    lines += ["Example Usage", "", "```hcl", hcl, "```"]
    if kind == "resource" and facts["has_import"]:
        composite, segments = _import_segments(go_src, root)
        if composite:
            what = "the composite id " + "#".join(segments)
            value = "#".join(f"<{segment}>" for segment in segments)
        elif "BuildToken()" in _go_text([(k, v) for k, v in _go_tokens(go_src) if k != "str"]):
            # form B (account-level / global singleton): the id is provider-minted
            # and carries no cloud meaning
            what, value = "any non-empty id", "<id>"
        else:
            what, value = "the id", "<id>"
        lines += ["", "Import", "", f"{_human(type_name)} can be imported using {what}, e.g.", "",
                  "```", f"terraform import {type_name}.example {value}", "```"]
    text = "\n".join(lines) + "\n"

    concrete = _PLACEHOLDER_RE.sub(lambda m: m.group(0)[1:-1].replace("_", "-"), text)
    problems = check_structure(concrete.splitlines(), "draft", facts)
    for block in HCL_FENCE_RE.findall(concrete):
        problems += check_example(block, root, type_name, kind)
    return text, problems
IMPORT_CMD_RE = re.compile(r"^\s*\$?\s*terraform\s+import\b")
SECTION_HEADINGS = {"Example Usage", "Import"}


TYPE_NAME_RE = re.compile(r'resp\.TypeName\s*=\s*"([^"]+)"')
IMPORT_TARGET_RE = re.compile(r"^\s*(\$?)\s*terraform\s+import\s+([\w.-]+)")
# Import support comes in three shapes: the fw.WithImportByID embedding, the
# ResourceWithImportState compile-time assertion, or a hand-written ImportState
# method (composite ids / form-B configs). The method shape must be detected
# too — a resource with a custom ImportState DOES import, and treating it as
# unsupported both false-positives on its md and makes --draft drop the
# Import section.
IMPORT_STATE_METHOD_RE = re.compile(r"^func \([^)]*\) ImportState\(", re.M)
VERSION_NOTES = {
    "action": "~> **NOTE:** Actions are supported in HashiCorp Terraform version 1.14 and later.",
    "ephemeral": "~> **NOTE:** Ephemeral Resources are supported in HashiCorp Terraform version 1.10 and later.",
}


def go_facts(go_src):
    """Type name, kind and import support declared by a resource Go file."""
    m = TYPE_NAME_RE.search(go_src)
    kind = next((k for imp, k in (("/action/schema", "action"), ("/datasource/schema", "datasource"),
                                  ("/ephemeral/schema", "ephemeral")) if imp in go_src), "resource")
    has_import = ("fw.WithImportByID" in go_src
                  or "resource.ResourceWithImportState" in go_src
                  or IMPORT_STATE_METHOD_RE.search(go_src) is not None)
    return {"type_name": m.group(1) if m else None, "kind": kind, "has_import": has_import}


def _visible(lines):
    """[(line no, line)] with HTML comments removed (TEMPLATE notes are invisible to readers)."""
    out, in_comment = [], False
    for no, line in enumerate(lines, 1):
        s = line
        if in_comment:
            if "-->" not in s:
                continue
            in_comment, s = False, s.split("-->", 1)[1]
        while "<!--" in s:
            head, tail = s.split("<!--", 1)
            if "-->" in tail:
                s = head + tail.split("-->", 1)[1]
            else:
                s, in_comment = head, True
        out.append((no, s))
    return out


def _prose_after(text, heading):
    """True when the first non-empty line after `heading` is prose, not a code fence."""
    idx = text.index(heading)
    return any(text[idx + 1:]) and not next(s for s in text[idx + 1:] if s).startswith("```")


def _md_fences(vis):
    """Code fences of the visible lines -> ([(tag, body)], unclosed tag or None)."""
    fences, tag, body = [], None, []
    for s in vis:
        if tag is None:
            if s.strip().startswith("```"):
                tag, body = s.strip(), []
        elif s.strip() == "```":
            fences.append((tag, body))
            tag = None
        else:
            body.append(s)
    return fences, tag


def check_structure(lines, md_path, facts=None):
    """Markdown structure per conventions section 6 / sibling_md_template:
    a blank line after every heading ("Example Usage", "Import"), HCL examples
    fenced with ```hcl, the terraform import command fenced with a BARE ```
    (it is a CLI command, not HCL) and naming the resource's own type, the
    one-line description without underscores, the version NOTE only for
    action / ephemeral_resource, and an Import section exactly when the Go
    file supports import."""
    facts = facts or {}
    problems = []
    for no, line in enumerate(lines):
        if line.strip() in SECTION_HEADINGS and no + 1 < len(lines) and lines[no + 1].strip():
            problems.append(f"line {no + 1}: `{line.strip()}` must be followed by a blank line")

    vis = _visible(lines)
    for no, line in vis:
        for placeholder in _PLACEHOLDER_RE.findall(line):
            problems.append(f"line {no}: placeholder `{placeholder}` left in the md — replace it with a pseudo value")
    text = [s.strip() for _, s in vis]
    fences, unclosed = _md_fences([s for _, s in vis])
    if unclosed is not None:
        problems.append("unclosed code fence")

    first = next((s for s in text if s), "")
    if not first or first.startswith("#"):
        problems.append("the file must start with a one-line description, without a heading")
    elif "_" in re.sub(r"`[^`]*`", "", first):
        problems.append("the one-line description contains an underscore (write the resource name as words)")

    if text.count("Example Usage") != 1:
        problems.append("expected exactly one standalone `Example Usage` line")
    elif not any(tag == "```hcl" for tag, _ in fences):
        problems.append("the Example Usage code fence must be ```hcl")

    kind, type_name = facts.get("kind", "resource"), facts.get("type_name")
    visible_text = "\n".join(text)
    for note_kind, note in VERSION_NOTES.items():
        if (note in visible_text) != (kind == note_kind):
            problems.append(f"the version NOTE must appear for `{note_kind}` resources only")

    has_import_section = "Import" in text
    import_cmds = [b for _, body in fences for b in body if IMPORT_CMD_RE.match(b)]
    if facts:
        if kind == "resource" and facts.get("has_import"):
            if not has_import_section:
                problems.append("the Go file supports import, but the md has no `Import` section")
            elif not _prose_after(text, "Import"):
                problems.append("`Import` must be followed by a prose line, then the code fence")
        elif has_import_section:
            problems.append(f"a `{kind}` without ImportState support must not declare an `Import` section")
        for cmd in import_cmds:
            m = IMPORT_TARGET_RE.match(cmd)
            if m.group(1):
                problems.append("the terraform import command must not start with a `$` shell prompt")
            if type_name and m.group(2).split(".")[0] != type_name:
                problems.append(f"the terraform import command names `{m.group(2).split('.')[0]}`, "
                                f"but the Go file declares `{type_name}`")
    for tag, body in fences:
        if tag == "```hcl" and any(IMPORT_CMD_RE.match(b) for b in body):
            problems.append("the terraform import fence must be a bare ``` (it is a CLI command, not HCL)")
    return problems


def check_schema_flags(go_src):
    """Attribute flag combinations, checked mechanically instead of by eye
    (conventions section 2). Three of them are forms Terraform / the
    framework reject when the provider schema is loaded (verified against
    Terraform v1.15 + framework v1.19 with a probe provider; the messages
    quote the real diagnostics): Required+Computed and Required+Optional are
    rejected by Terraform core, a flag-less attribute by the framework. The
    fourth is the project's own hard rule: NO attribute carries a `Default`
    (an API-side default is described in Description only). It also enforces
    the UseStateForUnknown decision table (conventions section 2 rule 5):
    not used by default; allowed on a stable Optional+Computed+RequiresReplace
    attribute and on stable identifier attributes (id / *_id / arn / *_arn),
    reported elsewhere. Blocks carry no flags and are skipped.

    Nested `PlanModifiers` are NOT a defect by themselves: the framework
    executes them when the parent object/block plan is known and non-null
    (NestedAttributeObjectPlanModify / NestedBlockObjectPlanModify walk the
    child attributes). The project policy still forbids `UseStateForUnknown`
    outside the top-level `id` — see the rule below.
    """
    root, problems = parse_schema(go_src), []
    if re.search(r'/(?:resource|datasource|action|ephemeral)/schema/[a-z0-9]*default"', go_src):
        problems.append("a `schema/*default` package is imported: no attribute may carry a Default "
                        "(describe the API default in Description only)")

    def walk(children, path, nested):
        for name, node in children.items():
            p = f"{path}.{name}" if path else name
            kind = node.get("kind")
            if "UseStateForUnknown" in (node.get("plan_modifiers") or ""):
                # Decision table (conventions section 2 rule 5): NOT used by
                # default. The mechanical sides of the table:
                #  - recommended on a top-level Optional+Computed+RequiresReplace
                #    attribute (rule 6): without it an omitted value is planned
                #    UNKNOWN, differs from the known prior state, RequiresReplace
                #    fires and EVERY plan replaces the resource (verified against
                #    Terraform v1.15);
                #  - as needed on stable identifier attributes (id / *_id / arn
                #    / *_arn);
                #  - reported anywhere else — ordinary Computed, ordinary
                #    Optional+Computed, nested: a blanket modifier invites
                #    stale plans and "inconsistent result after apply". Accept
                #    "(known after apply)" and resolve it in the apply read-back.
                # Whether an API value is stable cannot be checked mechanically:
                # a reported attribute needs a documented reason or no modifier.
                identifier = re.fullmatch(r"(?:[a-z0-9]+_)?(?:id|arn)", name) is not None
                stable_oc_rr = node.get("optional") and node.get("computed") and node.get("requires_replace")
                if nested or not (identifier or stable_oc_rr):
                    problems.append(f"`{p}`: UseStateForUnknown is not used by default — it is recommended on a stable "
                                    "Optional+Computed+RequiresReplace attribute and used as needed on stable identifier "
                                    "attributes (id / *_id / arn / *_arn); elsewhere accept (known after apply) and "
                                    "resolve it in the apply read-back")
            if kind is None or (node.get("type") or "").endswith("Block"):
                pass
            elif not (node.get("required") or node.get("optional") or node.get("computed")):
                problems.append(f"`{p}`: no Required / Optional / Computed flag — Terraform fails to load the schema: \"must have Required, Optional, or Computed set\"")
            else:
                if node.get("has_default"):
                    problems.append(f"`{p}`: Default is forbidden in generated schemas — an API-side default "
                                    "(\"defaults to X\") is stated in Description only, never set with Default")
                if node.get("required") and node.get("computed"):
                    problems.append(f"`{p}`: Required+Computed is rejected by Terraform: \"cannot set both Computed and Required\" — use Optional+Computed")
                if node.get("required") and node.get("optional"):
                    problems.append(f"`{p}`: Required and Optional are both set — rejected by Terraform: \"cannot set both Optional and Required\"")
            if node.get("children"):
                walk(node["children"], p, True)
            if node.get("elem") and node["elem"].get("children"):
                walk(node["elem"]["children"], p + "[]", True)

    if root is not None:
        walk(root["children"], "", False)
    return problems


def _go_blank(src):
    """Source with comments, raw strings and string literals blanked (braces
    in prose or in strings must not confuse brace / paren counting)."""
    text = check_go_symbols.strip_comments(src)
    text = re.sub(r"`[^`]*`", "``", text)
    return re.sub(r'"(?:[^"\\\n]|\\.)*"', '""', text)


def _go_block(text, start):
    """`{ ... }` block starting at text[start] (a `{`)."""
    depth = 0
    for i in range(start, len(text)):
        depth += text[i] == "{"
        depth -= text[i] == "}"
        if depth == 0:
            return text[start:i + 1]
    return text[start:]


def _go_method_body(src, method):
    """Body of `func (r *T) <method>(ctx context.Context, ...) { ... }`
    (None when the file has no such method)."""
    text = _go_blank(src)
    m = re.search(r"\nfunc \([a-z]+ \*?\w+\) %s\(ctx context.Context" % method, text)
    return _go_block(text, text.index("{", m.start())) if m else None


def _go_plan_closure(src, entry_body, var="plan"):
    """The entry method body plus every function body it (transitively) hands
    `var` / `&var` to (default `plan`) — the shared `applyXxx(ctx, service,
    &plan, ...)` of a config resource, an `expandXxx(ctx, plan, ...)` helper,
    the `refreshXxx(ctx, &state, ...)` of Read ... Attribute access then lives
    in those helpers, so the analysis must follow them."""
    text, seen, todo, bodies = _go_blank(src), set(), [entry_body], []
    while todo and len(seen) < 64:
        body = todo.pop()
        bodies.append(body)
        for m in re.finditer(r"(?<![&\w.])&?%s\b" % var, body):
            i, depth = m.start(), 0
            while i > 0:  # walk back to the `(` of the call that receives plan
                ch = body[i - 1]
                if ch in ")]":
                    depth += 1
                elif ch in "([":
                    if depth == 0:
                        break
                    depth -= 1
                i -= 1
            called = re.search(r"([A-Za-z_]\w*)$", body[:i - 1]) if i > 0 else None
            key = called.group(1) if called else None
            if not key or key in seen:
                continue
            seen.add(key)
            f = re.search(r"\nfunc (?:\([a-z]+ \*?\w+\) )?%s\(" % key, text)
            if f:  # methods of the framework (resp.State.Set) are not in this file
                todo.append(_go_block(text, text.index("{", f.start())))
    return "".join(bodies)


def check_write_coverage(go_src):
    """Consistency between the schema and the write path of a managed resource
    (conventions section 7.0 rule 17), checked mechanically:

    PICK-ONE  an attribute whose change Update acts on (`!plan.X.Equal(state.X)`
              is a trigger of a write API) must not carry RequiresReplace:
              Terraform replaces the resource instead, so the Update code is
              dead and the description "updated in place" is a lie. (A
              RequiresReplace locator merely CARRIED in a request as addressing
              context is fine and is not reported.)
    LOST      a RequiresReplace attribute Create does not send: a changed value
              replaces the resource and is still never applied.
    DROPPED   a settable attribute no write request ever sends: the cloud never
              sees the value while state records it.

    Resources only (a datasource / action / ephemeral has no Update)."""
    facts, root = go_facts(go_src), parse_schema(go_src)
    if root is None or facts["kind"] != "resource":
        return []
    create_body, update_body = _go_method_body(go_src, "Create"), _go_method_body(go_src, "Update")
    if not create_body or not update_body:
        return []
    create, update = _go_plan_closure(go_src, create_body), _go_plan_closure(go_src, update_body)

    problems, fields = [], {}
    for fname, tag in re.findall(r"\n\s*(\w+)\s+[\w.\[\]*]+\s+`tfsdk:\"(\w+)\"`", go_src):
        fields[tag] = fname
    for name, node in root["children"].items():
        kind, field = node.get("kind"), fields.get(name)
        if kind is None or kind == "block" or name in ("id", "timeouts") or not field:
            continue
        if not (node.get("required") or node.get("optional")):  # Computed-only output
            continue
        if node.get("write_only"):  # never in the plan: Create/Update read it from req.Config
            continue
        read = r"\bplan\.%s\b(?![ \t]*=[^=])" % field  # a READ, not `plan.X = ...`
        in_create = re.search(read, create)
        in_update = re.search(read, update)
        guarded = re.search(r"plan\.%s\.Equal\(state\.%s\)" % (field, field), update_body)
        if guarded and node.get("requires_replace"):
            problems.append(f"`{name}`: RequiresReplace, yet Update modifies it when it changes — pick ONE: in-place "
                            "update (drop RequiresReplace) or replacement (drop the Update code); as written the Update "
                            "code is dead and a change needlessly replaces the resource")
        if node.get("requires_replace") and not in_create:
            problems.append(f"`{name}`: RequiresReplace, yet Create does not send it — a changed value replaces the "
                            "resource and is STILL not applied to the cloud (state records a value the cloud never got)")
        if not in_create and not in_update:
            problems.append(f"`{name}`: settable, but no write request ever sends it — the value is silently dropped")
        # A RequiresReplace attribute must not differ from its prior state
        # when the user did NOT touch it — otherwise every plan replaces the
        # resource (both shapes verified against Terraform v1.15):
        #   PERPETUAL-1: Optional+Computed is planned UNKNOWN whenever the
        #     config omits it (and the plan has any change), unknown != the
        #     known prior state => RequiresReplace fires on every plan.
        #   PERPETUAL-2: a plain Optional attribute is planned NULL when the
        #     config omits it; if Read refreshes the cloud value into state,
        #     "cloud value -> null" is a change => replacement on every plan.
        #     With RequiresReplaceIfConfigured instead of RequiresReplace the
        #     config-null case never triggers replacement, so the noise stays a
        #     diff (no replacement) — allowed but discouraged; still flagged
        #     because the cloud-echo difference is unresolvable noise.
        if (node.get("optional") and node.get("computed") and node.get("requires_replace")
                and not node.get("uses_state_for_unknown")):
            problems.append(f"`{name}`: Optional+Computed+RequiresReplace WITHOUT UseStateForUnknown — when the config "
                            "omits it Terraform plans it unknown, which differs from the known prior state, so "
                            "RequiresReplace fires and EVERY plan replaces the resource")
        read_body = _go_plan_closure(go_src, _go_method_body(go_src, "Read") or "", var="state")
        if node.get("optional") and not node.get("computed") and node.get("requires_replace") and re.search(
                r"\b\w+\.%s\s*=[^=\n]*(OrPrev|ValueOrNull|ValueOrEmpty)\(" % field, read_body):
            problems.append(f"`{name}`: Optional+RequiresReplace, yet Read refreshes the cloud value into it — when "
                            "the config omits it the plan shows `<cloud value> -> null` on every plan (and with "
                            "RequiresReplace it also replaces the resource); stop refreshing it in Read (keep it "
                            "user-set only), or switch the modifier to RequiresReplaceIfConfigured() so a "
                            "config-null change never replaces")
        if not in_create and in_update and not node.get("requires_replace"):
            problems.append(f"`{name}`: update-only (sent by Update, not by Create) — a value configured at creation is "
                            "recorded in state but never applied: later plans see no change. Either send it right "
                            "after the create (a create-time apply of the update API) or confirm the API really "
                            "lacks it and mark it TODO(human)")
    return problems


def check_pair(go_path, md_path=None):
    go_path = pathlib.Path(go_path)
    md_path = pathlib.Path(md_path) if md_path else go_path.with_suffix(".md")
    go_src = go_path.read_text()
    facts = go_facts(go_src)
    # the schema / flag checks never need the md: report them even when the
    # sibling md is still missing, so one run lists everything to fix
    out = [f"{go_path}: schema: {p}" for p in check_schema_flags(go_src)]
    out += [f"{go_path}: schema: {p}" for p in check_write_coverage(go_src)]
    if not md_path.exists():
        return out + [f"{md_path}: sibling md missing"]
    md_text = md_path.read_text()
    out += [f"{md_path}: {p}" for p in check_structure(md_text.splitlines(), md_path, facts)]
    root = parse_schema(go_src)
    blocks = HCL_FENCE_RE.findall(md_text)
    if root is None or not facts["type_name"]:
        out.append(f"{md_path}: cannot find the schema literal / TypeName of {go_path}, "
                   "schema-aware check skipped")
    else:
        found = [check_example(block, root, facts["type_name"], facts["kind"]) for block in blocks]
        # an md may hold several HCL blocks (e.g. a dependency resource): the
        # resource's own block only has to exist in one of them
        missing = f"no `{facts['type_name']}` block in the example"
        if any(missing not in problems for problems in found):
            found = [[p for p in problems if p != missing] for problems in found]
        for problems in found:
            out += [f"{md_path}: {p}" for p in problems]
    align = check_hcl_alignment(blocks)
    out += [f"{md_path}: {p}" for p in align]
    if not align:
        # the terraform binary additionally catches indentation differences; the
        # python alignment check above already covers the `=` padding everywhere
        out += [f"{md_path}: {p}" for p in check_terraform_fmt(blocks)]
    return out


def framework_pairs():
    pairs = []
    for gof in sorted((REPO / "tencentcloud/services").rglob("*.go")):
        if gof.name.endswith("_test.go"):
            continue
        md = gof.with_suffix(".md")
        if md.exists() and "terraform-plugin-framework/" in gof.read_text():
            pairs.append((gof, md))
    return pairs


def check_doc_examples():
    """The templates and skill docs themselves must never teach a wrong form.
    Names and kinds come from the demo schemas in the *.go.tmpl files; every
    doc line that STARTS with `name = {` / `name = [` / `name {` is judged
    against them (table rows and inline code spans never start a line)."""
    tdir = REPO / "tencentcloud/framework/templates"
    kinds, free = {}, {}
    for tmpl in sorted(tdir.glob("*.go.tmpl")):
        k, f = schema_kinds(tmpl.read_text())
        for name, ks in k.items():
            kinds.setdefault(name, set()).update(ks)
            free[name] = free.get(name, True) and f[name]
    docs = sorted(tdir.glob("*.md")) + sorted((REPO / ".codebuddy/skills").glob("tf-fw-codegen*/**/*.md"))
    problems = []
    line_re = re.compile(r"^\s*(\w+)\s*(=)?\s*([{\[])")
    for doc in docs:
        in_fence = False
        for no, raw in enumerate(doc.read_text().splitlines(), 1):
            if raw.lstrip().startswith("```"):
                in_fence = not in_fence
                continue
            m = line_re.match(strip_line(raw))
            if not m or m.group(1) not in kinds:
                continue
            name, has_eq, opener = m.group(1), bool(m.group(2)), m.group(3)
            form = ("obj" if has_eq else "block") if opener == "{" else ("list" if has_eq else None)
            if form is not None and form not in kinds[name]:
                rel = doc.relative_to(REPO)
                problems.append(f"{rel}: line {no}: `{name}` is shown in the wrong HCL form for its schema type")
    # the sibling md template must pass the SAME schema-aware rules as a real
    # resource: its example targets the general template's demo resource.
    gen = (tdir / "general_template.go.tmpl").read_text()
    k, f = schema_kinds(gen)
    facts = go_facts(gen)
    sibling_lines = (tdir / "sibling_md_template.md").read_text().splitlines()
    for p in check_structure(sibling_lines, "sibling_md_template.md", facts):
        problems.append(f"sibling_md_template.md: {p}")
    for block in HCL_FENCE_RE.findall("\n".join(sibling_lines)):
        for p in check_hcl(block, k, f) + check_example(block, parse_schema(gen), facts["type_name"]):
            problems.append(f"sibling_md_template.md: {p}")
    return problems


_SELFTEST_GO = '''	resp.TypeName = "tencentcloud_demo_widget"
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "x"},
			"name": schema.StringAttribute{Required: true},
			"enc": schema.SingleNestedAttribute{Optional: true, Computed: true,
				PlanModifiers: []planmodifier.Object{objectplanmodifier.RequiresReplace()},
				Attributes: map[string]schema.Attribute{
					"sse_type": schema.StringAttribute{Required: true},
				}},
			"rules": schema.ListNestedAttribute{Optional: true, NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{"name": schema.StringAttribute{Optional: true}}}},
			"envs": schema.MapNestedAttribute{Optional: true, Computed: true, NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{"role": schema.StringAttribute{Optional: true}}}},
			"labels": schema.MapAttribute{Optional: true, ElementType: types.StringType},
			"zones": schema.SetAttribute{Optional: true, ElementType: types.StringType},
			"shared": schema.SingleNestedAttribute{Optional: true, Attributes: demoSharedAttributes},
			"nested": schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{
				Attributes: map[string]schema.Attribute{"inner": schema.StringAttribute{Required: true}}}},
			// "commented": schema.StringAttribute{Optional: true},
		},
		Blocks: map[string]schema.Block{"timeouts": demoWidgetTimeoutsBlock(ctx)},
	}
	// the package-level attribute map that `shared` reuses
	var demoSharedAttributes = map[string]schema.Attribute{
		"shared_key": schema.StringAttribute{Optional: true},
	}
'''


def selftest_schema():
    """The schema-aware checker must catch every wrong form, unknown field,
    missing Required field, Computed-only field and structural defect, and
    accept every right one."""
    go_src = _SELFTEST_GO
    root, name = parse_schema(go_src), "tencentcloud_demo_widget"
    assert root is not None and set(root["children"]) == {"id", "name", "enc", "rules", "envs", "labels", "zones", "shared", "nested", "timeouts"}, root
    assert root["children"]["rules"]["elem"]["children"]["name"]["optional"], root["children"]["rules"]
    assert "shared_key" in root["children"]["shared"]["children"], root["children"]["shared"]

    def run(body):
        return check_example('resource "tencentcloud_demo_widget" "example" {\n' + body + '\n}\n', root, name)

    good = [
        '  name = "a"\n  enc = { sse_type = "AES256" }',
        '  name = "a"\n  enc = {\n    sse_type = "AES256"\n  }',
        '  name = "a"\n  rules = [\n    {\n      name = "r1"\n    },\n    { name = "r2" },\n  ]',
        '  name = "a"\n  rules = []',
        '  name = "a"\n  envs = { prod = { role = "r" } }\n  labels = { spec = "free key, not a block" }\n  zones = ["a", "b"]',
        '  name = "a"\n  timeouts {\n    create = "15m"\n  }',
        '  name = var.name\n  enc = null\n  rules = var.rules\n  zones = null',
        '  name = "a" # trailing comment\n  zones = [\n    "a",\n  ]',
        '  name = "a"\n  shared = { shared_key = "k" }',
        '  name = "a"\n  zones = [100043****45]',
    ]
    for body in good:
        assert run(body) == [], (body, run(body))
    bad = {
        "enc written as block": ('  name = "a"\n  enc {\n    sse_type = "x"\n  }', "`enc` is written as `enc { ... }`"),
        "enc written as string": ('  name = "a"\n  enc = "x"', "`enc` is written as `enc = <value>`"),
        "enc written as list": ('  name = "a"\n  enc = []', "`enc` is written as `enc = [ ... ]`"),
        "unknown field at depth 1": ('  name = "a"\n  unknow = 1', "`unknow` does not exist in the schema"),
        "unknown field at depth 2": ('  name = "a"\n  enc = { sse = "x" }', "`enc.sse` does not exist"),
        "unknown field in map value": ('  name = "a"\n  envs = { prod = { rol = "x" } }', "`envs.prod.rol` does not exist"),
        "unknown field in list element": ('  name = "a"\n  rules = [{ nam = "r" }]', "`rules[].nam` does not exist"),
        "Required missing at root": ('  zones = ["a"]', "`name` is Required but missing"),
        "Required missing at depth 2": ('  name = "a"\n  enc = {}', "`enc.sse_type` is Required but missing"),
        "Computed-only set": ('  name = "a"\n  id = "x"', "`id` is Computed-only"),
        "rules written as block": ('  name = "a"\n  rules {\n    name = "r"\n  }', "`rules` is written as `rules { ... }`"),
        "rules written as object": ('  name = "a"\n  rules = {\n    name = "r"\n  }', "`rules` is written as `rules = { ... }`"),
        "list element not an object": ('  name = "a"\n  rules = ["r"]', "`rules` elements must be objects"),
        "scalar list given objects": ('  name = "a"\n  zones = [{ a = 1 }]', "`zones` elements must be scalar values"),
        "timeouts written as attr": ('  name = "a"\n  timeouts = {\n    create = "1m"\n  }', "`timeouts` is written as `timeouts = { ... }`"),
        "zones written as block": ('  name = "a"\n  zones {\n  }', "`zones` is written as `zones { ... }`"),
        "labels written as block": ('  name = "a"\n  labels {\n  }', "`labels` is written as `labels { ... }`"),
        "scalar written as block": ('  name {\n  }', "`name` is written as `name { ... }`"),
        "scalar written as object": ('  name = {\n  }', "`name` is written as `name = { ... }`"),
        "map value written as scalar": ('  name = "a"\n  envs = { prod = "x" }', "`envs.prod` elements"),
        "unknown field inside a nested block": ('  name = "a"\n  nested {\n    unknow = 1\n  }', "`nested.unknow` does not exist"),
        "Required missing inside a nested block": ('  name = "a"\n  nested {\n  }', "`nested.inner` is Required"),
        "unknown field in shared attribute map": ('  name = "a"\n  shared = { other = "x" }', "`shared.other` does not exist"),
    }
    for label, (body, needle) in bad.items():
        got = run(body)
        assert got and needle in got[0], f"selftest: schema-aware detector missed `{label}`: {got}"
    other = 'resource "tencentcloud_vpc" "example" {\n  name = "a"\n}\n\nresource "tencentcloud_demo_widget" "example" {\n  unknow = 1\n}\n'
    got = check_example(other, root, name)
    assert len(got) == 2 and "`unknow` does not exist" in got[0] and "`name` is Required" in got[1], got
    assert check_example('resource "tencentcloud_vpc" "example" {\n  name = "a"\n}\n', root, name) == \
        ["no `tencentcloud_demo_widget` block in the example"]
    assert check_example('data "tencentcloud_demo_widget" "example" {\n  name = "a"\n}\n', root, name) == []

    # the schema-flag checker mirrors the framework's own validation
    assert check_schema_flags(go_src) == [], check_schema_flags(go_src)
    id_decl = '"id": schema.StringAttribute{Computed: true, Description: "x"},'
    nested_ok = '"name": schema.StringAttribute{Optional: true}}}},'
    bad_flags = {
        "Required+Computed": (id_decl, '"id": schema.StringAttribute{Required: true, Computed: true},', "Required+Computed is rejected by Terraform"),
        "Default on an Optional+Computed attribute": (id_decl, '"id": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("x")},',
                                                      "Default is forbidden in generated schemas"),
        "Default on a plain Optional attribute": (id_decl, '"id": schema.StringAttribute{Optional: true, DefaultValue: types.StringValue("x")},',
                                                  "Default is forbidden in generated schemas"),
        "no flag at all": (id_decl, '"id": schema.StringAttribute{Description: "x"},', "no Required / Optional / Computed flag"),
        "Required and Optional": (id_decl, '"id": schema.StringAttribute{Required: true, Optional: true},', "Required and Optional are both set"),
        "error inside a nested list element": (nested_ok, nested_ok.replace("Optional: true", "Required: true, Computed: true"),
                                               "`rules[].name`: Required+Computed is rejected by Terraform"),
    }
    for label, (old, new, needle) in bad_flags.items():
        assert go_src.count(old) == 1, label
        got = check_schema_flags(go_src.replace(old, new))
        assert got and needle in " | ".join(got), f"selftest: schema-flag checker missed `{label}`: {got}"
    imported = check_schema_flags(go_src + '\n// import ".../resource/schema/stringdefault"\n')
    assert imported and "default` package is imported" in imported[0], imported

    # the templates themselves must never contain a Default
    for tmpl in sorted((REPO / "tencentcloud/framework/templates").glob("*.go.tmpl")):
        src = tmpl.read_text()
        assert not re.search(r"^\s*(\w*DefaultValue|Default)\s*:", src, re.M), f"{tmpl.name} declares a Default"
        assert not re.search(r"resource/schema/\w*default\"", src), f"{tmpl.name} imports a default package"
        assert check_schema_flags(src) == [], (tmpl.name, check_schema_flags(src))

    # the write-coverage checker must catch every schema-vs-Update contradiction
    general = (REPO / "tencentcloud/framework/templates/general_template.go.tmpl").read_text()
    assert check_write_coverage(general) == [], check_write_coverage(general)
    remark_decl = '\t\t\t"remark": schema.StringAttribute{\n\t\t\t\tOptional:    true,\n\t\t\t\tComputed:    true,\n'
    remark_field = '\tRemark   types.String `tfsdk:"remark"`    // Optional + Computed\n'
    assert general.count(remark_decl) == 1 and general.count(remark_field) == 1

    def mutated(decl_extra="", new_attr=None, extra_update_line=""):
        src = general.replace(remark_decl, remark_decl + decl_extra)
        if new_attr:  # (name, decl, go type): declared in the schema + the model, referenced nowhere
            src = src.replace(remark_field, remark_field + f'\tNew{new_attr[0].title()} {new_attr[2]} `tfsdk:"{new_attr[0]}"`\n')
            src = src.replace(remark_decl, f'\t\t\t"{new_attr[0]}": schema.StringAttribute{{{new_attr[1]}}},\n' + remark_decl)
        return src.replace("\t\tmodifyWidgetRequest.Remark = fwHelper.StringPointerFromValue(plan.Remark)\n",
                            "\t\tmodifyWidgetRequest.Remark = fwHelper.StringPointerFromValue(plan.Remark)\n" + extra_update_line)

    for label, (src, needle) in {
        "RequiresReplace on an attribute Update modifies": (
            mutated(decl_extra='\t\t\t\tPlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},\n'),
            "`remark`: RequiresReplace, yet Update modifies it"),
        "RequiresReplace attribute Create never sends": (
            mutated(new_attr=("lost", "Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}", "types.String")),
            "`lost`: RequiresReplace, yet Create does not send it"),
        "settable attribute no request ever sends": (
            mutated(new_attr=("dropped", "Optional: true", "types.String")),
            "`dropped`: settable, but no write request ever sends it"),
        "update-only attribute": (
            general.replace("\tcreateWidgetRequest.Remark = fwHelper.StringPointerFromValue(plan.Remark)\n", ""),
            "`remark`: update-only (sent by Update, not by Create)"),
        "a RequiresReplace locator merely carried in an update request is fine": (
            mutated(extra_update_line='\t\tmodifyWidgetRequest.ZoneId = fwHelper.StringPointerFromValue(plan.ZoneId)\n'), None),
        "Optional+Computed+RequiresReplace without UseStateForUnknown": (
            general.replace("\t\t\t\t\tlistplanmodifier.UseStateForUnknown(),\n", ""),
            "`tags`: Optional+Computed+RequiresReplace WITHOUT UseStateForUnknown"),
        "plain Optional+RequiresReplace refreshed by Read": (
            general.replace('\t\t\t\tComputed:    true,\n\t\t\t\tElementType: types.StringType,\n\t\t\t\tDescription: "Tag list.",',
                            '\t\t\t\tElementType: types.StringType,\n\t\t\t\tDescription: "Tag list.",')
                   .replace("\t\t\t\t\tlistplanmodifier.UseStateForUnknown(),\n", ""),
            "`tags`: Optional+RequiresReplace, yet Read refreshes"),
    }.items():
        got = check_write_coverage(src)
        if needle is None:
            assert not any("`zone_id`" in g for g in got), (label, got)
        else:
            assert any(needle in g for g in got), f"selftest: write-coverage checker missed `{label}`: {got}"

    # the writing guide must state the right form for every kind of field
    guide = "\n".join(schema_skeleton(go_src))
    for needle in ("\tname = string  # Required", "\tenc = {  # Optional+Computed  attribute: ALWAYS `=`",
                   "\t\tsse_type = string  # Required", "\trules = [  # Optional  list of objects",
                   "\t\t\tname = string  # Optional", "\tenvs = {", "\tlabels = {", "\tzones = [string, ...]  # Optional",
                   "\ttimeouts { ... }  # -  block: NO `=`", "\tshared = {"):
        assert needle in guide, (needle, guide)
    assert schema_skeleton(go_src + '\n// import ".../action/schema"\n')[-2:] == ["\t}", "}"], "action inputs must sit inside `config { }`"

    # Terraform 1.14 actions: inputs go inside a `config { ... }` block
    act = 'action "tencentcloud_demo_widget" "example" {\n  config {\n    name = "a"\n    timeouts {\n      invoke = "5m"\n    }\n  }\n\n  lifecycle {\n    action_trigger {\n      after_create = true\n    }\n  }\n}\n'
    assert check_example(act, root, name, "action") == [], check_example(act, root, name, "action")
    got = check_example('action "tencentcloud_demo_widget" "example" {\n  name = "a"\n}\n', root, name, "action")
    assert got == ["line 1: the inputs of an action block go inside a `config { ... }` block"], got
    got = check_example('action "tencentcloud_demo_widget" "example" {\n  config {\n    nam = "a"\n  }\n}\n', root, name, "action")
    assert got and "`nam` does not exist" in got[0] and "`name` is Required" in got[1], got
    assert check_example('resource "tencentcloud_demo_widget" "example" {\n  name = "a"\n  lifecycle {\n    create_before_destroy = true\n  }\n}\n',
                         root, name) == []

    # structure detector with Go facts
    ok = ["Provides a demo widget.", "", "Example Usage", "", "```hcl", 'resource "tencentcloud_demo_widget" "example" {',
          '  name = "a"', "}", "```", "", "Import", "", "Demo widget can be imported using the id, e.g.", "",
          "```", "terraform import tencentcloud_demo_widget.example widget-12345", "```"]
    imp = {"kind": "resource", "type_name": "tencentcloud_demo_widget", "has_import": True}
    assert check_structure(ok, "x.md", imp) == [], check_structure(ok, "x.md", imp)
    structure_bad = {
        "no Import section": (ok[:9], "no `Import` section"),
        "import names another type": ([l.replace("import tencentcloud_demo_widget.example", "import tencentcloud_demo.example") for l in ok],
                                      "declares `tencentcloud_demo_widget`"),
        "import with $ prompt": ([l.replace("terraform import", "$ terraform import") for l in ok], "must not start with a `$`"),
        "Import heading without prose": (ok[:12] + ok[14:], "followed by a prose line"),
        "action NOTE on a resource": (["Provides a demo widget.", VERSION_NOTES["action"], ""] + ok[1:], "must appear for `action` resources only"),
        "underscore in description": (["Provides a demo_widget."] + ok[1:], "contains an underscore"),
        "no Example Usage": ([l for l in ok if l != "Example Usage"], "exactly one standalone `Example Usage`"),
    }
    for label, (lines, needle) in structure_bad.items():
        got = check_structure(lines, "x.md", imp)
        assert got and needle in " | ".join(got), f"selftest: structure detector missed `{label}`: {got}"
    act = {"kind": "action", "type_name": "tencentcloud_demo_restart_widget", "has_import": False}
    act_ok = ["Provides an action.", "", VERSION_NOTES["action"], "", "Example Usage", "", "```hcl",
              'action "tencentcloud_demo_restart_widget" "example" {\n  widget_id = "w"\n}', "```"]
    assert check_structure(act_ok, "a.md", act) == [], check_structure(act_ok, "a.md", act)
    assert check_structure(ok[:1] + ["", "Example Usage", "", "```hcl", "```"], "a.md", act), "missing action NOTE not caught"
    assert check_structure(act_ok + ["", "Import", "", "x", "", "```", "```"], "a.md", act), "Import on an action not caught"
    # the `=` padding check is pure python: it must work with NO terraform binary
    assert check_hcl_alignment(['resource "a" "b" {\n  name = "x"\n  zone  = "y"\n}\n']), "align: unaligned `=` not caught"
    assert check_hcl_alignment(['resource "a" "b" {\n  name = "x"\n  zone = "y"\n}\n']) == [], "align: clean block reported"
    assert check_hcl_alignment(['resource "a" "b" {\n  tags         = ["k"]\n  display_name = "x"\n}\n']) == [], \
        "align: a single-line list must stay in the run (terraform fmt aligns it)"
    assert check_hcl_alignment(['resource "a" "b" {\n  tags = ["k"]\n  display_name = "x"\n}\n']), \
        "align: a single-line list must take part in the alignment run"
    assert check_hcl_alignment(['resource "a" "b" {\n  x = {\n    aa  = 1\n    b   = 2\n  }\n}\n']), \
        "align: over-padded keys inside a nested object not caught"
    if shutil.which("terraform"):
        assert check_terraform_fmt(['resource "a" "b" {\n  name = "x"\n  zone  = "y"\n}\n']), "fmt: unaligned `=` not caught"
        assert check_terraform_fmt(['resource "a" "b" {\n  name = "x"\n  zone = "y"\n}\n']) == [], "fmt: clean block reported"


def selftest_draft():
    """The draft generator must produce, for every template, a sibling md that
    passes the checker itself (once the placeholders are replaced) and is
    `terraform fmt` clean."""
    tdir = REPO / "tencentcloud/framework/templates"
    drafts = {}
    for tmpl in sorted(tdir.glob("*.go.tmpl")):
        if go_facts(tmpl.read_text())["type_name"] and parse_schema(tmpl.read_text()) is not None:
            drafts[tmpl.name], problems = draft_md(tmpl.read_text())
            assert problems == [], (tmpl.name, problems, drafts[tmpl.name])
    expect = {
        "general_template.go.tmpl": ['name    = "<name>"', 'zone_id = "<zone_id>"', "timeouts {", 'create = "15m"',
                                     "Demo widget can be imported using the id, e.g.", "terraform import tencentcloud_demo_widget.example <id>"],
        "config_template.go.tmpl": ["instance_id = \"<instance_id>\"\n  settings = {", "retention_days = 0", "enabled        = false"],
        "global_config_template.go.tmpl": ["settings = {", "can be imported using any non-empty id, e.g.",
                                           "terraform import tencentcloud_demo_account_quota.example <id>"],
        "attachment_template.go.tmpl": ["using the composite id gadget_id#widget_id, e.g.",
                                        "terraform import tencentcloud_demo_widget_attachment.example <gadget_id>#<widget_id>"],
        "datasource_template.go.tmpl": ['widget_ids = ["<widget_ids>"]'],
        "action_template.go.tmpl": ["config {", 'widget_id = "<widget_id>"', 'invoke = "15m"', VERSION_NOTES["action"]],
        "ephemeral_resource_template.go.tmpl": ["duration  = 0", VERSION_NOTES["ephemeral"]],
    }
    for name, needles in expect.items():
        for needle in needles:
            assert needle in drafts[name], (name, needle, drafts[name])
    for name in ("datasource_template.go.tmpl", "action_template.go.tmpl", "ephemeral_resource_template.go.tmpl"):
        assert "\nImport\n" not in drafts[name], name
    assert "instance_id" not in drafts["global_config_template.go.tmpl"]
    assert VERSION_NOTES["action"] not in drafts["general_template.go.tmpl"]
    # shapes the templates do not contain (list/map of objects, nested blocks)
    # are covered by the selftest_schema fixture, which has all of them
    shaped, problems = draft_md(_SELFTEST_GO)
    assert problems == [], (problems, shaped)
    for needle in ('  rules = [\n    {\n      name = "<name>"\n    },\n  ]\n  envs = {\n    <key> = {\n      role = "<role>"\n    }\n  }',
                   '  nested {\n    inner = "<inner>"\n  }',
                   '  labels = {\n    <key> = "<labels>"\n  }\n  zones = ["<zones>"]'):
        assert needle in shaped, (needle, shaped)
    if shutil.which("terraform"):
        for name, text in drafts.items():
            blocks = HCL_FENCE_RE.findall(_PLACEHOLDER_RE.sub("x", text))
            assert check_terraform_fmt(blocks) == [], (name, "draft is not terraform fmt clean", text)


def selftest():
    """Every detector must catch every wrong form and accept every right one."""
    selftest_schema()
    selftest_draft()
    src = '''
        "enc": schema.SingleNestedAttribute{
        "rules": schema.ListNestedAttribute{
        "labels": schema.MapAttribute{
        "tags": schema.ListNestedBlock{
        "spec": schema.SingleNestedBlock{
        "name": schema.StringAttribute{
        "zones": schema.SetAttribute{
        "envs": schema.MapNestedAttribute{
        "timeouts": fooTimeoutsBlock(ctx),
'''


    kinds, free = schema_kinds(src)
    good = '''resource "x" "y" {
  name = "a"
  enc = {
    name = "n"
  }
  rules = [
    {
      name = "r1"
    },
    { name = "r2" },
  ]
  labels = {
    spec = "free key, not a block"
  }
  tags {
    name = "t1"
  }
  tags {
    name = "t2"
  }
  spec {
    name = "s"
  }
  zones = ["a", "b"]
  envs = {
    prod = {
      name = "p"
    }
  }
  timeouts {
    create = "15m"
  }
  enc = null
  rules = var.rules
  zones = null
  command = <<EOT
enc {
EOT
}'''
    assert check_hcl(good, kinds, free) == [], check_hcl(good, kinds, free)
    bad = {
        "enc written as block": ('resource "x" "y" {\n  enc {\n    name = "n"\n  }\n}', "enc"),
        "rules written as block": ('resource "x" "y" {\n  rules {\n    name = "r"\n  }\n}', "rules"),
        "rules written as object": ('resource "x" "y" {\n  rules = {\n    name = "r"\n  }\n}', "rules"),
        "tags written as list attr": ('resource "x" "y" {\n  tags = [{\n    name = "r"\n  }]\n}', "tags"),
        "spec written as object attr": ('resource "x" "y" {\n  spec = {\n    name = "r"\n  }\n}', "spec"),
        "enc written as string literal": ('resource "x" "y" {\n  enc = "x"\n}', "enc"),
        "timeouts written as attr": ('resource "x" "y" {\n  timeouts = {\n    create = "1m"\n  }\n}', "timeouts"),
        "zones written as block": ('resource "x" "y" {\n  zones {\n  }\n}', "zones"),
        "labels written as block": ('resource "x" "y" {\n  labels {\n  }\n}', "labels"),
        "scalar written as block": ('resource "x" "y" {\n  name {\n  }\n}', "name"),
        "nested wrong form": ('resource "x" "y" {\n  enc = {\n    spec = {\n    }\n  }\n}', "spec"),
        "nested inside list": ('resource "x" "y" {\n  rules = [\n    {\n      enc {\n      }\n    },\n  ]\n}', "enc"),
        "inside map value": ('resource "x" "y" {\n  envs = {\n    prod = {\n      enc {\n      }\n    }\n  }\n}', "enc"),
    }
    for label, (hcl, name) in bad.items():
        got = check_hcl(hcl, kinds, free)
        assert got and f"`{name}`" in got[0], f"selftest: detector missed `{label}`: {got}"
    assert check_hcl('resource "x" "y" {\n  enc = {\n', kinds, free), "selftest: unbalanced not caught"

    # structure detector: heading blank lines and fence language tags
    ok_md = ["Provides a demo.", "", "Example Usage", "", "```hcl", "resource \"x\" \"y\" {}", "```", "", "Import", "", "Demo can be imported using the id, e.g.", "", "```", "terraform import x.y 1", "```"]
    assert check_structure(ok_md, "x.md") == [], check_structure(ok_md, "x.md")
    bad_md = {
        "no blank after Example Usage": (["Example Usage", "```hcl", "```"], "Example Usage"),
        "no blank after Import": (["Import", "Demo can be imported, e.g."], "Import"),
        "hcl-tagged import fence": (["Import", "", "e.g.", "", "```hcl", "terraform import x.y 1", "```"], "terraform import"),
    }
    for label, (lines, needle) in bad_md.items():
        got = check_structure(lines, "x.md")
        assert got and needle in " | ".join(got), f"selftest: structure detector missed `{label}`: {got}"


def main(argv):
    selftest()
    if argv[:1] == ["--draft"]:
        files = [a for a in argv[1:] if a != "--write"]
        if len(files) != 1:
            print(__doc__)
            return 2
        go_path = pathlib.Path(files[0])
        text, problems = draft_md(go_path.read_text())
        print(text, end="")
        if problems:
            print(f"--- WARNING: the generated draft fails its own checker (report this): {problems}", file=sys.stderr)
        if "--write" in argv:
            md = go_path.with_suffix(".md")
            if md.exists():
                print(f"--- {md} already exists, not overwritten", file=sys.stderr)
                return 1
            md.write_text(text)
            print(f"--- written {md}", file=sys.stderr)
        return 0
    if argv[:1] == ["--skeleton"]:
        for g in argv[1:]:
            print(f"--- HCL writing guide for {g} (write the Example Usage from this list)")
            print("\n".join(schema_skeleton(pathlib.Path(g).read_text())))
        return 0
    if argv == ["--all"]:
        pairs = framework_pairs()
        problems = []
        for gof, md in pairs:
            problems += check_pair(gof, md)
        problems += check_doc_examples()
        print(f"--- framework resource audit (md HCL + schema flags; {len(pairs)} resources): {len(problems)} problem(s)")
    elif argv:
        problems = []
        for g in argv:
            problems += check_pair(g)
        print(f"--- framework resource audit ({len(argv)} file(s)): {len(problems)} problem(s)")
    else:
        print(__doc__)
        return 2
    for line in problems:
        print("   ", line)
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
