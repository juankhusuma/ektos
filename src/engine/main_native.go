//go:build !js || !wasm

package main

import (
	"github.com/juankhusuma/ektos/src/engine/internal/btree"
)

func runWasm(tree btree.BTree) {
	// No-op for native builds
}
