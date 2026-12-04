// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package models lists providers and their models: each provider's own list
// from its API (live.go, cached under the user cache dir), with a small
// built-in catalog as the offline fallback. Safe for concurrent use: the
// catalog never changes after it is built.
package models

import (
	"maps"
	"slices"
	"sync"
)

// ─── Types ────────────────────────────────────────────────────────────────

// ModelsFile is the in-memory structure of providers and models.
type ModelsFile struct {
	Providers map[string]ProviderDef
}

// ProviderDef describes a provider and the models it supports.
type ProviderDef struct {
	// Label is an optional human-readable name.
	Label string
	// Models is a map of model ID → metadata.
	Models map[string]ModelDef
}

// ModelDef describes a single model within a provider.
type ModelDef struct {
	Label         string
	ContextWindow int
}

// ─── Singleton ────────────────────────────────────────────────────────────

// Load returns the global Store. Safe for concurrent use.
var Load = sync.OnceValue(func() *Store {
	return &Store{data: defaultModels()}
})

// Store holds the canonical models list, immutable after init.
// For testability, construct directly: &Store{data: &ModelsFile{...}}.
type Store struct {
	data *ModelsFile
}

// ─── Defaults ─────────────────────────────────────────────────────────────

// defaultModels returns the built-in models: the offline fallback and the
// labels/context sizes a provider's API leaves out. Pickers list each
// provider's models from its own API first (Store.List), so this list only
// needs a few well-known entries — it is not the source of truth.
func defaultModels() *ModelsFile {
	return &ModelsFile{
		Providers: map[string]ProviderDef{
			"anthropic": {
				Label: "Anthropic (Claude)",
				Models: map[string]ModelDef{
					"claude-opus-5-5":   {Label: "Claude Opus 5.5", ContextWindow: 1_000_000},
					"claude-sonnet-5-5": {Label: "Claude Sonnet 5.5", ContextWindow: 1_000_000},
					"claude-haiku-5-5":  {Label: "Claude Haiku 5.5", ContextWindow: 1_000_000},
					"claude-fable-5-1":  {Label: "Claude Fable 5.1", ContextWindow: 1_000_000},
				},
			},
			"openai": {
				Label: "OpenAI (GPT)",
				Models: map[string]ModelDef{
					"gpt-4o":      {Label: "GPT-4o", ContextWindow: 128_000},
					"gpt-4o-mini": {Label: "GPT-4o Mini", ContextWindow: 128_000},
					"o3-mini":     {Label: "o3 Mini", ContextWindow: 200_000},
				},
			},
			"openrouter": {
				// Free models come and go (every one listed here on 2026-10-19
				// was gone by 2026-10-21); the setup lists the live ones, and
				// these are only its fallback. openrouter/free routes to
				// whatever free model is up, so it keeps working.
				Label: "OpenRouter (free models)",
				Models: map[string]ModelDef{
					"openrouter/free":                        {Label: "OpenRouter Free (routes to a free model)"},
					"minimax/minimax-m3.1-flash:free":        {Label: "MiniMax M3.1 Flash (free)"},
					"nvidia/nemotron-3-ultra-550b-a55b:free": {Label: "Nemotron 3 Ultra (free)"},
					"google/gemma-4-26b-a4b-it:free":         {Label: "Gemma 4 26B (free)"},
					"poolside/laguna-s-2.1:free":             {Label: "Laguna S 2.1 (free)"},
				},
			},
			"opencode": {
				// Observed 2026-10-19: OpenCode's free tier answers 403 FreeTierError
				// ("can only be used from within OpenCode") to other clients.
				Label: "OpenCode Zen (its free tier only works inside the OpenCode app)",
				Models: map[string]ModelDef{
					"big-pickle":             {Label: "Big Pickle"},
					"deepseek-v4-flash-free": {Label: "DeepSeek V4 Flash"},
					"mimo-v2.5-free":         {Label: "MiMo V2.5"},
					"north-mini-code-free":   {Label: "North Mini Code"},
					"nemotron-3-ultra-free":  {Label: "Nemotron 3 Ultra"},
				},
			},
			"ollama": {
				Label: "Ollama (local, free)",
				Models: map[string]ModelDef{
					"qwen2.5-coder": {Label: "Qwen 2.5 Coder"},
					"llama3.2":      {Label: "Llama 3.2"},
					"mistral":       {Label: "Mistral"},
				},
			},
		},
	}
}

// ─── Public API ───────────────────────────────────────────────────────────

// ProvidersFor returns the provider picker list restricted to the providers
// that actually exist at runtime. `registered` is the registry's name list:
// catalog entries whose provider is not registered are dropped (selecting one
// could only fail with "unknown provider"), and registered providers absent
// from the catalog are appended so they stay reachable. Labels come from the
// catalog when known, else the name itself.
func (s *Store) ProvidersFor(registered []string) (names, labels []string) {

	reg := make(map[string]struct{}, len(registered))
	for _, name := range registered {
		reg[name] = struct{}{}
	}

	var extra []string
	if s.data == nil {
		for name := range reg {
			extra = append(extra, name)
		}
	} else {
		for name := range s.data.Providers {
			if _, ok := reg[name]; ok {
				names = append(names, name)
			}
		}
		for name := range reg {
			if _, ok := s.data.Providers[name]; !ok {
				extra = append(extra, name)
			}
		}
	}

	slices.Sort(names)
	slices.Sort(extra)
	names = append(names, extra...)

	labels = make([]string, len(names))
	for i, name := range names {
		if s.data != nil {
			if pd := s.data.Providers[name]; pd.Label != "" {
				labels[i] = pd.Label
				continue
			}
		}
		labels[i] = name
	}
	return names, labels
}

// Models returns the sorted list of model names for the given provider.
// Returns nil if the provider is unknown.
func (s *Store) Models(provider string) []string {
	if s.data == nil {
		return nil
	}
	pd, ok := s.data.Providers[provider]
	if !ok {
		return nil
	}
	return slices.Sorted(maps.Keys(pd.Models))
}

// ModelInfo returns the metadata for a specific model, if it exists.
// ollamaDefaultContext is Ollama's default context size (num_ctx) when the
// model's own is not known: a model may support more, but Ollama runs it with
// this unless configured otherwise.
const ollamaDefaultContext = 4096

// ContextWindow is the context size, in tokens, to plan a run for with model:
// from list (a provider's fetched list) when it says, else the catalog, else
// Ollama's default for ollama, else 0 (unknown).
func (s *Store) ContextWindow(provider, model string, list []Model) int {
	for _, m := range list {
		if m.ID == model && m.ContextWindow > 0 {
			return m.ContextWindow
		}
	}
	if info, ok := s.ModelInfo(provider, model); ok && info.ContextWindow > 0 {
		return info.ContextWindow
	}
	if provider == "ollama" {
		return ollamaDefaultContext
	}
	return 0
}

func (s *Store) ModelInfo(provider, model string) (ModelDef, bool) {
	if s.data == nil {
		return ModelDef{}, false
	}
	pd, ok := s.data.Providers[provider]
	if !ok {
		return ModelDef{}, false
	}
	md, ok := pd.Models[model]
	return md, ok
}
