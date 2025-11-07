package main

import (
	"fmt"
	"github.com/Mike-droid/passgen"
)

func main() {
	cfg := passgen.Config {
		Length : 20,
		UseUpper : true,
		UseLower : true,
		UseNumbers : true,
		UseSymbols : true,
	}

	fmt.Println(passgen.Generate(cfg))
}
