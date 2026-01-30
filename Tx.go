package buntdb

import (
	"sort"

	"github.com/tidwall/btree"
	"github.com/tidwall/buntdb"
)

var _ buntdb.Tx

// [buntdb.Tx]
type Tx struct {
	db       *DB
	writable bool
	idxsBak  map[string]*btree.BTree
	itemsBak map[any]any
}

// [buntdb.Tx.Indexes]
func (tx *Tx) Indexes() ([]string, error) {
	names := make([]string, 0, len(tx.db.idxs))
	for name := range tx.db.idxs {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

// [buntdb.Tx.CreateIndex]
func (tx *Tx) CreateIndex(name string, less ...func(a, b any) bool) error {
	idx := btree.New(func(a, b any) bool {
		for _, l := range less {
			if l(b, a) {
				return false
			}
			if l(a, b) {
				return true
			}
		}
		return tx.db.idxs[""].Less(a, b)
	})
	tx.Ascend("", func(item any) bool {
		idx.Set(item)
		return true
	})
	tx.db.idxs[name] = idx
	if _, ok := tx.idxsBak[name]; !ok {
		tx.idxsBak[name] = nil
	}
	return nil
}

// [buntdb.Tx.DropIndex]
func (tx *Tx) DropIndex(name string) error {
	idx := tx.db.idxs[name]
	delete(tx.db.idxs, name)
	if _, ok := tx.idxsBak[name]; !ok {
		tx.idxsBak[name] = idx
	}
	return nil
}

// [buntdb.Tx.Len]
func (tx *Tx) Len() (int, error) { return tx.db.idxs[""].Len(), nil }

// [buntdb.Tx.Get]
func (tx *Tx) Get(item any) (any, error) { return tx.db.idxs[""].Get(item), nil }

// [buntdb.Tx.Set]
func (tx *Tx) Set(item any) (any, error) {
	prev, _ := tx.Get(item)
	for _, idx := range tx.db.idxs {
		idx.Set(item)
	}
	if _, ok := tx.itemsBak[item]; !ok {
		tx.itemsBak[item] = prev
	}
	return prev, nil
}

// [buntdb.Tx.Delete]
func (tx *Tx) Delete(item any) (any, error) {
	prev, _ := tx.Get(item)
	for _, idx := range tx.db.idxs {
		if prev != nil {
			idx.Delete(prev)
		}
	}
	if _, ok := tx.itemsBak[item]; !ok {
		tx.itemsBak[item] = prev
	}
	return prev, nil
}

// [buntdb.Tx.DeleteAll]
func (tx *Tx) DeleteAll() error {
	for name, idx := range tx.db.idxs {
		tx.db.idxs[name] = btree.New(idx.Less)
		if _, ok := tx.idxsBak[name]; !ok {
			tx.idxsBak[name] = idx
		}
	}
	return nil
}

// [buntdb.Tx.Ascend]
func (tx *Tx) Ascend(index string, iterator func(item any) bool) error {
	tx.db.idxs[index].Ascend(nil, iterator)
	return nil
}

// [buntdb.Tx.AscendGreaterOrEqual]
func (tx *Tx) AscendGreaterOrEqual(index string, pivot any, iterator func(item any) bool) error {
	tx.db.idxs[index].Ascend(pivot, iterator)
	return nil
}

// [buntdb.Tx.AscendRange]
func (tx *Tx) AscendRange(index string, greaterOrEqual, lessThan any, iterator func(item any) bool) error {
	return tx.AscendGreaterOrEqual(index, greaterOrEqual, func(item any) bool {
		if tx.db.idxs[index].Less(item, lessThan) {
			return iterator(item)
		}
		return false
	})
}

// [buntdb.Tx.AscendEqual]
func (tx *Tx) AscendEqual(index string, pivot any, iterator func(item any) bool) error {
	return tx.AscendGreaterOrEqual(index, pivot, func(item any) bool {
		if !tx.db.idxs[index].Less(pivot, item) {
			return iterator(item)
		}
		return false
	})
}

// [buntdb.Tx.Commit]
func (tx *Tx) Commit() error {
	if tx.writable {
		tx.db.mu.Unlock()
	} else {
		tx.db.mu.RUnlock()
	}
	return nil
}

// [buntdb.Tx.Rollback]
func (tx *Tx) Rollback() error {
	if tx.writable {
		for name, idx := range tx.idxsBak {
			if idx == nil {
				delete(tx.db.idxs, name)
			} else {
				tx.db.idxs[name] = idx
			}
		}
		for item, prev := range tx.itemsBak {
			for _, idx := range tx.db.idxs {
				if prev == nil {
					idx.Delete(item)
				} else {
					idx.Set(prev)
				}
			}
		}
		tx.db.mu.Unlock()
	} else {
		tx.db.mu.RUnlock()
	}
	return nil
}
