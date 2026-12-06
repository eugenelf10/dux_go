package duxgo

import (
	"context"
	"errors"
	"net/http"

	duxpath "github.com/eugenelf10/dux_go/path"
)

// HttpRouter maps HTTP methods and paths to values of type T.
// It has a separate tree for each of the nine standard methods.
//
// Implements ServeHTTP but only works if T is http.Handler.
// Otherwise calling ServeHTTP with other T will cause panic.
type HttpRouter[T any] struct {
	trees [9]node[T]
}

// Insert registers value for method and path. method must be one of the
// standard HTTP methods; otherwise Insert returns an error.
// Also returns an error if the path is malformed, already has a
// value, or conflicts with an existing route.
func (r *HttpRouter[T]) Insert(path string, method string, value T) error {
	index := methodIndex(method)
	if index == -1 {
		return errors.New("invalid method")
	}

	p := duxpath.New(path)
	_, err := r.trees[index].insert(p, value, true)
	if err != nil {
		return err
	}

	return nil
}

// Remove removes value from given path and method. Returns whether the route existed.
// If value was on a leaf node, deletes it as well.
// An invalid method returns false.
func (r *HttpRouter[T]) Remove(path string, method string) bool {
	index := methodIndex(method)
	if index == -1 {
		return false
	}
	return r.trees[index].removePathAndCompress(duxpath.New(path))
}

// Match returns the value for path and method, its parameters in path order, and whether
// a route matched. Use Param.Key and Param.Value to read a parameter.
// An invalid method returns false
func (r *HttpRouter[T]) Match(path string, method string) (T, []Param, bool) {
	index := methodIndex(method)
	if index == -1 {
		var empty T
		return empty, nil, false
	}

	return r.trees[index].match(duxpath.New(path), true)
}

// MatchNoParam is like Match but skips collecting parameters.
func (r *HttpRouter[T]) MatchNoParam(path string, method string) (T, bool) {
	index := methodIndex(method)
	if index == -1 {
		var empty T
		return empty, false
	}
	v, _, found := r.trees[index].match(duxpath.New(path), false)
	return v, found
}

type paramKey struct{}

// ParamsFromContext returns the parameters attached by ServeHTTP, or nil if
// the request has none.
func ParamsFromContext(ctx context.Context) []Param {
	params, _ := ctx.Value(paramKey{}).([]Param)
	return params
}

// ServeHTTP dispatches to the value stored for the request's method and path.
// It works only when T is an http.Handler: a non-handler T panics, even if no
// route matches. Parameters are attached to the request context and can be read
// with ParamsFromContext.
func (r *HttpRouter[T]) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	v, params, found := r.Match(req.URL.Path, req.Method)
	h, ok := any(v).(http.Handler)
	if !ok {
		panic("dux: route value is not http.Handler")
	}

	if !found {
		http.NotFound(res, req)
		return
	}

	if len(params) > 0 {
		req = req.WithContext(context.WithValue(req.Context(), paramKey{}, params))
	}

	h.ServeHTTP(res, req)
}

func methodIndex(m string) int {
	switch m {
	case http.MethodGet:
		return 0
	case http.MethodHead:
		return 1
	case http.MethodPost:
		return 2
	case http.MethodPut:
		return 3
	case http.MethodPatch:
		return 4
	case http.MethodDelete:
		return 5
	case http.MethodConnect:
		return 6
	case http.MethodOptions:
		return 7
	case http.MethodTrace:
		return 8
	default:
		return -1
	}
}
