package main

import (
	"fmt"
	"regexp"
)

func main() {
	re := regexp.MustCompile(`(\w+)@(\w+)\.com`)
	text := "alice@example.com, bob@golang.com, carol@test.com"

	// Before Go 1.28: FindAllStringSubmatch builds the whole [][]string up front.
	//   for _, m := range re.FindAllStringSubmatch(text, -1) { ... }
	//
	// Go 1.28: iterate matches lazily with range-over-func.
	for m := range re.AllStringSubmatch(text) {
		fmt.Printf("user=%s domain=%s\n", m[1], m[2])
	}

	// Since matching is incremental, breaking out stops the search early.
	for s := range re.AllString(text) {
		fmt.Println("first:", s)
		break
	}

	// SplitSeq is the iterator version of Split.
	sep := regexp.MustCompile(`\s*[,;]\s*`)
	for field := range sep.SplitSeq("a, b;c ,  d") {
		fmt.Printf("%q\n", field)
	}
}
