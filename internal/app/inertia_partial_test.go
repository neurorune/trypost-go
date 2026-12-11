package app

import (
	"net/http/httptest"
	"testing"
)

func TestPartialPropsOnly(t *testing.T) {
	r := httptest.NewRequest("GET", "/schedule", nil)
	r.Header.Set("X-Inertia", "true")
	r.Header.Set("X-Inertia-Partial-Component", "publish/Index")
	r.Header.Set("X-Inertia-Partial-Data", "notes, post")
	props := map[string]any{
		"notes":  []any{"a"},
		"post":   map[string]any{"id": "p1"},
		"posts":  map[string]any{"data": []any{"p1", "p2"}},
		"errors": map[string]string{},
	}

	got := partialProps(r, "publish/Index", props)

	if _, ok := got["posts"]; ok {
		t.Fatal("posts should be dropped on a partial reload that did not request it")
	}
	if _, ok := got["notes"]; !ok {
		t.Fatal("requested notes prop is missing")
	}
	if _, ok := got["post"]; !ok {
		t.Fatal("requested post prop is missing")
	}
	if _, ok := got["errors"]; !ok {
		t.Fatal("errors must always be included")
	}
}

func TestPartialPropsExcept(t *testing.T) {
	r := httptest.NewRequest("GET", "/schedule", nil)
	r.Header.Set("X-Inertia", "true")
	r.Header.Set("X-Inertia-Partial-Component", "publish/Index")
	r.Header.Set("X-Inertia-Partial-Except", "posts")
	props := map[string]any{"posts": []any{1}, "notes": []any{2}}

	got := partialProps(r, "publish/Index", props)

	if _, ok := got["posts"]; ok {
		t.Fatal("excepted posts prop must be dropped")
	}
	if _, ok := got["notes"]; !ok {
		t.Fatal("non-excepted notes prop must stay")
	}
}

func TestPartialPropsIgnoresOtherComponent(t *testing.T) {
	r := httptest.NewRequest("GET", "/schedule", nil)
	r.Header.Set("X-Inertia", "true")
	r.Header.Set("X-Inertia-Partial-Component", "create/Ideas")
	r.Header.Set("X-Inertia-Partial-Data", "notes")
	props := map[string]any{"notes": []any{1}, "posts": []any{2}}

	got := partialProps(r, "publish/Index", props)

	if len(got) != len(props) {
		t.Fatalf("partial headers for another component must not filter props: got %v", got)
	}
}

func TestPartialPropsDottedPathsKeepAncestors(t *testing.T) {
	r := httptest.NewRequest("GET", "/create/ideas", nil)
	r.Header.Set("X-Inertia", "true")
	r.Header.Set("X-Inertia-Partial-Component", "create/Ideas")
	r.Header.Set("X-Inertia-Partial-Data", "columns.unassigned,stages")
	props := map[string]any{"columns": map[string]any{"unassigned": 1}, "stages": []any{}, "ideas": 2}

	got := partialProps(r, "create/Ideas", props)

	if _, ok := got["columns"]; !ok {
		t.Fatal("a requested child path must keep its parent prop")
	}
	if _, ok := got["stages"]; !ok {
		t.Fatal("stages was requested")
	}
	if _, ok := got["ideas"]; ok {
		t.Fatal("ideas was not requested")
	}
}

func TestApplyResetDropsMergeAndFlagsScroll(t *testing.T) {
	r := httptest.NewRequest("GET", "/create/ideas", nil)
	r.Header.Set("X-Inertia-Reset", "columns.unassigned,columns.01a2b3")
	opts := renderOptions{
		Merge: []string{"columns.unassigned.data", "columns.01a2b3.data", "columns.free.data"},
		Scroll: map[string]any{
			"columns.unassigned": map[string]any{"currentPage": 1, "reset": false},
			"columns.free":       map[string]any{"currentPage": 1, "reset": false},
		},
	}

	got := applyReset(r, opts)

	if len(got.Merge) != 1 || got.Merge[0] != "columns.free.data" {
		t.Fatalf("reset merge props must be dropped: %v", got.Merge)
	}
	if meta := got.Scroll["columns.unassigned"].(map[string]any); meta["reset"] != true {
		t.Fatal("reset scroll prop must set reset=true")
	}
	if meta := got.Scroll["columns.free"].(map[string]any); meta["reset"] != false {
		t.Fatal("non-reset scroll prop must keep reset=false")
	}
}

func TestApplyResetWithoutHeaderIsNoop(t *testing.T) {
	r := httptest.NewRequest("GET", "/create/ideas", nil)
	opts := renderOptions{Merge: []string{"columns.unassigned.data"}}

	got := applyReset(r, opts)

	if len(got.Merge) != 1 {
		t.Fatalf("merge props must stay without a reset header: %v", got.Merge)
	}
}

func TestExpandMatchUsesFullPropPaths(t *testing.T) {
	got := expandMatch(
		[]string{"columns.unassigned.data", "posts.data"},
		[]string{"data.id"},
	)
	want := []string{"columns.unassigned.data.id", "posts.data.id"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
