// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build ouija_unattested

package update

// attested is false only in the builds of the update test
// (internal/update/published), whose archives no workflow has attested. No
// release is built with this tag.
const attested = false
