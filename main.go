package main

import (
	"os"

	"github.com/potsbo/tsuimux/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
