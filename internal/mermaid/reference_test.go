// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
)

func TestSequenceReferences(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/sequence_reference.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Source     string
		Unsupported      bool
		People, Messages []string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Unsupported {
				if _, err := Render(tc.Source, 100); !errors.Is(err, ErrUnsupported) {
					t.Fatalf("expected unsupported, got %v", err)
				}
				return
			}
			checkRows(t, tc.Source, 100)
			d, err := parse(tc.Source)
			if err != nil {
				t.Fatal(err)
			}
			var ids, messages []string
			for _, p := range d.people {
				ids = append(ids, p.id)
			}
			for _, m := range d.statements {
				if m.kind == message {
					messages = append(messages, ids[m.from]+m.arrow+ids[m.to]+": "+m.label)
				}
			}
			if !slices.Equal(ids, tc.People) || !slices.Equal(messages, tc.Messages) {
				t.Fatalf("got %q %q, want %q %q", ids, messages, tc.People, tc.Messages)
			}
		})
	}
}
