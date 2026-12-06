package duxgo

import (
	duxpath "github.com/eugenelf10/dux_go/path"
)

type Router[T any] struct {
	root node[T]
}

func (r *Router[T]) Insert(path string, value T) error {
	_, err := r.root.insert(duxpath.New(path), value, true)
	return err
}

func (r *Router[T]) Remove(path string) bool {
	return r.root.removePathAndCompress(duxpath.New(path))
}

func (r *Router[T]) Match(path string) (T, []Param, bool) {
	return r.root.match(duxpath.New(path), true)
}

func (r *Router[T]) MatchNoParam(path string) (T, bool) {
	v, _, found := r.root.match(duxpath.New(path), false)
	return v, found
}
