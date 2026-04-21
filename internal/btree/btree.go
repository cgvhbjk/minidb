package btree

import "bytes"

const degree = 4 // min degree: each non-root node has between degree-1 and 2*degree-1 keys

type Key = []byte
type Value = []byte

type node struct {
	keys     []Key
	vals     []Value
	children []*node
	leaf     bool
}

type BTree struct {
	root *node
}

func New() *BTree {
	return &BTree{root: &node{leaf: true}}
}

func (t *BTree) Search(key Key) (Value, bool) {
	return t.root.search(key)
}

func (t *BTree) Insert(key Key, val Value) {
	r := t.root
	if len(r.keys) == 2*degree-1 {
		s := &node{children: []*node{r}}
		t.root = s
		s.splitChild(0)
	}
	t.root.insertNonFull(key, val)
}

func (n *node) search(key Key) (Value, bool) {
	i := 0
	for i < len(n.keys) && bytes.Compare(key, n.keys[i]) > 0 {
		i++
	}
	if i < len(n.keys) && bytes.Equal(key, n.keys[i]) {
		return n.vals[i], true
	}
	if n.leaf {
		return nil, false
	}
	return n.children[i].search(key)
}

func (n *node) insertNonFull(key Key, val Value) {
	i := len(n.keys) - 1
	if n.leaf {
		n.keys = append(n.keys, nil)
		n.vals = append(n.vals, nil)
		for i >= 0 && bytes.Compare(key, n.keys[i]) < 0 {
			n.keys[i+1] = n.keys[i]
			n.vals[i+1] = n.vals[i]
			i--
		}
		n.keys[i+1] = key
		n.vals[i+1] = val
		return
	}
	for i >= 0 && bytes.Compare(key, n.keys[i]) < 0 {
		i--
	}
	i++
	if len(n.children[i].keys) == 2*degree-1 {
		n.splitChild(i)
		if bytes.Compare(key, n.keys[i]) > 0 {
			i++
		}
	}
	n.children[i].insertNonFull(key, val)
}

func (n *node) splitChild(i int) {
	child := n.children[i]
	right := &node{leaf: child.leaf}

	right.keys = append(right.keys, child.keys[degree:]...)
	right.vals = append(right.vals, child.vals[degree:]...)

	medKey := child.keys[degree-1]
	medVal := child.vals[degree-1]

	if !child.leaf {
		right.children = append(right.children, child.children[degree:]...)
		child.children = child.children[:degree]
	}
	child.keys = child.keys[:degree-1]
	child.vals = child.vals[:degree-1]

	n.keys = append(n.keys, nil)
	n.vals = append(n.vals, nil)
	copy(n.keys[i+1:], n.keys[i:])
	copy(n.vals[i+1:], n.vals[i:])
	n.keys[i] = medKey
	n.vals[i] = medVal

	n.children = append(n.children, nil)
	copy(n.children[i+2:], n.children[i+1:])
	n.children[i+1] = right
}
