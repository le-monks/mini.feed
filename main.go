package main

import (
	"fmt"
	"minifeed/flow"
)

func main() {
	file, _ := flow.Extract("feed_bruto.xml")
	return
	//streamReader := xmlStreamReader.New(file)
	//for streamReader.Next() {
	//	item, err = streamReader.Get()
	//	if err != nil {
	//		panic(err)
	//	}
	//	fmt.Print(flow.Item{})
	//}
}
