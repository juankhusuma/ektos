package btree

type Node struct {
	IsLeaf   bool
	Keys     [][]byte
	Values   [][]byte   // For leaf nodes (and internal if standard B-tree)
	Children []*Node    // For internal nodes
}

type btreeImpl struct {
	root   *Node
	degree int
}
