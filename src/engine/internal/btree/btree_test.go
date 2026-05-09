package btree_test

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/juankhusuma/ektos/src/engine/internal/btree"
)

var _ = Describe("Btree", func() {
	var bt btree.BTree

	BeforeEach(func() {
		bt = btree.New()
	})

	Describe("Inserting and Finding keys", func() {
		It("should be able to find an inserted key", func() {
			key := []byte("key1")
			val := []byte("val1")
			err := bt.Insert(key, val)
			Expect(err).ToNot(HaveOccurred())

			foundVal, err := bt.Find(key)
			Expect(err).ToNot(HaveOccurred())
			Expect(foundVal).To(Equal(val))
		})

		It("should return an error when finding a non-existent key", func() {
			_, err := bt.Find([]byte("non-existent"))
			Expect(err).To(HaveOccurred())
		})

		It("should handle multiple insertions and splits", func() {
			// Insert many keys to trigger splits
			for i := 0; i < 200; i++ {
				key := []byte(fmt.Sprintf("key%03d", i))
				val := []byte(fmt.Sprintf("val%03d", i))
				err := bt.Insert(key, val)
				Expect(err).ToNot(HaveOccurred())
			}

			for i := 0; i < 200; i++ {
				key := []byte(fmt.Sprintf("key%03d", i))
				val := []byte(fmt.Sprintf("val%03d", i))
				foundVal, err := bt.Find(key)
				Expect(err).ToNot(HaveOccurred())
				Expect(foundVal).To(Equal(val))
			}
		})
	})

	Describe("Deleting keys", func() {
		It("should be able to delete a key", func() {
			key := []byte("key1")
			val := []byte("val1")
			bt.Insert(key, val)

			err := bt.Delete(key)
			Expect(err).ToNot(HaveOccurred())

			_, err = bt.Find(key)
			Expect(err).To(HaveOccurred())
		})

		It("should handle bulk deletions", func() {
			count := 500
			for i := 0; i < count; i++ {
				key := []byte(fmt.Sprintf("key%03d", i))
				val := []byte(fmt.Sprintf("val%03d", i))
				bt.Insert(key, val)
			}

			// Delete even keys
			for i := 0; i < count; i += 2 {
				key := []byte(fmt.Sprintf("key%03d", i))
				err := bt.Delete(key)
				Expect(err).ToNot(HaveOccurred())
			}

			// Verify even keys are gone and odd keys remain
			for i := 0; i < count; i++ {
				key := []byte(fmt.Sprintf("key%03d", i))
				val := []byte(fmt.Sprintf("val%03d", i))
				foundVal, err := bt.Find(key)
				if i%2 == 0 {
					Expect(err).To(HaveOccurred())
				} else {
					Expect(err).ToNot(HaveOccurred())
					Expect(foundVal).To(Equal(val))
				}
			}
		})
	})
})
