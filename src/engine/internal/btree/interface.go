package btree

import "github.com/juankhusuma/ektos/src/engine/constant"

type BTree interface {
	Insert(key []byte, value []byte) error
	Delete(key []byte) error
	Find(key []byte) ([]byte, error)
	Dump() interface{}
}

func New() BTree {
	return &btreeImpl{
		root: &Node{
			IsLeaf: true,
		},
		degree: constant.BTreeDegree,
	}
}
