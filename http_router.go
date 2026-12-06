package duxgo

import (
	"context"
	"errors"
	"net/http"

	duxpath "github.com/eugenelf10/dux_go/path"
)

type HttpRouter[T any] struct {
	trees     [9]node[T]
	maxParams int
}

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

	count := 0
	remaining := p.IntoView()
	for {
		v, err := remaining.FindParam()
		if err != nil {
			return err
		}
		if !v.Ok() {
			break
		}
		count++
		remaining = remaining.After(v.Offset() + len(v.Buffer()))
	}
	if count > r.maxParams {
		r.maxParams = count
	}
	return nil
}

func (r *HttpRouter[T]) Remove(path string, method string) bool {
	index := methodIndex(method)
	if index == -1 {
		return false
	}
	return r.trees[index].removePathAndCompress(duxpath.New(path))
}

func (r *HttpRouter[T]) Match(path string, method string) (T, []Param, bool) {
	index := methodIndex(method)
	if index == -1 {
		var empty T
		return empty, nil, false
	}

	return r.trees[index].match(duxpath.New(path), true)
}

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
