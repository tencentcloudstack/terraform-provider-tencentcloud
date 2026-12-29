package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderAPIRefs(t *testing.T) {
	refs := map[string][]apiRef{
		"Delete": {{Product: "vpc", Action: "DeleteVpc", URL: "https://example.com/delete"}},
		"Create": {{Product: "vpc", Action: "CreateVpc", URL: "https://example.com/create"}},
		"Read":   {{Product: "vpc", Action: "DescribeVpcs", URL: ""}},
	}
	got := renderAPIRefs(refs)
	want := "This resource interacts with the following TencentCloud APIs:\n\n" +
		"* Create: [CreateVpc](https://example.com/create)\n" +
		"* Read: `DescribeVpcs`\n" +
		"* Delete: [DeleteVpc](https://example.com/delete)"
	if got != want {
		t.Errorf("renderAPIRefs mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderAPIRefsEmpty(t *testing.T) {
	if got := renderAPIRefs(nil); got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestIsAPIActionName(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"CreateVpc", true},
		{"CreateVpcWithContext", true}, // accepted, suffix stripped later
		{"callWithRetry", false},
		{"AwaitTask", false},
		{"WithHttpTransport", false},
		{"unexported", false},
		{"WithContext", false}, // pure suffix, stripping yields empty
	}
	for _, c := range cases {
		if got := isAPIActionName(c.in); got != c.want {
			t.Errorf("isAPIActionName(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestStripContextSuffix(t *testing.T) {
	if got := stripContextSuffix("CreateVpcWithContext"); got != "CreateVpc" {
		t.Errorf("stripContextSuffix = %q", got)
	}
	if got := stripContextSuffix("CreateVpc"); got != "CreateVpc" {
		t.Errorf("stripContextSuffix = %q", got)
	}
}

func TestRecvTypeName(t *testing.T) {
	if got := recvTypeName(nil); got != "" {
		t.Errorf("recvTypeName(nil) = %q", got)
	}
}

func TestRenderResourceAPISectionManualOverride(t *testing.T) {
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Skip("no repo root")
	}
	if _, err := os.Stat(filepath.Join(repoRoot, "tencentcloud", "services")); err != nil {
		t.Skip("not run from gendoc dir")
	}
	manual := "* Create: MyCustomApi"
	got := renderResourceAPISection(nil, repoRoot, "tencentcloud_vpc", nil, manual)
	if got != manual {
		t.Errorf("manual override not honored: got %q", got)
	}
}

func TestRenderAPIRefsNamelessAndLinkless(t *testing.T) {
	// Actions render as "Verb: [Action](url)" only — no descriptions. An
	// empty URL degrades to a bare code-quoted action name. Multiple
	// actions in one phase group under the phase label.
	refs := map[string][]apiRef{
		"Create": {
			{Product: "vpc", Action: "CreateVpc", URL: "https://example.com/create"},
			{Product: "vpc", Action: "NoUrl", URL: ""},
		},
	}
	got := renderAPIRefsFor("resource", refs)
	want := "This resource interacts with the following TencentCloud APIs:\n\n" +
		"* Create:\n" +
		"  - [CreateVpc](https://example.com/create)\n" +
		"  - `NoUrl`"
	if got != want {
		t.Errorf("render mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
	// Descriptions were removed from the section; none may leak back in.
	// (A bare " - " now legitimately appears in sub-bullets, so match the
	// description pattern: an action link/backtick followed by text.)
	if strings.Contains(got, "] - ") || strings.Contains(got, "` - ") {
		t.Error("description text leaked into the rendered section")
	}
}

func TestResolveAPISearchURLFallback(t *testing.T) {
	// An action without a catalogue page falls back to the international
	// site's search page for the action name.
	a := &apiAnalyzer{
		clientProd: map[string]string{"accesskey": "cam"},
		catalog:    &catalog{urlIdx: map[string]string{}},
	}
	ref := a.resolveAPI(apiCallKey{client: "accesskey", action: "CreateAccessKey"})
	if ref == nil {
		t.Fatal("expected a ref")
	}
	want := "https://www.tencentcloud.com/search/?wd=CreateAccessKey&type=document&lang=en"
	if ref.URL != want {
		t.Errorf("fallback URL = %q, want %q", ref.URL, want)
	}
}

func TestResolveAPICatalogHit(t *testing.T) {
	// An action present in the international catalogue resolves to its
	// docs page URL.
	a := &apiAnalyzer{
		clientProd: map[string]string{"accesskey": "cam"},
		catalog: &catalog{urlIdx: map[string]string{
			"cam.CreateAccessKey": "https://www.tencentcloud.com/document/api/1302/47414",
		}},
	}
	ref := a.resolveAPI(apiCallKey{client: "accesskey", action: "CreateAccessKey"})
	if ref == nil || ref.URL != "https://www.tencentcloud.com/document/api/1302/47414" {
		t.Fatalf("catalog hit failed: %+v", ref)
	}
}

func TestRenderAPIRefsSkipsEmptyVerbLists(t *testing.T) {
	// A map carrying only empty lists must render nothing, not a bare
	// lead-in sentence (P2 regression guard).
	refs := map[string][]apiRef{"Read": nil}
	if got := renderAPIRefsFor("resource", refs); got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestBalanceFences(t *testing.T) {
	// Real upstream shape: the Example Usage block is unclosed, so the
	// Import fence markers pair with it; the lone stray ``` in the middle
	// must be the one dropped, and the trailing fence must survive.
	in := "prose\n\n```hcl\nresource \"x\" {}\n\nImport\n\ne.g.\n\n```\nterraform import x y\n```\n\n```"
	got := balanceFences(in)
	if strings.Count(got, "```")%2 != 0 {
		t.Errorf("still unbalanced: %q", got)
	}
	if !strings.Contains(got, "terraform import x y") {
		t.Errorf("content lost: %q", got)
	}
	// A language-tagged opener (```hcl) must never be the one escaped.
	if !strings.Contains(got, "```hcl") {
		t.Errorf("lost the language-tagged opener: %q", got)
	}
	// The stray marker is escaped to literal text, not deleted.
	if !strings.Contains(got, "`"+"`"+"`") {
		t.Errorf("stray fence not escaped: %q", got)
	}
	// Balanced input passes through unchanged.
	ok := "```\ncode\n```"
	if got := balanceFences(ok); got != ok {
		t.Errorf("balanced input modified: %q", got)
	}
}

func TestCatalogSnapshotRoundTripAndFallback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "api-intl-snapshot.json")

	// Build a catalog and persist it.
	c := &catalog{urlIdx: map[string]string{
		"vpc.CreateVpc":         "https://www.tencentcloud.com/document/api/215/15774",
		"vpc.DescribeVpcs":      "https://www.tencentcloud.com/document/api/215/15778",
		"crs.DescribeInstances": "https://www.tencentcloud.com/document/api/236/15878",
	}}
	if err := c.saveSnapshot(path); err != nil {
		t.Fatalf("saveSnapshot: %v", err)
	}

	// Offline fallback: a fresh catalog loads the snapshot.
	offline := &catalog{urlIdx: map[string]string{}}
	if err := offline.loadSnapshot(path); err != nil {
		t.Fatalf("loadSnapshot: %v", err)
	}
	for k, want := range c.urlIdx {
		if got := offline.urlIdx[k]; got != want {
			t.Errorf("snapshot key %s: got %q, want %q", k, got, want)
		}
	}

	// resolveAPI falls back to the search URL when the snapshot lacks the
	// action but has the product.
	a := &apiAnalyzer{clientProd: map[string]string{"vpc": "vpc"}, catalog: offline}
	ref := a.resolveAPI(apiCallKey{client: "vpc", action: "CreateVpc"})
	if ref == nil || ref.URL != c.urlIdx["vpc.CreateVpc"] {
		t.Errorf("resolveAPI with snapshot: got %+v", ref)
	}
	ref = a.resolveAPI(apiCallKey{client: "vpc", action: "NoSuchAction"})
	if ref == nil || !strings.Contains(ref.URL, "www.tencentcloud.com/search/?wd=NoSuchAction") {
		t.Errorf("resolveAPI search fallback: got %+v", ref)
	}

	// Missing snapshot leaves the index empty (all search fallbacks).
	empty := &catalog{urlIdx: map[string]string{}}
	if err := empty.loadSnapshot(filepath.Join(dir, "missing.json")); err == nil {
		t.Errorf("expected error for missing snapshot")
	}
	if len(empty.urlIdx) != 0 {
		t.Errorf("expected empty index, got %d entries", len(empty.urlIdx))
	}
}

func TestAlignCatalogDeterministicOnTies(t *testing.T) {
	// Two docs products with identical action sets: the alias must be the
	// lexicographically smaller slug regardless of map iteration order.
	c := &catalog{urlIdx: map[string]string{
		"aaa.Act1": "u1", "aaa.Act2": "u2",
		"bbb.Act1": "u1", "bbb.Act2": "u2",
	}}
	known := map[string]map[string]bool{
		"sdk": {"Act1": true, "Act2": true},
	}
	for i := 0; i < 20; i++ {
		c.alignCatalogWithSDKProducts(known)
		if got := c.urlIdx["sdk.Act1"]; got != "u1" {
			t.Fatalf("iteration %d: sdk.Act1 = %q, want u1 (aaa alias)", i, got)
		}
	}
}

func TestRenderAPIRefsGroupsMultiItemPhases(t *testing.T) {
	// Phases with multiple APIs render as sub-bullets under the phase
	// label; single-API phases stay on one line.
	refs := map[string][]apiRef{
		"Delete": {
			{Product: "cam", Action: "DeleteServiceLinkedRole", URL: "https://example.com/delete"},
			{Product: "cam", Action: "GetRole", URL: "https://example.com/getrole"},
			{Product: "cam", Action: "GetServiceLinkedRoleDeletionStatus", URL: ""},
		},
		"Read": {{Product: "cam", Action: "GetRole", URL: "https://example.com/getrole"}},
	}
	got := renderAPIRefs(refs)
	want := "This resource interacts with the following TencentCloud APIs:\n\n" +
		"* Read: [GetRole](https://example.com/getrole)\n" +
		"* Delete:\n" +
		"  - [DeleteServiceLinkedRole](https://example.com/delete)\n" +
		"  - [GetRole](https://example.com/getrole)\n" +
		"  - `GetServiceLinkedRoleDeletionStatus`"
	if got != want {
		t.Errorf("renderAPIRefs mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

// TestAnalyzeLifecycleSkipsUnpassedVariadicGuard guards the false-positive fix
// for the API Reference section: a shared wait helper with an optional
// variadic `checks ...*jobCheck` parameter only calls the describe-side
// verification API (DescribeTargetGroupTargets) when a check is passed.
// Callers that pass no check must not inherit that API, while callers that do
// pass one must still report it.
func TestAnalyzeLifecycleSkipsUnpassedVariadicGuard(t *testing.T) {
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Skip("no repo root")
	}
	if _, err := os.Stat(filepath.Join(repoRoot, "tencentcloud", "services")); err != nil {
		t.Skip("not run from gendoc dir")
	}
	analyzer, err := newAPIAnalyzer(repoRoot, loadSnapshotCatalogOnly())
	if err != nil {
		t.Fatalf("newAPIAnalyzer: %v", err)
	}

	lifecycleActions := func(resName string) map[string]map[string]bool {
		resFile := findResourceFile(repoRoot, resName)
		if resFile == "" {
			t.Fatalf("resource file not found for %s", resName)
		}
		recv := frameworkResourceRecvType(analyzer, resFile, resName)
		out := map[string]map[string]bool{}
		for _, verb := range []string{"Create", "Read", "Update", "Delete"} {
			fd := analyzer.lookupMethodByReceiver(recv, verb)
			if fd == nil {
				continue
			}
			out[verb] = map[string]bool{}
			for _, ref := range analyzer.analyzeLifecycle(fd) {
				out[verb][ref.Action] = true
			}
		}
		return out
	}

	// Caller passing no variadic check: the check-only API must not appear.
	attachment := lifecycleActions("tencentcloud_alb_load_balancer_bandwidth_package_attachment")
	for _, verb := range []string{"Create", "Delete"} {
		if attachment[verb]["DescribeTargetGroupTargets"] {
			t.Errorf("%s of alb_load_balancer_bandwidth_package_attachment reports DescribeTargetGroupTargets, but it passes no variadic check", verb)
		}
		if !attachment[verb]["DescribeAsyncJobs"] {
			t.Errorf("%s of alb_load_balancer_bandwidth_package_attachment is missing DescribeAsyncJobs", verb)
		}
	}

	// Caller passing a variadic check: the guarded API must still appear.
	target := lifecycleActions("tencentcloud_alb_target_group_target")
	for _, verb := range []string{"Create", "Update", "Delete"} {
		if !target[verb]["DescribeTargetGroupTargets"] {
			t.Errorf("%s of alb_target_group_target is missing DescribeTargetGroupTargets", verb)
		}
	}
}
