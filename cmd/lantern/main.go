package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("lantern ssg starting...")
	if len(os.Args) < 2 {
		fmt.Println("usage: lantern <dir>")
		return
	}
	fmt.Println("building site from", os.Args[1])
}
