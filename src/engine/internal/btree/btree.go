package btree

import (
	"bytes"
	"errors"
)

func (b *btreeImpl) Find(key []byte) ([]byte, error) {
	return b.search(b.root, key)
}

func (b *btreeImpl) search(x *Node, key []byte) ([]byte, error) {
	i := 0
	for i < len(x.Keys) && bytes.Compare(key, x.Keys[i]) > 0 {
		i++
	}

	if i < len(x.Keys) && bytes.Equal(key, x.Keys[i]) {
		return x.Values[i], nil
	}

	if x.IsLeaf {
		return nil, errors.New("key not found")
	}

	return b.search(x.Children[i], key)
}

func (b *btreeImpl) Insert(key []byte, value []byte) error {
	root := b.root
	if len(root.Keys) == 2*b.degree-1 {
		newRoot := &Node{
			IsLeaf:   false,
			Children: []*Node{root},
		}
		b.root = newRoot
		b.splitChild(newRoot, 0)
		b.insertNonFull(newRoot, key, value)
	} else {
		b.insertNonFull(root, key, value)
	}
	return nil
}

func (b *btreeImpl) splitChild(x *Node, i int) {
	t := b.degree
	y := x.Children[i]
	z := &Node{
		IsLeaf: y.IsLeaf,
	}

	// Move the last t-1 keys of y to z
	z.Keys = append(z.Keys, y.Keys[t:]...)
	z.Values = append(z.Values, y.Values[t:]...)
	if !y.IsLeaf {
		z.Children = append(z.Children, y.Children[t:]...)
	}

	// Median key
	medianKey := y.Keys[t-1]
	medianValue := y.Values[t-1]

	// Truncate y
	y.Keys = y.Keys[:t-1]
	y.Values = y.Values[:t-1]
	if !y.IsLeaf {
		y.Children = y.Children[:t]
	}

	// Insert z into x's children
	x.Children = append(x.Children, nil)
	copy(x.Children[i+2:], x.Children[i+1:])
	x.Children[i+1] = z

	// Insert median key into x
	x.Keys = append(x.Keys, nil)
	copy(x.Keys[i+1:], x.Keys[i:])
	x.Keys[i] = medianKey

	x.Values = append(x.Values, nil)
	copy(x.Values[i+1:], x.Values[i:])
	x.Values[i] = medianValue
}

func (b *btreeImpl) insertNonFull(x *Node, key []byte, value []byte) {
	i := len(x.Keys) - 1
	if x.IsLeaf {
		for j := 0; j < len(x.Keys); j++ {
			if bytes.Equal(key, x.Keys[j]) {
				x.Values[j] = value
				return
			}
		}

		x.Keys = append(x.Keys, nil)
		x.Values = append(x.Values, nil)
		for i >= 0 && bytes.Compare(key, x.Keys[i]) < 0 {
			x.Keys[i+1] = x.Keys[i]
			x.Values[i+1] = x.Values[i]
			i--
		}
		x.Keys[i+1] = key
		x.Values[i+1] = value
	} else {
		for j := 0; j < len(x.Keys); j++ {
			if bytes.Equal(key, x.Keys[j]) {
				x.Values[j] = value
				return
			}
		}

		for i >= 0 && bytes.Compare(key, x.Keys[i]) < 0 {
			i--
		}
		i++
		if len(x.Children[i].Keys) == 2*b.degree-1 {
			b.splitChild(x, i)
			if bytes.Compare(key, x.Keys[i]) > 0 {
				i++
			}
		}
		b.insertNonFull(x.Children[i], key, value)
	}
}

func (b *btreeImpl) Dump() interface{} {
	return b.dumpNode(b.root)
}

func (b *btreeImpl) dumpNode(x *Node) interface{} {
	keys := make([]string, len(x.Keys))
	for i, k := range x.Keys {
		keys[i] = string(k)
	}

	res := map[string]interface{}{
		"isLeaf": x.IsLeaf,
		"keys":   keys,
	}

	if x.IsLeaf {
		values := make([]string, len(x.Values))
		for i, v := range x.Values {
			values[i] = string(v)
		}
		res["values"] = values
	} else {
		children := make([]interface{}, len(x.Children))
		for i, child := range x.Children {
			children[i] = b.dumpNode(child)
		}
		res["children"] = children
	}

	return res
}

func (b *btreeImpl) Delete(key []byte) error {
	if _, err := b.Find(key); err != nil {
		return err
	}
	b.delete(b.root, key)
	if len(b.root.Keys) == 0 && !b.root.IsLeaf {
		b.root = b.root.Children[0]
	}
	return nil
}

