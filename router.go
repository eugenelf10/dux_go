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

	var i int
	for {
		v, err := p.FindParam()
		if err != nil {
			panic("programmer bug")
		}
		if !v.Ok() {
			break
		}
		i += 1
	}
	r.maxParams = i
	return err
}

func (r *Router[T]) Remove(path string) bool {
	return r.root.removePathAndCompress(duxpath.New(path))
}

func (r *Router[T]) Match(path string) (T, []Param, bool) {
	params := make([]Param, r.maxParams)
	value, found := r.root.match(duxpath.New(path), params, true)
	return value, params, found
}

func (r *Router[T]) MatchNoParam(path string) (T, bool) {
	v, found := r.root.match(duxpath.New(path), nil, false)
	return v, found
}
