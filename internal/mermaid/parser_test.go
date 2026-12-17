// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"errors"
	"strings"
	"testing"
)

func TestParseErrors(t *testing.T) {
	t.Parallel()
	cases := map[string]error{}
	for _, s := range strings.Fields("rect box create destroy link links accTitle accDescr --- unknown") {
		cases[s+" X"] = ErrUnsupported
	}
	for _, s := range []string{"A->>B: hi; B->>A: yo", "A->>B: hi;", "A->>B: #name;", "A->>B: #55296;", `participant DB@{ "type": "database" }`, "A<<->>B:", "A<<-->>B:"} {
		cases[s] = ErrUnsupported
	}
	for _, s := range []string{"deactivate A", "A->>-B:", "A->>B-:", "option bad", "critical data", "break failure", "A==>B:", "A--->B:", "A->>:", "A->>B", "participant", "actor X as", "note over :", "note left of A,B:", "end", "else x", "and x", "opt x", "loop x\nelse y", "alt x\nand y"} {
		cases[s] = ErrSyntax
	}
	for s, want := range cases {
		t.Run(s, func(t *testing.T) {
			_, err := parse("%% comment\nsequenceDiagram\n" + s)
			prefix := "line 3: "
			if strings.Contains(s, "\n") {
				prefix = "line 4: "
			}
			if !errors.Is(err, want) || !strings.HasPrefix(err.Error(), prefix) {
				t.Fatalf("got %v, want %s%v", err, prefix, want)
			}
		})
	}
	for s, want := range map[string]error{"": ErrSyntax, "%% x": ErrSyntax, "flowchart LR": ErrUnsupported, "---": ErrUnsupported} {
		if _, err := parse(s); !errors.Is(err, want) {
			t.Errorf("%q: %v", s, err)
		}
	}
}

func TestParseSequence(t *testing.T) {
	t.Parallel()
	d, err := parse("sequenceDiagram\nactor A as Cli\x1bent\nloop retry\nalt yes\nA-->>B: x:y\nelse no\nNoTe over A,B: la\u0085bel\nend\nend")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.people) != 2 || d.people[0].label != "Client" || len(d.statements) != 7 {
		t.Fatalf("%+v", d)
	}
	msg, note := d.statements[2], d.statements[4]
	if msg.arrow != "-->>" || msg.label != "x:y" || msg.from != 0 || msg.to != 1 || note.kind != "note over" || note.label != "label" {
		t.Fatalf("%+v %+v", msg, note)
	}
}

func TestLabelSyntax(t *testing.T) {
	rows := checkRows(t, "sequenceDiagram\nparticipant A AS Alice\nA->>B: a\tb#59; #9829;#35;#27;\u202e<br />one<BR/>two<Br>three", 100)
	text := strings.Join(rows, "\n")
	for _, want := range []string{"Alice", "a b; ♥#", "one", "two", "three"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %s", want, text)
		}
	}
	if strings.ContainsAny(text, "<>\u202e") {
		t.Fatal(text)
	}
	_, err := Render("\nsequenceDiagram", 80)
	if !errors.Is(err, ErrUnsupported) || !strings.HasPrefix(err.Error(), "line 2:") {
		t.Fatal(err)
	}
}

func TestQuotedAliasID(t *testing.T) {
	t.Parallel()
	_, err := parse("sequenceDiagram\nparticipant \"Payment Service\" as PS\nPS->>B: pay")
	if !errors.Is(err, ErrUnsupported) {
		t.Fatal(err)
	}
	d, err := parse("sequenceDiagram\nparticipant PS as Payment Service\nPS->>B: pay")
	if err != nil || len(d.people) != 2 || d.people[0].label != "Payment Service" {
		t.Fatalf("%+v, %v", d, err)
	}
}
