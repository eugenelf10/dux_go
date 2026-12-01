package duxgo

import (
	"errors"

	"github.com/eugenelf10/dux_go/path"
)

var (
	ErrPathAlreadyExists  = errors.New("path already exists")
	ErrConflictingDynamic = errors.New("conflicting dynamic segment")
)

var (
	ErrFoundPrefix           = errors.New("prefix before dynamic segment")
	ErrFoundSuffix           = errors.New("suffix after dynamic segment")
	ErrInvalidNodeSequence   = errors.New("invalid node sequence")
	ErrNonExhaustingWildcard = errors.New("wildcard must be the last segment")
)

type NodeType uint8

const (
	nodeTypeLiteral = iota
	nodeTypeParam
	nodeTypeWildcard
)

type node[T any] struct {
	prefix       path.Path
	value        T
	hasValue     bool
	nodeType     NodeType
	dynamicChild bool
	priority     int
	children     []node[T]
	indices      []byte
}

func (n node[T]) isDynamic() bool {
	return n.nodeType == nodeTypeParam || n.nodeType == nodeTypeWildcard
}

func (n *node[T]) insert(path path.Path, value T) *node[T] {
	return nil
}

func (n *node[T]) insertFrom(path path.Path, value T) *node[T] {
	return nil
}

func createNode[T any](prefix path.Path, value T) node[T] {
	return node[T]{}
}

func (n *node[T]) populateFromPath(path path.Path, value T) {

}

func (n *node[T]) match(path path.Path) (T, bool) {
	var res T
	return res, true
}

func (n *node[T]) removePathAndCompress(path path.Path) (*node[T], bool) {
	return nil, true
}

func (n *node[T]) removePath(path path.Path) (*node[T], bool) {
	return nil, true
}

func (n *node[T]) removeFrom(path path.Path) (*node[T], bool) {
	return nil, true
}

type Fork[T any] struct {
	node       *node[T]
	childIndex int
}

func (n *node[T]) remove(path path.Path, fork Fork[T]) (*node[T], bool) {
	return nil, true
}

func (n *node[T]) compressAll() {}

func (n *node[T]) compress() bool {
	return true
}

func (n *node[T]) findNode(path path.Path) *node[T] {
	return nil
}

type cmpKind uint8

const (
	cmpDiff cmpKind = iota
	cmpPathEnded
	cmpNodeEnded
	cmpEqual
)

type cmpResult struct {
	kind      cmpKind
	pathIndex int
	nodeIndex int
}

func (n *node[T]) cmpPath(path path.Path) cmpResult {
	return cmpResult{}
}

func (from *node[T]) moveSubtree(into *node[T]) {

}

func (n *node[T]) addChild(child node[T]) *node[T] {
	if child.isDynamic() {
		n.children = append(n.children, node[T]{})
		copy(n.children[1:], n.children)
		n.children[0] = child
		n.dynamicChild = true
		return &n.children[0]
	}

	first := child.prefix.At(0)
	n.children = append(n.children, child)
	n.indices = append(n.indices, first)
	return &n.children[len(n.children)-1]
}

func (n *node[T]) findChild(c byte) *node[T] {
	children := n.children
	if n.dynamicChild {
		children = children[1:]
	}

	for i, firstChar := range n.indices {
		if firstChar == c {
			return &children[i]
		}
	}

	if n.dynamicChild {
		first := n.children[0].prefix.At(0)
		if first == c {
			return &n.children[0]
		}
	}
	return nil
}

func (n *node[T]) resolveChild(c byte) *node[T] {
	children := n.children
	if n.dynamicChild {
		children = children[1:]
	}

	for i, firstChar := range n.indices {
		if firstChar == c {
			return &children[i]
		}
	}

	if n.dynamicChild {
		return &n.children[0]
	}
	return nil
}

func (n *node[T]) removeChild(index int) node[T] {
	if n.dynamicChild {
		if index == 0 {
			n.dynamicChild = false
			removed := n.children[0]
			n.children = append(n.children[:0], n.children[1:]...)
			return removed
		}
		n.indices = append(n.indices[:index-1], n.indices[index:]...)
	} else {
		n.indices = append(n.indices[:index], n.indices[index+1:]...)
	}

	removed := n.children[index]
	n.children = append(n.children[:index], n.children[index+1:]...)
	return removed
}

func (n *node[T]) findChildIndex(c byte) int {
	for i, firstChar := range n.indices {
		if firstChar == c {
			if n.dynamicChild {
				return i + 1
			}
			return i
		}
	}

	if n.dynamicChild {
		first := n.children[0].prefix.At(0)
		if first == c {
			return 0
		}
	}
	return -1
}

func (n *node[T]) updatePathPriority(path path.Path, delta int) {

}

func (parent *node[T]) updateChildPriority(childIndex int, delta int) *node[T] {
	return nil
}

func (n *node[T]) staticChildren() []node[T] {
	return []node[T]{}
}

func (n *node[T]) eqlTreeExact(other *node[T]) bool {
	return false
}

func (n *node[T]) canCompress() bool {
	return false
}

func (n *node[T]) checkPriority() bool {
	return false
}

func (n *node[T]) isValidTree() bool {
	return false
}

func (n *node[T]) compareWalker(path path.Path) compareWalker[T] {
	return compareWalker[T]{
		index: 0,
		path:  path,
		node:  n,
	}
}

type compareWalker[T any] struct {
	index int
	path  path.Path
	node  *node[T]
}

type walkerEntry[T any] struct {
	node      *node[T]
	nodeIndex int
	cmp       cmpResult
}

func (cw *compareWalker[T]) next() (walkerEntry[T], bool) {
	return walkerEntry[T]{}, false
}

func (cw *compareWalker[T]) last() (walkerEntry[T], bool) {
	return walkerEntry[T]{}, false
}

func (n *node[T]) iterator() iterator[T] {
	return iterator[T]{node: n}
}

type iterator[T any] struct {
	node  *node[T]
	stack []iteratorEntry[T]
}

type iteratorEntry[T any] struct {
	node  *node[T]
	depth int
}

func (cw *iterator[T]) next() (iteratorEntry[T], bool) {
	return iteratorEntry[T]{}, false
}
