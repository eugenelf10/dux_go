package duxgo_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/eugenelf10/dux_go"
)

func ExampleHttpRouter_ServeHTTP() {
	var r duxgo.HttpRouter[http.HandlerFunc]
	_ = r.Insert("/users/{id}", http.MethodGet, func(w http.ResponseWriter, req *http.Request) {
		params := duxgo.ParamsFromContext(req.Context())
		fmt.Fprintf(w, "%s=%s", params[0].Key(), params[0].Value())
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/users/42", nil))
	fmt.Println(rec.Code, rec.Body.String())
	// Output: 200 id=42
}
