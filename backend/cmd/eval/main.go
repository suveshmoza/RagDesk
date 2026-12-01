package main

import (
	"fmt"
	"os"

	"github.com/suveshmoza/ragdesk/backend/internal/eval"
)

func main() {
	if err := eval.CLI(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
