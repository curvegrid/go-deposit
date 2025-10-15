// Package main implements the deposit-cli command line tool for managing Ethereum validator deposits
package main

import (
	"os"
)

func main() {
	if err := newRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}
