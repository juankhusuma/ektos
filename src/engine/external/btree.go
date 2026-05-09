//go:build js && wasm

package external

import (
	"encoding/json"
	"syscall/js"

	"github.com/juankhusuma/ektos/src/engine/internal/btree"
)

func RegisterBTree(tree btree.BTree) {
	js.Global().Set("btreeInsert", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) < 2 {
			return "Invalid arguments"
		}
		key := []byte(args[0].String())
		value := []byte(args[1].String())
		err := tree.Insert(key, value)
		if err != nil {
			return err.Error()
		}
		return nil
	}))

	js.Global().Set("btreeFind", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) < 1 {
			return "Invalid arguments"
		}
		key := []byte(args[0].String())
		val, err := tree.Find(key)
		if err != nil {
			return js.ValueOf(map[string]interface{}{
				"error": err.Error(),
			})
		}
		return string(val)
	}))

	js.Global().Set("btreeDelete", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) < 1 {
			return "Invalid arguments"
		}
		key := []byte(args[0].String())
		err := tree.Delete(key)
		if err != nil {
			return err.Error()
		}
		return nil
	}))

	js.Global().Set("btreeDump", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		data, err := json.Marshal(tree.Dump())
		if err != nil {
			return err.Error()
		}
		return js.Global().Get("JSON").Call("parse", string(data))
	}))
}
