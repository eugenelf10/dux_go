package duxgo_test

import (
	"fmt"

	"github.com/eugenelf10/dux_go"
)

func ExampleRouter_Match() {
	var r duxgo.Router[string]
	_ = r.Insert("/users/{id}", "user")
	_, params, found := r.Match("/users/42")
	fmt.Println(found, params[0].Key(), params[0].Value())
	// Output: true id 42
}
