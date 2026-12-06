package duxgo

import (
	"errors"
	"testing"
)

func TestRouterMatch(t *testing.T) {
	var r Router[string]
	routes := []struct {
		path  string
		value string
	}{
		{"/", "root"},
		{"/users/{id}", "user"},
		{"/users/{id}/posts/{post}", "post"},
		{"/static/{*rest}", "file"},
	}
	for _, route := range routes {
		if err := r.Insert(route.path, route.value); err != nil {
			t.Fatalf("insert %q: %v", route.path, err)
		}
	}

	cases := []struct {
		path   string
		value  string
		params []routerParam
		found  bool
	}{
		{"/", "root", nil, true},
		{"/users/42", "user", []routerParam{{"id", "42"}}, true},
		{"/users/42/posts/7", "post", []routerParam{{"id", "42"}, {"post", "7"}}, true},
		{"/static/a/b/c", "file", []routerParam{{"rest", "a/b/c"}}, true},
		{"/missing", "", nil, false},
	}
	for _, tc := range cases {
		v, params, found := r.Match(tc.path)
		if found != tc.found {
			t.Errorf("Match(%q) found = %v, want %v", tc.path, found, tc.found)
			continue
		}
		if !found {
			continue
		}
		if v != tc.value {
			t.Errorf("Match(%q) value = %q, want %q", tc.path, v, tc.value)
		}
		checkRouterParams(t, params, tc.params)
	}
}

func TestRouterMatchNoParam(t *testing.T) {
	var r Router[int]
	if err := r.Insert("/users/{id}", 7); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if err := r.Insert("/health", 1); err != nil {
		t.Fatalf("insert: %v", err)
	}

	if v, found := r.MatchNoParam("/users/42"); !found || v != 7 {
		t.Errorf("MatchNoParam(/users/42) = %d, %v; want 7, true", v, found)
	}
	if v, found := r.MatchNoParam("/health"); !found || v != 1 {
		t.Errorf("MatchNoParam(/health) = %d, %v; want 1, true", v, found)
	}
	if _, found := r.MatchNoParam("/missing"); found {
		t.Error("MatchNoParam(/missing) found = true")
	}
}

func TestRouterRemove(t *testing.T) {
	var r Router[int]
	for _, p := range []string{"/a/{id}", "/a/b", "/a/b/c"} {
		if err := r.Insert(p, 1); err != nil {
			t.Fatalf("insert %q: %v", p, err)
		}
	}
	if !r.Remove("/a/{id}") {
		t.Fatal("Remove(/a/{id}) = false")
	}
	if _, _, found := r.Match("/a/5"); found {
		t.Error("Match(/a/5) found after removal")
	}
	if r.Remove("/a/{id}") {
		t.Error("second Remove(/a/{id}) = true")
	}
	if _, found := r.MatchNoParam("/a/b/c"); !found {
		t.Error("MatchNoParam(/a/b/c) found = false")
	}
}

func TestRouterInsertErrors(t *testing.T) {
	var r Router[int]
	if err := r.Insert("/a/{id}", 1); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if err := r.Insert("/a/{id}", 2); !errors.Is(err, ErrPathAlreadyExists) {
		t.Errorf("duplicate insert error = %v, want ErrPathAlreadyExists", err)
	}
	if err := r.Insert("/a/{name}", 3); err == nil {
		t.Error("conflicting dynamic insert succeeded")
	}
	if err := r.Insert("/a}", 4); err == nil {
		t.Error("malformed path insert succeeded")
	}
	if err := r.Insert("/{*rest}/tail", 5); !errors.Is(err, ErrNonExhaustingWildcard) {
		t.Errorf("wildcard with suffix error = %v, want ErrNonExhaustingWildcard", err)
	}
}
