package buntdb

import (
	"sync"

	"github.com/tidwall/btree"
	"github.com/tidwall/buntdb"
)

var _ buntdb.DB

// [buntdb.DB]
type DB struct {
	idxs map[string]*btree.BTree
	mu   sync.RWMutex
}

// [buntdb.Open]
func Open(less func(a, b any) bool) (*DB, error) {
	return &DB{map[string]*btree.BTree{"": btree.New(less)}, sync.RWMutex{}}, nil
}

// [buntdb.DB.Begin]
func (db *DB) Begin(writable bool) (*Tx, error) {
	tx := &Tx{db, writable, map[string]*btree.BTree{}, map[any]any{}}
	if tx.writable {
		tx.db.mu.Lock()
	} else {
		tx.db.mu.RLock()
	}
	return tx, nil
}

// [buntdb.DB.Update]
func (db *DB) Update(fn func(tx *Tx) error) error {
	tx, err := db.Begin(true)
	if err == nil {
		if err = fn(tx); err != nil {
			_ = tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}
	return err
}

// [buntdb.DB.View]
func (db *DB) View(fn func(tx *Tx) error) error {
	tx, err := db.Begin(false)
	if err == nil {
		if err = fn(tx); err != nil {
			_ = tx.Rollback()
		} else {
			err = tx.Rollback()
		}
	}
	return err
}

// [buntdb.DB.Close]
func (db *DB) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	return nil
}
