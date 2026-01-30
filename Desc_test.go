package buntdb_test

import (
	"fmt"

	"github.com/Chara-X/buntdb"
)

func ExampleDesc() {
	db, _ := buntdb.Open(buntdb.IndexJSON("id"))
	db.Update(func(tx *buntdb.Tx) error {
		tx.CreateIndex("last_name_age", buntdb.IndexJSON("name.last"), buntdb.Desc(buntdb.IndexJSON("age")))
		tx.Set(`{"id":"1","name":{"first":"Tom","last":"Johnson"},"age":38}`)
		tx.Set(`{"id":"2","name":{"first":"Janet","last":"Prichard"},"age":47}`)
		tx.Set(`{"id":"3","name":{"first":"Carol","last":"Anderson"},"age":52}`)
		tx.Set(`{"id":"4","name":{"first":"Alan","last":"Cooper"},"age":28}`)
		tx.Set(`{"id":"5","name":{"first":"Sam","last":"Anderson"},"age":51}`)
		tx.Set(`{"id":"6","name":{"first":"Melinda","last":"Prichard"},"age":44}`)
		return nil
	})
	db.View(func(tx *buntdb.Tx) error {
		return tx.Ascend("last_name_age", func(item any) bool {
			fmt.Println(item)
			return true
		})
	})
	// Output:
	// {"id":"3","name":{"first":"Carol","last":"Anderson"},"age":52}
	// {"id":"5","name":{"first":"Sam","last":"Anderson"},"age":51}
	// {"id":"4","name":{"first":"Alan","last":"Cooper"},"age":28}
	// {"id":"1","name":{"first":"Tom","last":"Johnson"},"age":38}
	// {"id":"2","name":{"first":"Janet","last":"Prichard"},"age":47}
	// {"id":"6","name":{"first":"Melinda","last":"Prichard"},"age":44}
}
