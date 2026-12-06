package duxgo

import (
	"errors"
	"reflect"
	"strings"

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

type nodeType uint8

const (
	nodeTypeLiteral = iota
	nodeTypeParam
	nodeTypeWildcard
)

type node[T any] struct {
	prefix       path.Path
	value        T
	hasValue     bool
	nodeType     nodeType
	dynamicChild bool
	maxParams    uint8
	priority     int32
	children     []node[T]
	indices      string
}

func (n node[T]) isDynamic() bool {
	return n.nodeType == nodeTypeParam || n.nodeType == nodeTypeWildcard
}

func countParams(p path.Path) (int, error) {
	remaining := p.IntoView()
	count := 0
	for {
		v, err := remaining.FindParam()
		if err != nil {
			return -1, err
		}

		if !v.Ok() {
			return count, nil
		}
		count += 1
		remaining = remaining.After(v.Offset() + len(v.Buffer()))
	}
}

func (n *node[T]) updateMaxParams(p path.Path, count int) {
	w := n.compareWalker(p)
	for {
		e, exists := w.next()
		if !exists {
			break
		}
		if int(e.node.maxParams) < count {
			e.node.maxParams = uint8(count)
		}
	}
}

func (n *node[T]) insert(path path.Path, value T, hasValue bool) (*node[T], error) {
	var prio int32
	if hasValue {
		prio = 1
	} else {
		prio = 0
	}
	paramCount, err := countParams(path)
	if err != nil {
		return nil, err
	}

	if len(n.children) == 0 && !n.hasValue {
		err := n.populateFromPath(path, value, hasValue)
		if err != nil {
			return nil, err
		}
		n.updateMaxParams(path, paramCount)
		return n, nil
	}

	cmpWalker := n.compareWalker(path)
	last, _ := cmpWalker.last()
	diff := last.cmp
	lastNode := last.node

	var inserted *node[T]

	switch diff.kind {
	case cmpDiff:
		if lastNode.isDynamic() && diff.nodeIndex > 0 {
			return nil, ErrConflictingDynamic
		}

		newPrefix := lastNode.prefix.Until(diff.nodeIndex)
		tail, err := createNode(lastNode.prefix.After(diff.nodeIndex), lastNode.value, lastNode.hasValue)
		if err != nil {
			return nil, err
		}
		child, err := createNode(path.After(diff.pathIndex), value, hasValue)
		if err != nil {
			return nil, err
		}
		if child.isDynamic() && len(newPrefix.Buffer()) > 0 && newPrefix.Last() != '/' {
			return nil, ErrFoundPrefix
		}

		lastNode.moveSubtree(&tail)
		if diff.nodeIndex == 0 {
			lastNode.nodeType = nodeTypeLiteral
		}
		lastNode.priority = tail.priority
		lastNode.prefix = newPrefix
		lastNode.hasValue = false
		_ = lastNode.addChild(tail)
		inserted = lastNode.addChild(child)
	case cmpPathEnded:
		if lastNode.nodeType == nodeTypeWildcard {
			return nil, ErrNonExhaustingWildcard
		}
		if lastNode.isDynamic() && len(path.Buffer()) > 0 {
			return nil, ErrConflictingDynamic
		}
		newPrefix := lastNode.prefix.Until(diff.nodeIndex)
		newTail, err := createNode(lastNode.prefix.After(diff.nodeIndex), lastNode.value, lastNode.hasValue)
		if err != nil {
			return nil, err
		}
		lastNode.moveSubtree(&newTail)

		lastNode.value = value
		lastNode.hasValue = hasValue
		lastNode.prefix = newPrefix
		lastNode.priority = newTail.priority

		if len(newPrefix.Buffer()) == 0 {
			lastNode.nodeType = nodeTypeLiteral
		}
		lastNode.addChild(newTail)
		inserted = lastNode
	case cmpNodeEnded:
		if lastNode.nodeType == nodeTypeWildcard {
			return nil, ErrNonExhaustingWildcard
		}

		child, err := createNode(path.After(diff.pathIndex), value, hasValue)
		if err != nil {
			return nil, err
		}
		if lastNode.isDynamic() && child.isDynamic() {
			return nil, ErrInvalidNodeSequence
		}
		if lastNode.isDynamic() && child.prefix.At(0) != '/' {
			return nil, ErrFoundSuffix
		}
		if child.isDynamic() && len(lastNode.prefix.Buffer()) > 0 && lastNode.prefix.Last() != '/' {
			return nil, ErrFoundPrefix
		}
		inserted = lastNode.addChild(child)
	case cmpEqual:
		if lastNode.hasValue {
			return nil, ErrPathAlreadyExists
		}

		lastNode.hasValue = hasValue
		lastNode.value = value

		inserted = lastNode
	}

	n.updatePathPriority(path.Until(cmpWalker.index), prio)
	n.updateMaxParams(path, paramCount)

	return inserted, nil
}

func (n *node[T]) insertFrom(path path.Path, value T, hasValue bool) (*node[T], error) {
	if n.nodeType == nodeTypeWildcard {
		return nil, ErrNonExhaustingWildcard
	}
	paramCount, err := countParams(path)
	if err != nil {
		return nil, err
	}

	if len(path.Buffer()) == 0 {
		if n.hasValue {
			return nil, ErrPathAlreadyExists
		}
		n.hasValue = hasValue
		n.value = value
		return n, nil
	}

	child := n.findChild(path.At(0))
	if child != nil {
		return child.insert(path, value, hasValue)
	} else {
		child, err := createNode(path, value, hasValue)
		if err != nil {
			return nil, err
		}
		if n.isDynamic() && child.isDynamic() {
			return nil, ErrInvalidNodeSequence
		}
		if n.isDynamic() && child.prefix.At(0) != '/' {
			return nil, ErrFoundSuffix
		}
		if child.isDynamic() && len(n.prefix.Buffer()) > 0 && n.prefix.Last() != '/' {
			return nil, ErrFoundPrefix
		}

		inserted := n.addChild(child)
		n.updateMaxParams(path, paramCount)
		return inserted, nil
	}
}

func createNode[T any](prefix path.Path, value T, hasValue bool) (node[T], error) {
	var n node[T]
	err := n.populateFromPath(prefix, value, hasValue)
	if err != nil {
		return node[T]{}, err
	}
	return n, nil
}

func (n *node[T]) populateFromPath(path path.Path, value T, hasValue bool) (err error) {
	remaining := path.IntoView()

	var prio int32
	if hasValue {
		prio = 1
	} else {
		prio = 0
	}

	defer func() {
		if err != nil {
			*n = node[T]{}
		}
	}()

	wildView, err := remaining.FindParam()
	if err != nil {
		return err
	}

	if !wildView.Ok() {
		n.prefix = remaining.Path()
		n.value = value
		n.hasValue = hasValue
		n.priority = prio
		n.nodeType = nodeTypeLiteral
		return nil
	}

	if wildView.Offset() > 0 {
		if remaining.At(wildView.Offset()-1) != '/' {
			return ErrFoundPrefix
		}
		n.prefix = remaining.Path().Until(wildView.Offset())
		n.priority = prio
		n.nodeType = nodeTypeLiteral
		remaining = remaining.After(wildView.Offset())
		goto mutateHeadFinish
	}

	if remaining.At(1) == '*' {
		if len(wildView.Buffer()) != len(remaining.Buffer()) {
			return ErrNonExhaustingWildcard
		}

		n.prefix = remaining.Path()
		n.value = value
		n.hasValue = hasValue
		n.priority = prio
		n.nodeType = nodeTypeWildcard
		return nil
	}

	n.prefix = wildView.Path()
	n.priority = prio
	n.nodeType = nodeTypeParam
	remaining = remaining.After(wildView.Offset() + len(wildView.Buffer()))

	if len(remaining.Buffer()) == 0 {
		n.value = value
		n.hasValue = hasValue
		return nil
	}

mutateHeadFinish:
	parent := n
	for {
		if parent.isDynamic() {
			first := remaining.At(0)
			if first == '{' {
				return ErrInvalidNodeSequence
			}
			if first != '/' {
				return ErrFoundSuffix
			}
		}

		wildView, err = remaining.FindParam()
		if err != nil {
			return err
		}

		if !wildView.Ok() {
			child := node[T]{
				prefix:   remaining.Path(),
				value:    value,
				hasValue: hasValue,
				nodeType: nodeTypeLiteral,
				priority: prio,
			}

			parent = parent.addChild(child)
			return nil
		}

		if wildView.Offset() > 0 {
			child := node[T]{
				prefix:   remaining.Path().Until(wildView.Offset()),
				nodeType: nodeTypeLiteral,
				priority: prio,
			}
			parent = parent.addChild(child)
			remaining = remaining.After(wildView.Offset())
		}

		if parent.isDynamic() {
			return ErrInvalidNodeSequence
		}

		if parent.prefix.Last() != '/' {
			return ErrFoundPrefix
		}

		if remaining.At(1) == '*' {
			if len(wildView.Buffer()) != len(remaining.Buffer()) {
				return ErrNonExhaustingWildcard
			}

			child := node[T]{
				prefix:   remaining.Path(),
				value:    value,
				hasValue: hasValue,
				nodeType: nodeTypeWildcard,
				priority: prio,
			}
			parent = parent.addChild(child)
			return nil
		}

		{
			child := node[T]{
				prefix:   wildView.Path(),
				nodeType: nodeTypeParam,
				priority: prio,
			}
			parent = parent.addChild(child)
			remaining = remaining.After(len(wildView.Buffer()))
		}

		if len(remaining.Buffer()) == 0 {
			parent.value = value
			parent.hasValue = hasValue
			return nil
		}
	}
}

type dynStackEntry[T any] struct {
	remaining path.View
	paramsLen int
	node      *node[T]
}

// Param is a single route parameter: its name and the matched text.
type Param struct {
	key   string
	value string
}

// Key returns the parameter name.
func (p *Param) Key() string   { return p.key }
// Value returns the matched value.
func (p *Param) Value() string { return p.value }

func (n *node[T]) match(p path.Path, needParams bool) (T, []Param, bool) {
	cur := n
	remaining := p.IntoView()
	var inlineSib [5]dynStackEntry[T]
	dynSibStack := inlineSib[:0]
	var params []Param = nil

	for {
		switch cur.nodeType {
		case nodeTypeLiteral:
			{
				remBuf := remaining.Buffer()
				prefixBuf := cur.prefix.Buffer()
				prefixLen := len(prefixBuf)
				if len(remBuf) >= prefixLen && remBuf[:prefixLen] == prefixBuf {
					if len(remBuf) > prefixLen {
						remaining = remaining.After(prefixLen)
						child := cur.resolveChild(remaining.At(0))
						if child == nil {
							goto finishAttemptLiteral
						}
						if cur.dynamicChild && !child.isDynamic() {
							var paramsLen int
							if needParams {
								paramsLen = len(params)
							} else {
								paramsLen = 0
							}
							dynSibStack = append(dynSibStack, dynStackEntry[T]{
								node:      &cur.children[0],
								paramsLen: paramsLen,
								remaining: remaining,
							})
						}
						cur = child
						continue
					} else {
						remaining = remaining.After(prefixLen)
						if cur.hasValue {
							return cur.value, params, true
						}
						if cur.dynamicChild {
							cur = &cur.children[0]
							continue
						}
						goto finishAttemptLiteral
					}
				}

			finishAttemptLiteral:
				if len(dynSibStack) > 0 {
					dyn := dynSibStack[len(dynSibStack)-1]
					dynSibStack = dynSibStack[:len(dynSibStack)-1]
					cur = dyn.node
					remaining = dyn.remaining
					if needParams {
						params = params[:dyn.paramsLen]
					}
					continue
				}

				var empty T
				return empty, params, false
			}
		case nodeTypeParam:
			{
				remBuf := remaining.Buffer()
				end := 0
				for end < len(remBuf) && remBuf[end] != '/' {
					end += 1
				}

				var childIndex int
				if needParams {
					key := cur.prefix.Buffer()[1 : len(cur.prefix.Buffer())-1]
					value := remBuf[:end]
					entry := Param{
						key:   key,
						value: value,
					}
					if params == nil {
						params = make([]Param, 0, int(cur.maxParams))
					}
					params = append(params, entry)

				}
				if end == len(remBuf) {
					if cur.hasValue {
						return cur.value, params, true
					}
					goto finishAttemptParam
				}
				remaining = remaining.After(end)
				childIndex = cur.findChildIndex(remaining.At(0))
				if childIndex == -1 {
					goto finishAttemptParam
				}

				cur = &cur.children[childIndex]
				continue

			finishAttemptParam:
				if len(dynSibStack) > 0 {
					dyn := dynSibStack[len(dynSibStack)-1]
					dynSibStack = dynSibStack[:len(dynSibStack)-1]
					cur = dyn.node
					remaining = dyn.remaining
					if needParams {
						params = params[:dyn.paramsLen]
					}
					continue
				}

				var empty T
				return empty, params, false
			}
		case nodeTypeWildcard:
			if !cur.hasValue {
				if len(dynSibStack) > 0 {
					dyn := dynSibStack[len(dynSibStack)-1]
					dynSibStack = dynSibStack[:len(dynSibStack)-1]
					cur = dyn.node
					remaining = dyn.remaining
					if needParams {
						params = params[:dyn.paramsLen]
					}
					continue
				}
				var empty T
				return empty, params, false
			} else {
				if needParams {
					key := cur.prefix.Buffer()[2 : len(cur.prefix.Buffer())-1]
					value := remaining.Buffer()
					entry := Param{
						key:   key,
						value: value,
					}
					if params == nil {
						params = make([]Param, 0, int(cur.maxParams))
					}
					params = append(params, entry)
				}

				return cur.value, params, true
			}
		}
	}
}

func (n *node[T]) removePathAndCompress(path path.Path) bool {
	toCompress, removed := n.removePath(path)
	if toCompress != nil && !toCompress.compress() {
		panic("programmer bug")
	}
	return removed
}

func (n *node[T]) removePath(path path.Path) (*node[T], bool) {
	lastNode := n
	f := fork[T]{
		node:       n,
		childIndex: 0,
	}

	w := n.compareWalker(path)
	last, _ := w.last()
	if last.cmp.kind != cmpEqual {
		return nil, false
	}

	var prio int32
	if last.node.hasValue {
		prio = -1
	} else {
		prio = 0
	}

	n.priority += prio

	w = n.compareWalker(path)

	for {
		e, exists := w.next()
		if !exists {
			break
		}

		switch e.cmp.kind {
		case cmpDiff, cmpPathEnded:
			panic("programmer bug")
		case cmpNodeEnded:
			childIndex := e.nodeIndex
			ch := e.node.children[childIndex].prefix.At(0)
			w.node = e.node.updateChildPriority(childIndex, prio)
			updatedIndex := e.node.findChildIndex(ch)
			if len(e.node.children) >= 2 || e.node.hasValue {
				f = fork[T]{
					node:       e.node,
					childIndex: updatedIndex,
				}
			}
			lastNode = e.node
		case cmpEqual:
			lastNode = e.node
		default:
			panic("programmer bug")
		}
	}

	return lastNode.remove(f), prio != 0
}

func (n *node[T]) removeFrom(prefix path.Path) (*node[T], bool) {
	if len(prefix.Buffer()) == 0 {
		hadValue := n.hasValue
		n.hasValue = false
		return nil, hadValue
	}

	child := n.findChild(prefix.At(0))
	if child == nil {
		return nil, false
	}

	lastNode := child
	f := fork[T]{
		node:       n,
		childIndex: n.findChildIndex(prefix.At(0)),
	}

	w := child.compareWalker(prefix)
	last, _ := w.last()
	if last.cmp.kind != cmpEqual {
		return nil, false
	}

	var prio int32
	if last.node.hasValue {
		prio = -1
	} else {
		prio = 0
	}
	child.priority += prio

	w = child.compareWalker(prefix)

	for {
		e, exists := w.next()
		if !exists {
			break
		}

		switch e.cmp.kind {
		case cmpDiff, cmpPathEnded:
			panic("programmer bug")
		case cmpNodeEnded:
			if e.nodeIndex == -1 {
				return nil, false
			}
			childIndex := e.nodeIndex
			ch := e.node.children[childIndex].prefix.At(0)
			w.node = e.node.updateChildPriority(childIndex, prio)
			updatedIndex := e.node.findChildIndex(ch)
			if len(e.node.children) >= 2 || e.node.hasValue {
				f = fork[T]{
					node:       e.node,
					childIndex: updatedIndex,
				}
			}
			lastNode = e.node
		case cmpEqual:
			lastNode = e.node
		default:
			panic("programmer bug")
		}
	}

	return lastNode.remove(f), prio != 0
}

type fork[T any] struct {
	node       *node[T]
	childIndex int
}

func (toRemove *node[T]) remove(f fork[T]) *node[T] {
	toRemove.hasValue = false
	if f.node == toRemove && len(f.node.children) == 0 {
		*toRemove = node[T]{}
		return nil
	}

	if len(toRemove.children) == 0 {
		_ = f.node.removeChild(f.childIndex)

		if !f.node.hasValue && len(f.node.children) == 0 {
			*f.node = node[T]{}
			return nil
		}

		if f.node.canCompress() {
			return f.node
		} else {
			return nil
		}
	}

	if toRemove.canCompress() {
		return toRemove
	} else {
		return nil
	}
}

func (n *node[T]) compressAll() {
	stack := []*node[T]{n}

	for len(stack) > 0 {
		last := len(stack) - 1
		entry := stack[last]
		stack = stack[:last]

		if entry.compress() {
			stack = append(stack, entry)
		}
		for i := range entry.children {
			stack = append(stack, &entry.children[i])
		}
	}
}

func (n *node[T]) compress() bool {
	if !n.canCompress() {
		return false
	}

	childCopy := n.children[0]
	n.children = n.children[1:]
	newPathRaw := strings.Join([]string{n.prefix.Buffer(), childCopy.prefix.Buffer()}, "")
	n.prefix = path.New(newPathRaw)
	n.value = childCopy.value
	n.hasValue = childCopy.hasValue
	childCopy.moveSubtree(n)

	return true
}

func (n *node[T]) findNode(path path.Path) *node[T] {
	walker := n.compareWalker(path)
	last, exists := walker.last()
	if !exists {
		return nil
	}
	if last.cmp.kind != cmpEqual {
		return nil
	}
	return last.node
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
	for {
		if len(path.Buffer()) < len(n.prefix.Buffer()) {
			diffAt := findDiff(n.prefix.Buffer(), path.Buffer())
			if diffAt != len(path.Buffer()) {
				return cmpResult{
					kind:      cmpDiff,
					pathIndex: diffAt,
					nodeIndex: diffAt,
				}
			} else {
				return cmpResult{
					kind:      cmpPathEnded,
					nodeIndex: diffAt,
				}
			}
		}

		commonPrefix := path.Buffer()[0:len(n.prefix.Buffer())]
		if commonPrefix == n.prefix.Buffer() {
			if len(path.Buffer()) == len(commonPrefix) {
				return cmpResult{
					kind: cmpEqual,
				}
			} else {
				return cmpResult{
					kind:      cmpNodeEnded,
					pathIndex: len(n.prefix.Buffer()),
				}
			}
		} else {
			diffAt := findDiff(n.prefix.Buffer(), path.Buffer())
			return cmpResult{
				kind:      cmpDiff,
				pathIndex: diffAt,
				nodeIndex: diffAt,
			}
		}
	}
}

func findDiff(a, b string) int {
	n := min(len(a), len(b))
	eqlLen := len(a) == len(b)

	for i := range n {
		if a[i] != b[i] {
			return i
		}
	}

	if eqlLen {
		return -1
	}

	return n
}

func (from *node[T]) moveSubtree(into *node[T]) {
	into.children = from.children
	into.indices = from.indices
	into.dynamicChild = from.dynamicChild
	into.priority = from.priority
	into.maxParams = from.maxParams

	from.children = nil
	from.indices = ""
	from.dynamicChild = false
	from.priority = 0
	from.maxParams = 0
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
	n.indices += string([]byte{first})
	return &n.children[len(n.children)-1]
}

func (n *node[T]) findChild(c byte) *node[T] {
	children := n.children
	if n.dynamicChild {
		children = children[1:]
	}

	for i := 0; i < len(n.indices); i++ {
		firstChar := n.indices[i]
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

	for i := 0; i < len(n.indices); i++ {
		firstChar := n.indices[i]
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
		n.indices = n.indices[:index-1] + n.indices[index:]
	} else {
		n.indices = n.indices[:index] + n.indices[index+1:]
	}

	removed := n.children[index]
	n.children = append(n.children[:index], n.children[index+1:]...)
	return removed
}

func (n *node[T]) findChildIndex(c byte) int {
	for i := 0; i < len(n.indices); i++ {
		firstChar := n.indices[i]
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

func (n *node[T]) updatePathPriority(path path.Path, delta int32) {
	n.priority += delta
	w := n.compareWalker(path)
	for {
		entry, exists := w.next()
		if !exists {
			break
		}
		if entry.nodeIndex != -1 {
			w.node = entry.node.updateChildPriority(entry.nodeIndex, delta)
		} else {
			if entry.cmp.kind != cmpEqual {
				panic("programmer bug")
			}
		}
	}
}

func (parent *node[T]) updateChildPriority(childIndex int, delta int32) *node[T] {
	child := &parent.children[childIndex]
	child.priority += delta
	if parent.dynamicChild && childIndex == 0 {
		return child
	}

	children := parent.staticChildren()

	i := childIndex
	if parent.dynamicChild {
		i -= 1
	}

	for ; i > 0 && children[i-1].priority < children[i].priority; i -= 1 {
		tmp := children[i-1]
		children[i-1] = children[i]
		children[i] = tmp

		idx := []byte(parent.indices)
		idx[i-1], idx[i] = idx[i], idx[i-1]
		parent.indices = string(idx)
	}

	for ; i < len(children)-1 && children[i+1].priority > children[i].priority; i += 1 {
		tmp := children[i+1]
		children[i+1] = children[i]
		children[i] = tmp

		idx := []byte(parent.indices)
		idx[i+1], idx[i] = idx[i], idx[i+1]
		parent.indices = string(idx)
	}

	return &children[i]
}

func (n *node[T]) staticChildren() []node[T] {
	if n.dynamicChild {
		return n.children[1:]
	} else {
		return n.children
	}
}

func (n *node[T]) eqlTreeExact(other *node[T]) bool {
	if n.prefix.Buffer() != other.prefix.Buffer() ||
		n.hasValue != other.hasValue ||
		n.nodeType != other.nodeType ||
		n.priority != other.priority ||
		len(n.children) != len(other.children) ||
		n.dynamicChild != other.dynamicChild ||
		len(n.indices) != len(other.indices) {
		return false
	}

	if n.hasValue && !reflect.DeepEqual(n.value, other.value) {
		return false
	}

	for i := 0; i < len(n.indices); i++ {
		if n.indices[i] != other.indices[i] {
			return false
		}
	}

	for i := range n.children {
		if !n.children[i].eqlTreeExact(&other.children[i]) {
			return false
		}
	}

	return true
}

func (n *node[T]) canCompress() bool {
	return len(n.children) == 1 &&
		!n.hasValue &&
		!n.isDynamic() &&
		!n.dynamicChild
}

func (n *node[T]) checkPriority() bool {
	var sum int32 = 0
	if n.hasValue {
		sum++
	}
	for i := range n.children {
		sum += n.children[i].priority
	}
	return sum == n.priority
}

func (n *node[T]) isValidTree() bool {
	it := n.iterator()
	for {
		e, exists := it.next()
		if !exists {
			break
		}

		cur := e.node
		if cur.nodeType == nodeTypeWildcard && len(cur.children) != 0 {
			return false
		}
		if cur.canCompress() {
			return false
		}
		if !cur.checkPriority() {
			return false
		}

		p := cur.prefix.Buffer()
		switch cur.nodeType {
		case nodeTypeParam:
			if len(p) < 2 || p[0] != '{' || p[1] == '*' || p[len(p)-1] != '}' {
				return false
			}
		case nodeTypeWildcard:
			if len(p) < 3 || !strings.HasPrefix(p, "{*") || p[len(p)-1] != '}' {
				return false
			}
		case nodeTypeLiteral:
			if strings.IndexByte(p, '{') != -1 {
				return false
			}
		}

		indices := cur.indices
		children := cur.children
		static := cur.staticChildren()
		if cur.dynamicChild {
			if len(children) == 0 || !children[0].isDynamic() {
				return false
			}
		}
		if len(indices) != len(static) {
			return false
		}
		for i := 0; i < len(indices); i++ {
			firstChar := indices[i]
			child := static[i]
			if child.isDynamic() {
				return false
			}
			if len(child.prefix.Buffer()) == 0 {
				return false
			}
			if firstChar != child.prefix.At(0) {
				return false
			}
			for j := 0; j < i; j++ {
				if indices[j] == firstChar {
					return false
				}
			}
		}
	}

	return true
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
	node := cw.node
	if node == nil {
		return walkerEntry[T]{}, false
	}

	res := node.cmpPath(cw.path.After(cw.index))

	switch res.kind {
	case cmpPathEnded, cmpEqual:
		cw.index = len(cw.path.Buffer())
		cw.node = nil
		return walkerEntry[T]{
			node:      node,
			nodeIndex: -1,
			cmp:       res,
		}, true
	case cmpDiff:
		cw.index += res.pathIndex
		cw.node = nil
		return walkerEntry[T]{
			node:      node,
			nodeIndex: -1,
			cmp: cmpResult{
				kind:      cmpDiff,
				pathIndex: cw.index,
				nodeIndex: res.nodeIndex,
			},
		}, true
	case cmpNodeEnded:
		cw.index += res.pathIndex
		childIndex := node.findChildIndex(cw.path.At(cw.index))
		if childIndex == -1 {
			cw.node = nil
			return walkerEntry[T]{
				node:      node,
				nodeIndex: -1,
				cmp: cmpResult{
					kind:      cmpNodeEnded,
					pathIndex: cw.index,
				},
			}, true
		}

		child := &node.children[childIndex]
		cw.node = child
		return walkerEntry[T]{
			node:      node,
			nodeIndex: childIndex,
			cmp: cmpResult{
				kind:      cmpNodeEnded,
				pathIndex: cw.index,
			},
		}, true
	default:
		panic("programmer bug")
	}
}

func (cw *compareWalker[T]) last() (walkerEntry[T], bool) {
	entry, exists := cw.next()
	if !exists {
		return walkerEntry[T]{}, false
	}

	for {
		e, more := cw.next()
		if !more {
			break
		}
		entry = e
	}

	return entry, exists
}

func (n *node[T]) iterator() iterator[T] {
	return iterator[T]{node: n}
}

type iterator[T any] struct {
	node        *node[T]
	stack       []iteratorEntry[T]
	initialized bool
}

type iteratorEntry[T any] struct {
	node  *node[T]
	depth int
}

func (cw *iterator[T]) next() (iteratorEntry[T], bool) {
	if !cw.initialized {
		cw.stack = append(cw.stack, iteratorEntry[T]{node: cw.node, depth: 0})
		cw.initialized = true
	}

	if len(cw.stack) == 0 {
		return iteratorEntry[T]{}, false
	}

	e := cw.stack[len(cw.stack)-1]
	cw.stack = cw.stack[:len(cw.stack)-1]

	for i := range e.node.children {
		cw.stack = append(cw.stack, iteratorEntry[T]{
			node:  &e.node.children[i],
			depth: e.depth + 1,
		})
	}

	return e, true
}
