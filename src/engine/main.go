package main

import (
	"fmt"
	"runtime"
	"github.com/juankhusuma/ektos/src/engine/internal/btree"
)

func main() {
	fmt.Println("Initializing Ektos B-Tree Engine...")
	tree := btree.New()
	
	if runtime.GOOS == "js" && runtime.GOARCH == "wasm" {
		fmt.Println("WASM environment detected. Starting JS bridge...")
		runWasm(tree)
	} else {
		fmt.Println("Native environment detected. B-Tree engine ready.")
	}
}
