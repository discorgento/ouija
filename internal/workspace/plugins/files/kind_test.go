// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"path/filepath"
	"testing"
)

func TestKindOfTOMLNames(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]previewKind{
		"app.toml": tomlFormat, "APP.TOML": tomlFormat, ".toml": tomlFormat, "a.lock.toml": tomlFormat,
		"Cargo.lock": tomlFormat, "cargo.lock": tomlFormat, "poetry.lock": tomlFormat, "uv.lock": tomlFormat, "UV.LOCK": tomlFormat,
		"yarn.lock": noPreview, "composer.lock": noPreview, "flake.lock": noPreview, "Gemfile.lock": noPreview,
		"my-cargo.lock": noPreview, "uv.lock.bak": noPreview, "Cargo.lock.json": jsonFormat, "lock": noPreview,
		"app.tom": noPreview, "toml": noPreview, "app.toml.orig": noPreview,
	} {
		for _, path := range []string{name, filepath.Join("Cargo.lock", name), filepath.Join("a.toml", name)} {
			if got := kindOf(path); got != want {
				t.Errorf("kindOf(%q) = %v, want %v", path, got, want)
			}
		}
	}
	if !tomlFormat.data() || tomlFormat.sizeNote() != tomlSizeNote {
		t.Error("TOML is not taken as data with a note of its own")
	}
	if d := tomlFormat.render("# only a comment", 40, false, nil, nil); !d.warn || d.lines[0] != tomlEmptyNote {
		t.Errorf("TOML is not drawn by its own reader: %q", d.lines)
	}
}
