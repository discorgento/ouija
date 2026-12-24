// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package ci

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// fakeGH answers `gh api` from files named after the path it asks for, as the
// script's --jq would have printed them, so the decisions are tested without GitHub.
const fakeGH = `#!/bin/sh
for a; do case $a in repos/*) key=$a ;; esac; done
key=${key%%\?*}
f="$ANSWERS/$(printf %s "$key" | tr / _)"
[ -f "$f" ] || { echo "no answer for $key" >&2; exit 1; }
cat "$f"
`

// rerun runs rerun-unacquired.sh in DRY_RUN for attempt of run 1, with jobs[n] as
// the jobs of attempt n and notes[id] as the failure annotations of job id.
func rerun(t *testing.T, attempt int, jobs map[int]string, notes map[string]string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	answers := filepath.Join(dir, "answers")
	if err := os.Mkdir(answers, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(answers, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for n, text := range jobs {
		write("repos_o_r_actions_runs_1_attempts_"+strconv.Itoa(n)+"_jobs", text)
	}
	for id, text := range notes {
		write("repos_o_r_check-runs_"+id+"_annotations", text)
	}
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fakeGH), 0o755); err != nil {
		t.Fatal(err)
	}
	// Read here, not run by path, so that go test sees a change to the script.
	script, err := os.ReadFile("rerun-unacquired.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", "-c", string(script))
	cmd.Env = append(os.Environ(),
		"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"ANSWERS="+answers,
		"GITHUB_REPOSITORY=o/r",
		"RUN_ID=1",
		"ATTEMPT="+strconv.Itoa(attempt),
		"DRY_RUN=1",
	)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

const (
	mac        = "screen (mac, Terminal and iTerm2)"
	unacquired = "The job was not acquired by Runner of type hosted even after multiple attempts\n"
	terminal   = "Process completed with exit code 1.\nTerminal does not answer Apple Events after two minutes, before the test began\n"
	again      = "would run the failed jobs of 1 again"
	left       = "failed for another reason: " + mac + ". Nothing is run again."
)

func TestRerunRunsAgainOnlyWhatHadNoUsableMachine(t *testing.T) {
	for _, tc := range []struct {
		name    string
		attempt int
		jobs    map[int]string
		notes   map[string]string
		want    string
	}{
		{
			name:    "no machine",
			attempt: 1,
			jobs:    map[int]string{1: "10 success started screen (linux, Terminator)\n11 cancelled unstarted " + mac + "\n12 failure started screen\n"},
			notes:   map[string]string{"11": unacquired},
			want:    "no machine: " + mac,
		},
		{
			name:    "Terminal never answered",
			attempt: 1,
			jobs:    map[int]string{1: "11 failure started " + mac + "\n"},
			notes:   map[string]string{"11": terminal},
			want:    "Terminal never answered: " + mac,
		},
		{
			name:    "Terminal never answered and iTerm2 failed",
			attempt: 1,
			jobs:    map[int]string{1: "11 failure started " + mac + "\n"},
			notes:   map[string]string{"11": terminal + "Process completed with exit code 1.\niTerm2: the icons are boxes\n"},
			want:    left,
		},
		{
			name:    "Terminal never answered and a second step failed",
			attempt: 1,
			jobs:    map[int]string{1: "11 failure started " + mac + "\n"},
			notes:   map[string]string{"11": terminal + "Process completed with exit code 1.\n"},
			want:    left,
		},
		{
			name:    "Terminal stopped answering after ouija drove it",
			attempt: 1,
			jobs:    map[int]string{1: "11 failure started " + mac + "\n"},
			notes:   map[string]string{"11": "Process completed with exit code 1.\nTerminal does not answer Apple Events after two minutes\n"},
			want:    left,
		},
		{
			name:    "Terminal never answered, with no exit of a step",
			attempt: 1,
			jobs:    map[int]string{1: "11 failure started " + mac + "\n"},
			notes:   map[string]string{"11": "Terminal does not answer Apple Events after two minutes, before the test began\n"},
			want:    left,
		},
		{
			name:    "cancelled at once after a shortage",
			attempt: 5,
			jobs: map[int]string{
				3: "31 cancelled unstarted " + mac + "\n",
				4: "41 cancelled unstarted " + mac + "\n",
				5: "51 cancelled unstarted " + mac + "\n",
			},
			notes: map[string]string{"31": unacquired, "41": "", "51": ""},
			want:  "cancelled before it had a machine: " + mac,
		},
		{
			name:    "cancelled with no shortage before",
			attempt: 2,
			jobs: map[int]string{
				1: "11 failure started " + mac + "\n",
				2: "21 cancelled unstarted " + mac + "\n",
			},
			notes: map[string]string{"11": "the icons are boxes\n", "21": ""},
			want:  left,
		},
		{
			name:    "cancelled after another job had no machine",
			attempt: 2,
			jobs: map[int]string{
				1: "11 cancelled unstarted test (macos-latest)\n12 failure started " + mac + "\n",
				2: "21 cancelled unstarted " + mac + "\n",
			},
			notes: map[string]string{"11": unacquired, "12": "the icons are boxes\n", "21": ""},
			want:  left,
		},
		{
			name:    "cancelled by a newer run",
			attempt: 2,
			jobs: map[int]string{
				1: "11 cancelled unstarted " + mac + "\n",
				2: "21 cancelled unstarted " + mac + "\n",
			},
			notes: map[string]string{"11": unacquired, "21": "Canceling since a higher priority waiting request for screen-refs/pull/1/merge exists\n"},
			want:  left,
		},
		{
			name:    "cancelled after it started",
			attempt: 2,
			jobs: map[int]string{
				1: "11 cancelled unstarted " + mac + "\n",
				2: "21 cancelled started " + mac + "\n",
			},
			notes: map[string]string{"11": unacquired, "21": ""},
			want:  left,
		},
		{
			name:    "a test failed beside a job with no machine",
			attempt: 1,
			jobs:    map[int]string{1: "11 cancelled unstarted test (macos-latest)\n12 failure started test (linux 7.3, race)\n"},
			notes:   map[string]string{"11": unacquired, "12": "Process completed with exit code 1.\n"},
			want:    "failed for another reason: test (linux 7.3, race). Nothing is run again.",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := rerun(t, tc.attempt, tc.jobs, tc.notes)
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if !strings.Contains(out, tc.want) {
				t.Errorf("want %q in:\n%s", tc.want, out)
			}
			if runs := !strings.Contains(tc.want, "Nothing is run again."); strings.Contains(out, again) != runs {
				t.Errorf("run again: want %v:\n%s", runs, out)
			}
		})
	}
}

// A note that could not be read is not the same as no note: the script stops,
// as it did before it read notes apart.
func TestRerunStopsWhenTheNotesCannotBeRead(t *testing.T) {
	out, err := rerun(t, 2,
		map[int]string{1: "11 cancelled unstarted " + mac + "\n", 2: "21 cancelled unstarted " + mac + "\n"},
		map[string]string{"11": unacquired})
	if err == nil || strings.Contains(out, again) {
		t.Errorf("want a failure and nothing run again, got %v:\n%s", err, out)
	}
}
