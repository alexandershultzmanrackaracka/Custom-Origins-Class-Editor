package main

import (
	"fmt"
	"os"
)

func main() {
	a, e := regulation(os.Args[1])
	if e != nil {
		panic(e)
	}
	counts := map[string]int{}
	for _, v := range a {
		counts[v.Category]++
	}
	fmt.Println(len(a), counts)
}
