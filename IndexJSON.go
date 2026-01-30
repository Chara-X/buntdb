package buntdb

import (
	"github.com/tidwall/buntdb"
	"github.com/tidwall/gjson"
)

var _ = buntdb.IndexJSON

// [buntdb.IndexJSON]
func IndexJSON(path string) func(a, b any) bool {
	return func(a, b any) bool {
		return gjson.Get(a.(string), path).Less(gjson.Get(b.(string), path), false)
	}
}
