package duxgo

import (
	"sync"

	duxpath "github.com/eugenelf10/dux_go/path"
)

type Router[T any] struct {
	root      node[T]
	maxParams int
	pool      sync.Pool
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
	if r.pool.New == nil && r.maxParams > 0 {
		r.pool.New = func() any {
			ps := make([]Param, 0, r.maxParams)
			return &ps
		}
	}
	return nil
}

func (r *Router[T]) Remove(path string) bool {
	return r.root.removePathAndCompress(duxpath.New(path))
}

func (r *Router[T]) getParams() *[]Param {
	ps, _ := r.pool.Get().(*[]Param)
	if ps == nil {
		ps = new([]Param)
	}
	*ps = (*ps)[:0]
	return ps
}

func (r *Router[T]) putParams(ps *[]Param) {
	if ps != nil {
		r.pool.Put(ps)
	}
}

func (r *Router[T]) MatchInto(path string, params *[]Param) (T, bool) {
	v, ps, found := r.root.match(duxpath.New(path), true)
	*params = ps
	return v, found
}

func (r *Router[T]) Match(path string) (T, []Param, bool) {
	return r.root.match(duxpath.New(path), true)
}

func (r *Router[T]) MatchNoParam(path string) (T, bool) {
	v, _, found := r.root.match(duxpath.New(path), false)
	return v, found
}
