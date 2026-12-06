package duxgo

import (
	duxpath "github.com/eugenelf10/dux_go/path"
)

// Router maps paths to values of type T.
// Route parameters are written as {name}, wildcard parameters as {*name}.
// Can be used to build custom routers without exposing internal node api.
type Router[T any] struct {
	root node[T]
}

// Insert registers value for path. It returns an error if the path is
// malformed, already has a value, or conflicts with an existing route.
func (r *Router[T]) Insert(path string, value T) error {
	_, err := r.root.insert(duxpath.New(path), value, true)
	return err
}

// Remove removes value from given path. Returns whether the route existed.
// If value was on a leaf node, deletes it as well.
func (r *Router[T]) Remove(path string) bool {
	return r.root.removePathAndCompress(duxpath.New(path))
}

// Match returns the value for path, its parameters in path order, and whether
// a route matched. Use Param.Key and Param.Value to read a parameter.
func (r *Router[T]) Match(path string) (T, []Param, bool) {
	return r.root.match(duxpath.New(path), true)
}

// MatchNoParam is like Match but skips collecting parameters.
func (r *Router[T]) MatchNoParam(path string) (T, bool) {
	v, _, found := r.root.match(duxpath.New(path), false)
	return v, found
}
