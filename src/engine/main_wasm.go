//go:build js && wasm

package main

import (
	"github.com/juankhusuma/ektos/src/engine/external"
	"github.com/juankhusuma/ektos/src/engine/internal/btree"
)

func runWasm(tree btree.BTree) {
	external.RegisterBTree(tree)
	select {}
}
