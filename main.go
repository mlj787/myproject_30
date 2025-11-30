package main

import (
	"cxchain223/kvstore"
	"cxchain223/trie"
	"fmt"
)

func main() {
	db := kvstore.NewLevelDB("./leveldb")
	state := trie.NewState(db, trie.EmptyHash)
	key:=[]byte("hello")
	value:=[]byte("hello")
	state.Store(key,value)
	state.Store([]byte("band"), []byte("band"))
	value, err := state.Load(key)
	fmt.Println(string(value), err)

}
