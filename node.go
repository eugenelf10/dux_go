package duxgo

import "github.com/eugenelf10/dux_go/path"

type NodeType uint8

const (
	NodeTypeLiteral = iota
	NodeTypeParam
	NodeTypeWildcard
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

func (n node[T]) IsDynamic() bool {
	return n.nodeType == NodeTypeParam || n.nodeType == NodeTypeWildcard
}
