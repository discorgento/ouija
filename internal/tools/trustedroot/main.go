// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Command trustedroot prints the trusted keys Sigstore publishes now, which
// ouija ships to verify releases when it cannot fetch them.
package main

import (
	"log"
	"os"

	"github.com/sigstore/sigstore-go/pkg/tuf"
)

func main() {
	client, err := tuf.New(tuf.DefaultOptions().WithDisableLocalCache())
	if err != nil {
		log.Fatal(err)
	}
	keys, err := client.GetTarget("trusted_root.json")
	if err != nil {
		log.Fatal(err)
	}
	if _, err := os.Stdout.Write(keys); err != nil {
		log.Fatal(err)
	}
}
