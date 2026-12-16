// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
)

// answerTail is how much of the end of a conversation is read for its last answer:
// the whole of it may take many megabytes.
const answerTail = 256 << 10

var (
	// effortWord is what an effort may look like, and modelID the id of a model:
	// they are drawn on the screen.
	effortWord = regexp.MustCompile(`^[a-z]{1,16}$`)
	modelID    = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z_./:@\[\]-]{0,39}$`)
	// claudeModel is the family and version in the id of a Claude model, whatever
	// the provider and the date around them.
	claudeModel = regexp.MustCompile(`(?:^|\.|/)claude-([a-z]+)-(\d{1,2})(?:-(\d{1,2}))?(?:$|[^0-9A-Za-z])`)
)

// modelName is a model's id as shown to the user: "opus 5.5" for a Claude model,
// another's id as it is, and "" for what is not an id.
func modelName(id string) string {
	if m := claudeModel.FindStringSubmatch(id); m != nil {
		name := m[1] + " " + m[2]
		if m[3] != "" {
			name += "." + m[3]
		}
		return name
	}
	if modelID.MatchString(id) {
		return id
	}
	return ""
}

// claudeAnswer reads, near the end of a conversation of Claude Code, the model
// and the effort of its last answer, as "opus 5.5 · high", or only the one that
// is there. ok is false when there is no answer there.
func claudeAnswer(path string) (by string, ok bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", false
	}
	data, err := io.ReadAll(io.NewSectionReader(f, max(info.Size()-answerTail, 0), answerTail))
	if err != nil {
		return "", false
	}
	for len(data) > 0 {
		at := bytes.LastIndexByte(data, '\n')
		last := data[at+1:]
		data = data[:max(at, 0)]
		// Most lines are told apart without reading them as JSON.
		if !bytes.Contains(last, []byte(`"assistant"`)) {
			continue
		}
		var said struct {
			Type      string `json:"type"`
			Effort    string `json:"effort"`
			Sidechain bool   `json:"isSidechain"` // a subagent's
			Message   struct {
				Model string `json:"model"`
			} `json:"message"`
		}
		// The first line may be cut, and the last one still being written. Claude
		// Code's own messages, such as its errors, are from no model.
		if json.Unmarshal(last, &said) != nil || said.Type != "assistant" || said.Sidechain || said.Message.Model == "<synthetic>" {
			continue
		}
		model, effort := modelName(said.Message.Model), said.Effort
		if !effortWord.MatchString(effort) {
			return model, true
		}
		if model == "" {
			return effort, true
		}
		return model + " · " + effort, true
	}
	return "", false
}

// claudeAnswerText reads, near the end of a conversation of Claude Code, the
// text of its last answer. ok is false when there is none there.
func claudeAnswerText(path string) (text string, ok bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", false
	}
	data, err := io.ReadAll(io.NewSectionReader(f, max(info.Size()-answerTail, 0), answerTail))
	if err != nil {
		return "", false
	}
	for len(data) > 0 {
		at := bytes.LastIndexByte(data, '\n')
		last := data[at+1:]
		data = data[:max(at, 0)]
		if !bytes.Contains(last, []byte(`"assistant"`)) {
			continue
		}
		var said struct {
			Type      string `json:"type"`
			Sidechain bool   `json:"isSidechain"`
			Message   struct {
				Content []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(last, &said) != nil || said.Type != "assistant" || said.Sidechain {
			continue
		}
		for _, c := range slices.Backward(said.Message.Content) {
			if c.Type == "text" && strings.TrimSpace(c.Text) != "" {
				return c.Text, true
			}
		}
	}
	return "", false
}
