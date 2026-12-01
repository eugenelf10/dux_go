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
