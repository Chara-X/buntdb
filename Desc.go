package buntdb

import "github.com/tidwall/buntdb"

var _ = buntdb.Desc

// [buntdb.Desc]
func Desc(less func(a, b any) bool) func(a, b any) bool {
	return func(a, b any) bool { return less(b, a) }
}
