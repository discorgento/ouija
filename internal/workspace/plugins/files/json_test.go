// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"strings"
	"testing"
)

func TestRenderJSON(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"nested", `{"a":[true,null,{"b":"ok"}]}`, `{
  "a": [
    true,
    null,
    {
      "b": "ok"
    }
  ]
}`},
		{"duplicates", `{"z":12345678901234567890,"a":1e+03,"z":false}`, `{
  "z": 12345678901234567890,
  "a": 1e+03,
  "z": false
}`},
		{"empty", `[{},[]]`, "[\n  {},\n  []\n]"},
		{"scalar", " -0.00 \n", "-0.00"},
		{"two documents", "{} []", "Invalid JSON at 1:4"},
		{"comma", "[1,]", "Invalid JSON at 1:4"},
		{"missing comma", "[\n  1 2]", "Invalid JSON at 2:5"},
		{"truncated", `{"x":`, "Invalid JSON at 1:5"},
		{"empty file", "", "Invalid JSON at 1:1"},
		{"controls", `{"\u001b[2J":"\u0007\u001b[31m\n\t"}`, "{\n" + `  "[2J": "[31m\n\t"` + "\n}"},
		{"wide", `"界🙂"`, `"界🙂"`},
		{"size", strings.Repeat(" ", maxRead) + "0", jsonSizeNote},
		{"depth", strings.Repeat("[", 65) + strings.Repeat("]", 65), "JSON preview limited to 64 levels."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := renderJSON(tc.src, 80)
			if got := strings.Join(strip(d.lines), "\n"); got != tc.want {
				t.Errorf("unexpected preview %q", got)
			}
			if strings.ContainsAny(strings.Join(d.lines, ""), "\a\n\t") || strings.Contains(strings.Join(d.lines, ""), "\x1b[2J") {
				t.Fatal("control in preview")
			}
		})
	}
}

func TestJSONWrap(t *testing.T) {
	for _, s := range []string{strings.Repeat("x", 100000), strings.Repeat("界🙂", 50)} {
		d := renderJSON(`"`+s+`"`, 9)
		rows := strip(d.lines)
		if strings.Join(rows, "") != `"`+s+`"` {
			t.Fatal("string lost on wrap")
		}
		for _, row := range rows {
			cells := 0
			for _, r := range row {
				cells++
				if r == '界' || r == '🙂' {
					cells++
				}
			}
			if cells > 9 {
				t.Fatal("row too wide")
			}
		}
	}
}

func TestJSONAtLimits(t *testing.T) {
	for _, src := range []string{strings.Repeat("[", 64) + strings.Repeat("]", 64), strings.Repeat(" ", maxRead-1) + "1"} {
		if len(renderJSON(src, 40).spans) != 1 {
			t.Fatal("valid JSON refused at limit")
		}
	}
}

func TestJSONWarnings(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, src string
		warn      bool
	}{
		{"syntax", "[1,]", true},
		{"depth", strings.Repeat("[", 65) + strings.Repeat("]", 65), true},
		{"size", strings.Repeat(" ", maxRead) + "1", true},
		{"message as content", `"Invalid JSON at 1:4"`, false},
		{"limit as content", `"JSON preview limited to 1 MiB."`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := renderJSON(tc.src, 80)
			if d.warn != tc.warn || len(d.lines) != 1 {
				t.Fatalf("warn %v, rows %d", d.warn, len(d.lines))
			}
		})
	}
}
