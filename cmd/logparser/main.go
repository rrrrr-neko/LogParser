package main

import (
	"fmt"
	"log"

	"github.com/rrrrr-neko/LogParser/internal/parser"
)

func main() {
	fmt.Println("LogParser v0.1")
	lines, err := parser.ReadLines("testdata/sample.log")

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("==== Первые 5 строк ====")
	for i, line := range lines {
		if i >= 5 {
			break
		}
		fmt.Println(line)
	}
}
