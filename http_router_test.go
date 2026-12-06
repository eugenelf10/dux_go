package duxgo

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHttpRouterServeHTTP(t *testing.T) {
	var r HttpRouter[http.HandlerFunc]
	if err := r.Insert("/hello", http.MethodGet, func(w http.ResponseWriter, req *http.Request) {
		if ParamsFromContext(req.Context()) != nil {
			t.Error("unexpected params on static route")
		}
		_, _ = w.Write([]byte("hello"))
	}); err != nil {
		t.Fatalf("insert /hello: %v", err)
	}
	if err := r.Insert("/users/{id}", http.MethodGet, func(w http.ResponseWriter, req *http.Request) {
		params := ParamsFromContext(req.Context())
		if len(params) != 1 {
			t.Errorf("got %d params, want 1", len(params))
			return
		}
		_, _ = w.Write([]byte(params[0].Key() + "=" + params[0].Value()))
	}); err != nil {
		t.Fatalf("insert /users/{id}: %v", err)
	}
	if err := r.Insert("/users/{id}", http.MethodPost, func(w http.ResponseWriter, req *http.Request) {
		_, _ = w.Write([]byte("created"))
	}); err != nil {
		t.Fatalf("insert POST /users/{id}: %v", err)
	}

	cases := []struct {
		method string
		path   string
		status int
		body   string
	}{
		{http.MethodGet, "/hello", http.StatusOK, "hello"},
		{http.MethodGet, "/users/42", http.StatusOK, "id=42"},
		{http.MethodPost, "/users/42", http.StatusOK, "created"},
		{http.MethodPost, "/hello", http.StatusNotFound, "404 page not found\n"},
		{http.MethodGet, "/missing", http.StatusNotFound, "404 page not found\n"},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != tc.status {
			t.Errorf("%s %s status = %d, want %d", tc.method, tc.path, rec.Code, tc.status)
		}
		if rec.Body.String() != tc.body {
			t.Errorf("%s %s body = %q, want %q", tc.method, tc.path, rec.Body.String(), tc.body)
		}
	}
}

func TestHttpRouterMatch(t *testing.T) {
	var r HttpRouter[int]
	if err := r.Insert("/users/{id}", http.MethodGet, 5); err != nil {
		t.Fatalf("insert: %v", err)
	}

	v, params, found := r.Match("/users/9", http.MethodGet)
	if !found || v != 5 {
		t.Fatalf("Match = %d, %v; want 5, true", v, found)
	}
	checkRouterParams(t, params, []routerParam{{"id", "9"}})

	if v, found := r.MatchNoParam("/users/9", http.MethodGet); !found || v != 5 {
		t.Errorf("MatchNoParam = %d, %v; want 5, true", v, found)
	}
	if !r.Remove("/users/{id}", http.MethodGet) {
		t.Error("Remove = false")
	}
	if _, _, found := r.Match("/users/9", http.MethodGet); found {
		t.Error("Match found after removal")
	}
}

func TestHttpRouterInvalidMethod(t *testing.T) {
	var r HttpRouter[http.HandlerFunc]
	if err := r.Insert("/", "BOGUS", nil); err == nil {
		t.Error("Insert with invalid method succeeded")
	}
	if r.Remove("/", "BOGUS") {
		t.Error("Remove with invalid method = true")
	}
	if _, _, found := r.Match("/", "BOGUS"); found {
		t.Error("Match with invalid method found = true")
	}
	if _, found := r.MatchNoParam("/", "BOGUS"); found {
		t.Error("MatchNoParam with invalid method found = true")
	}
}

func TestHttpRouterServeHTTPPanicsForNonHandler(t *testing.T) {
	var r HttpRouter[bool]
	if err := r.Insert("/x", http.MethodGet, true); err != nil {
		t.Fatalf("insert: %v", err)
	}
	defer func() {
		if recover() == nil {
			t.Error("ServeHTTP did not panic for non-handler value")
		}
	}()
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil))
}
