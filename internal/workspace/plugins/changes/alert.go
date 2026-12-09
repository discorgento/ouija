// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package changes

import (
	"errors"

	"github.com/discorgento/ouija/internal/workspace/plugins/changes/gitrepo"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// whatFailed is all git said of why it did not do something, or the error.
func whatFailed(err error) string {
	var refused *gitrepo.Refused
	if errors.As(err, &refused) && refused.Full() != "" {
		return refused.Full()
	}
	return ui.OneLine(err.Error())
}
