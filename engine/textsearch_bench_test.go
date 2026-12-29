// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package engine

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// 3000 files of 8 KiB, with a term that is nowhere and one that is in all.
func BenchmarkSearchText(b *testing.B) {
	files := map[string]string{".gitignore": "*.log\n!keep.log\nbuild/\n/dist\n**/tmp/**\n"}
	for i := range 3000 {
		files[fmt.Sprintf("p%d/q%d/f%d.go", i%30, i%7, i)] = strings.Repeat("func Something(value int) string {\n", 230) + "// rare\n"
	}
	root := project(b, files)
	for name, term := range map[string]string{"nowhere": "absent term", "everywhere": "something"} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := SearchText(context.Background(), root, term, roomy, func(TextFile) {}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
