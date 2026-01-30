package buntdb_test

import (
	"fmt"

	"github.com/Chara-X/buntdb"
)

func ExampleTx_Delete() {
	db, _ := buntdb.Open(buntdb.IndexJSON("id"))
	db.Update(func(tx *buntdb.Tx) error {
		tx.CreateIndex("name", buntdb.IndexJSON("name"))
		tx.Set(`{"id": "1", "name": "John"}`)
		tx.Set(`{"id": "2", "name": "John"}`)
		tx.Set(`{"id": "3", "name": "Alice"}`)
		return nil
	})
	db.View(func(tx *buntdb.Tx) error {
		fmt.Println("Order by id:")
		tx.Ascend("", func(item any) bool {
			fmt.Printf("%s\n", item.(string))
			return true
		})
		fmt.Println("Order by name:")
		tx.Ascend("name", func(item any) bool {
			fmt.Printf("%s\n", item.(string))
			return true
		})
		return nil
	})
	db.Update(func(tx *buntdb.Tx) error {
		prev, _ := tx.Delete(`{"id": "1"}`)
		fmt.Printf("Deleted: %s\n", prev.(string))
		return nil
	})
	db.View(func(tx *buntdb.Tx) error {
		fmt.Println("Order by id:")
		tx.Ascend("", func(item any) bool {
			fmt.Printf("%s\n", item.(string))
			return true
		})
		fmt.Println("Order by name:")
		tx.Ascend("name", func(item any) bool {
			fmt.Printf("%s\n", item.(string))
			return true
		})
		return nil
	})
	// Output:
	// Order by id:
	// {"id": "1", "name": "John"}
	// {"id": "2", "name": "John"}
	// {"id": "3", "name": "Alice"}
	// Order by name:
	// {"id": "3", "name": "Alice"}
	// {"id": "1", "name": "John"}
	// {"id": "2", "name": "John"}
	// Deleted: {"id": "1", "name": "John"}
	// Order by id:
	// {"id": "2", "name": "John"}
	// {"id": "3", "name": "Alice"}
	// Order by name:
	// {"id": "3", "name": "Alice"}
	// {"id": "2", "name": "John"}
}
func ExampleTx_Rollback() {
	db, _ := buntdb.Open(buntdb.IndexJSON("id"))
	db.Update(func(tx *buntdb.Tx) error {
		tx.Set(`{"id": "1", "name": "John"}`)
		return nil
	})
	db.Update(func(tx *buntdb.Tx) error {
		tx.Set(`{"id": "2", "name": "Jane"}`)
		return fmt.Errorf("rollback this")
	})
	db.Update(func(tx *buntdb.Tx) error {
		tx.Set(`{"id": "1", "name": "Jane"}`)
		return fmt.Errorf("rollback this")
	})
	db.View(func(tx *buntdb.Tx) error {
		tx.Ascend("", func(item any) bool {
			fmt.Println(item)
			return true
		})
		return nil
	})
	// Output:
	// {"id": "1", "name": "John"}
}
func ExampleTx_CreateIndex_json() {
	db, _ := buntdb.Open(buntdb.IndexJSON("id"))
	db.Update(func(tx *buntdb.Tx) error {
		tx.CreateIndex("last_name", buntdb.IndexJSON("name.last"))
		tx.CreateIndex("age", buntdb.IndexJSON("age"))
		tx.Set(`{"id": "1", "name": {"first": "Tom", "last": "Johnson"}, "age": 38}`)
		tx.Set(`{"id": "2", "name": {"first": "Janet", "last": "Prichard"}, "age": 47}`)
		tx.Set(`{"id": "3", "name": {"first": "Carol", "last": "Anderson"}, "age": 52}`)
		tx.Set(`{"id": "4", "name": {"first": "Alan", "last": "Cooper"}, "age": 28}`)
		return nil
	})
	db.View(func(tx *buntdb.Tx) error {
		fmt.Println("Order by last name")
		tx.Ascend("last_name", func(item any) bool {
			fmt.Println(item)
			return true
		})
		fmt.Println("Order by age")
		tx.Ascend("age", func(item any) bool {
			fmt.Println(item)
			return true
		})
		fmt.Println("Order by age range 30-50")
		tx.AscendRange("age", `{"age":30}`, `{"age":50}`, func(item any) bool {
			fmt.Println(item)
			return true
		})
		return nil
	})
	// Output:
	// Order by last name
	// {"id": "3", "name": {"first": "Carol", "last": "Anderson"}, "age": 52}
	// {"id": "4", "name": {"first": "Alan", "last": "Cooper"}, "age": 28}
	// {"id": "1", "name": {"first": "Tom", "last": "Johnson"}, "age": 38}
	// {"id": "2", "name": {"first": "Janet", "last": "Prichard"}, "age": 47}
	// Order by age
	// {"id": "4", "name": {"first": "Alan", "last": "Cooper"}, "age": 28}
	// {"id": "1", "name": {"first": "Tom", "last": "Johnson"}, "age": 38}
	// {"id": "2", "name": {"first": "Janet", "last": "Prichard"}, "age": 47}
	// {"id": "3", "name": {"first": "Carol", "last": "Anderson"}, "age": 52}
	// Order by age range 30-50
	// {"id": "1", "name": {"first": "Tom", "last": "Johnson"}, "age": 38}
	// {"id": "2", "name": {"first": "Janet", "last": "Prichard"}, "age": 47}
}
func ExampleTx_CreateIndex_multipleFields() {
	db, _ := buntdb.Open(buntdb.IndexJSON("id"))
	db.Update(func(tx *buntdb.Tx) error {
		tx.CreateIndex("last_name_age", buntdb.IndexJSON("name.last"), buntdb.IndexJSON("age"))
		tx.Set(`{"id": "1", "name": {"first": "Tom", "last": "Johnson"}, "age": 38}`)
		tx.Set(`{"id": "2", "name": {"first": "Janet", "last": "Prichard"}, "age": 47}`)
		tx.Set(`{"id": "3", "name": {"first": "Carol", "last": "Anderson"}, "age": 52}`)
		tx.Set(`{"id": "4", "name": {"first": "Alan", "last": "Cooper"}, "age": 28}`)
		tx.Set(`{"id": "5", "name": {"first": "Sam", "last": "Anderson"}, "age": 51}`)
		tx.Set(`{"id": "6", "name": {"first": "Melinda", "last": "Prichard"}, "age": 44}`)
		return nil
	})
	db.View(func(tx *buntdb.Tx) error {
		tx.Ascend("last_name_age", func(item any) bool {
			fmt.Println(item)
			return true
		})
		return nil
	})
	// Output:
	// {"id": "5", "name": {"first": "Sam", "last": "Anderson"}, "age": 51}
	// {"id": "3", "name": {"first": "Carol", "last": "Anderson"}, "age": 52}
	// {"id": "4", "name": {"first": "Alan", "last": "Cooper"}, "age": 28}
	// {"id": "1", "name": {"first": "Tom", "last": "Johnson"}, "age": 38}
	// {"id": "6", "name": {"first": "Melinda", "last": "Prichard"}, "age": 44}
	// {"id": "2", "name": {"first": "Janet", "last": "Prichard"}, "age": 47}
}
func ExampleTx_DeleteAll() {
	db, _ := buntdb.Open(buntdb.IndexJSON("id"))
	db.Update(func(tx *buntdb.Tx) error {
		_ = tx.CreateIndex("name", buntdb.IndexJSON("name"))
		tx.Set(`{"id": "1", "name": "John"}`)
		tx.Set(`{"id": "2", "name": "Alice"}`)
		tx.Set(`{"id": "3", "name": "John"}`)
		return nil
	})
	db.Update(func(tx *buntdb.Tx) error {
		_ = tx.DeleteAll()
		return fmt.Errorf("rollback this")
	})
	db.View(func(tx *buntdb.Tx) error {
		n, _ := tx.Len()
		fmt.Println("len:", n)
		return nil
	})
	db.Update(func(tx *buntdb.Tx) error {
		return tx.DeleteAll()
	})
	db.View(func(tx *buntdb.Tx) error {
		n, _ := tx.Len()
		fmt.Println("len:", n)
		return nil
	})
	// Output:
	// len: 3
	// len: 0
}