func (b *btreeImpl) delete(x *Node, key []byte) {
	t := b.degree
	i := 0
	for i < len(x.Keys) && bytes.Compare(key, x.Keys[i]) > 0 {
		i++
	}

	if i < len(x.Keys) && bytes.Equal(key, x.Keys[i]) {
		if x.IsLeaf {
			// Case 1: Key is in leaf node
			x.Keys = append(x.Keys[:i], x.Keys[i+1:]...)
			x.Values = append(x.Values[:i], x.Values[i+1:]...)
		} else {
			// Case 2: Key is in internal node
			y := x.Children[i]
			z := x.Children[i+1]
			if len(y.Keys) >= t {
				kPrime, vPrime := b.getPredecessor(y)
				x.Keys[i] = kPrime
				x.Values[i] = vPrime
				b.delete(y, kPrime)
			} else if len(z.Keys) >= t {
				kPrime, vPrime := b.getSuccessor(z)
				x.Keys[i] = kPrime
				x.Values[i] = vPrime
				b.delete(z, kPrime)
			} else {
				b.merge(x, i)
				b.delete(y, key)
			}
		}
	} else {
		// Case 3: Key is not in current node
		if x.IsLeaf {
			return // Key not found (already checked in Delete but just in case)
		}
		child := x.Children[i]
		if len(child.Keys) < t {
			if i > 0 && len(x.Children[i-1].Keys) >= t {
				b.borrowFromPrev(x, i)
			} else if i < len(x.Children)-1 && len(x.Children[i+1].Keys) >= t {
				b.borrowFromNext(x, i)
			} else {
				if i < len(x.Children)-1 {
					b.merge(x, i)
				} else {
					b.merge(x, i-1)
					i--
				}
			}
		}
		b.delete(x.Children[i], key)
	}
}

func (b *btreeImpl) getPredecessor(x *Node) ([]byte, []byte) {
	for !x.IsLeaf {
		x = x.Children[len(x.Children)-1]
	}
	return x.Keys[len(x.Keys)-1], x.Values[len(x.Values)-1]
}

func (b *btreeImpl) getSuccessor(x *Node) ([]byte, []byte) {
	for !x.IsLeaf {
		x = x.Children[0]
	}
	return x.Keys[0], x.Values[0]
}

func (b *btreeImpl) merge(x *Node, i int) {
	y := x.Children[i]
	z := x.Children[i+1]

	// Push key from x down to y
	y.Keys = append(y.Keys, x.Keys[i])
	y.Values = append(y.Values, x.Values[i])

	// Append z's keys and values to y
	y.Keys = append(y.Keys, z.Keys...)
	y.Values = append(y.Values, z.Values...)
	if !y.IsLeaf {
		y.Children = append(y.Children, z.Children...)
	}

	// Remove key and child from x
	x.Keys = append(x.Keys[:i], x.Keys[i+1:]...)
	x.Values = append(x.Values[:i], x.Values[i+1:]...)
	x.Children = append(x.Children[:i+1], x.Children[i+2:]...)
}

func (b *btreeImpl) borrowFromPrev(x *Node, i int) {
	child := x.Children[i]
	sibling := x.Children[i-1]

	// Move child's keys, values and children to the right
	child.Keys = append([][]byte{nil}, child.Keys...)
	child.Values = append([][]byte{nil}, child.Values...)
	copy(child.Keys[1:], child.Keys[0:])
	copy(child.Values[1:], child.Values[0:])
	child.Keys[0] = x.Keys[i-1]
	child.Values[0] = x.Values[i-1]

	if !child.IsLeaf {
		child.Children = append([]*Node{sibling.Children[len(sibling.Children)-1]}, child.Children...)
		sibling.Children = sibling.Children[:len(sibling.Children)-1]
	}

	x.Keys[i-1] = sibling.Keys[len(sibling.Keys)-1]
	x.Values[i-1] = sibling.Values[len(sibling.Values)-1]
	sibling.Keys = sibling.Keys[:len(sibling.Keys)-1]
	sibling.Values = sibling.Values[:len(sibling.Values)-1]
}

func (b *btreeImpl) borrowFromNext(x *Node, i int) {
	child := x.Children[i]
	sibling := x.Children[i+1]

	child.Keys = append(child.Keys, x.Keys[i])
	child.Values = append(child.Values, x.Values[i])

	if !child.IsLeaf {
		child.Children = append(child.Children, sibling.Children[0])
		sibling.Children = append(sibling.Children[:0], sibling.Children[1:]...)
	}

	x.Keys[i] = sibling.Keys[0]
	x.Values[i] = sibling.Values[0]
	sibling.Keys = append(sibling.Keys[:0], sibling.Keys[1:]...)
	sibling.Values = append(sibling.Values[:0], sibling.Values[1:]...)
}
