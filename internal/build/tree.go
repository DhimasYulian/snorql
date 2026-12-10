package build

import (
	"strings"

	"github.com/DhimasYulian/snorql/internal/query"
)

// Tree is a path-based trie used to group filter parameters by their
// field path segments before recursive dispatch.
type Tree struct {
	Root *Node
}

// NewTree creates an empty filter tree with a root node.
func NewTree() *Tree {
	return &Tree{Root: NewNode("")}
}

// Insert adds a path/value pair to the tree, creating intermediate nodes as
// needed. Setting the same leaf twice is an error: silently keeping the last
// value would make the effective query depend on parameter order.
func (t *Tree) Insert(path []string, value string) error {
	n := t.Root
	for _, segment := range path {
		n = n.Child(segment)
	}

	if n.HasValue {
		return query.PathError(ErrInvalidFilters, path,
			"duplicate parameter: "+strings.Join(path, ".")+" is set more than once")
	}

	n.Value = value
	n.HasValue = true

	return nil
}
