package duxgo

import (
	duxpath "github.com/eugenelf10/dux_go/path"
)

type Router[T any] struct {
	root      node[T]
	maxParams int
}

func (r *Router[T]) Insert(path string, value T) error {
	p := duxpath.New(path)
	_, err := r.root.insert(p, value, true)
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

func (r *Router[T]) Remove(path string) bool {
	return r.root.removePathAndCompress(duxpath.New(path))
}

func (r *Router[T]) Match(path string) (T, []Param, bool) {
	params := make([]Param, 0, r.maxParams)
	value, params, found := r.root.match(duxpath.New(path), params, true)
	return value, params, found
}

func (r *Router[T]) MatchNoParam(path string) (T, bool) {
	v, _, found := r.root.match(duxpath.New(path), nil, false)
	return v, found
}
