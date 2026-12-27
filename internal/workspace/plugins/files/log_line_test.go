// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"strings"
	"testing"
)

func TestLogText(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, line, want string }{
		{"plain", "INFO started", "INFO started"},
		{"empty", "", ""},
		{"colors", "\x1b[1;31mERROR\x1b[0m failed", "ERROR failed"},
		{"colors without their ESC", "[31mERROR[0m failed[0m", "ERROR failed"},
		{"short reset", "\x1b[31mERROR\x1b[m failed", "ERROR failed"},
		{"short reset beside a color without its ESC", "\x1b\x1b[m[31mERROR", "ERROR"},
		{"brackets that are no color", "[main] [m] [12] [1;2] [", "[main] [m] [12] [1;2] ["},
		{"duration in brackets", "rate(x[5m]) every [30m] ok", "rate(x[5m]) every [30m] ok"},
		{"level in brackets that lost its ESC", "[[32minfo[0m] [[31merror[39m] [ [32mOK[0m ]", "[info] [error] [ OK ]"},
		{"bold in brackets that lost its ESC", "[[1;31mERROR[22m] [ERROR[0;1m]", "[ERROR] [ERROR]"},
		{"short reset that lost its ESC", "[31mERROR[m x[m", "ERROR x"},
		{"short reset before a level", "[mERROR four [mWARN: x", "ERROR four WARN: x"},
		{"units in brackets", "[mV] [mAh] [mERRORS]", "[mV] [mAh] [mERRORS]"},
		{"duration at the end", "rate x[5m]", "rate x[5m]"},
		{"color before a bracket", "[\x1b[31mERROR\x1b[0m] x\x1b[31m]", "[ERROR] x]"},
		{"colored duration", "\x1b[32m[5m\x1b[0m]", "[5m]"},
		{"color without its ESC at the end", "x[0m", "x"},
		{"color cut at the end", "x [31", "x [31"},
		{"other sequences", "\x1b[2Ja\x07b\x00", "[2Jab"},
		{"tabs", "\tat x\ty", "    at x    y"},
		{"direction controls", "a\u202eb", "ab"},
		{"not UTF-8", "a\x9b2J", "a\ufffd2J"},
		{"not UTF-8 with a control", "a\x9b\x1b2J", "a\ufffd2J"},
		{"wide characters", "漢字 👍🏽 é", "漢字 👍🏽 é"},
	} {
		if got := logText(tc.line); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestLogStamp(t *testing.T) {
	t.Parallel()
	for _, stamp := range []string{
		"2026-12-27T10:00:00",
		"2026-12-27T10:00:00Z",
		"2026-12-27 10:00:00",
		"2026-12-27 10:00",
		"2026-12-27T10:00:00.120Z",
		"2026-12-27T10:00:00.123456789+03:00",
		"2026-12-27 10:00:00,123",
		"2026-12-27 10:00:00:123",
		"2026-12-27T10:00:00-0300",
		"2026-12-27T10:00:00-03",
		"2026-12-27 10:00:00 +03:00",
		"2026-12-27 10:00:00.5 -0300",
		"2026-12-27 10:00:00 Z",
		"2026-12-27 10:00:00 UTC",
		"2026/12/27 10:00:00",
		"2026/12/27 10:00:00.123456",
		"12/27 10:00:00",
		"27/12/2026 10:00:00",
		"27/12/26 10:00:00",
		"27-Dec-2026 10:00:00",
		"27-DEC-2026 10:00:00",
		"2026-Dec-27 10:00:00.123",
		"Dec 18 10:20:30",
		"Dec 27, 2026 10:00:11 AM",
		"Dec 7, 2026 9:05:01 PM",
		"Dec  8 10:20:30",
		"10:00:00",
		"10:00:00.123",
	} {
		for _, form := range []struct{ open, close string }{{"", ""}, {"[", "]"}, {"time=", ""}, {`time="`, `"`}} {
			whole := form.open + stamp + form.close
			for _, rest := range []string{"", " started", " 漢字"} {
				if got := readLogLine(whole + rest).stamp; got != len(whole) {
					t.Errorf("%q: time ends at %d, want %d", whole+rest, got, len(whole))
				}
			}
		}
	}
}

func TestLogStampStopsWhereTheTimeDoes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ line, want string }{
		{"2026-12-27 10:00:00: started", "2026-12-27 10:00:00"},
		{"2026-12-27 10:00:00:started", "2026-12-27 10:00:00"},
		{"2026-12-27 10:00:00. Started", "2026-12-27 10:00:00"},
		{"2026-12-27T10:00:00+03:00[Europe/Berlin] x", "2026-12-27T10:00:00+03:00"},
		{"[10:00:00 INFO]: joined", "[10:00:00"},
		{"[10:00:00]INFO", "[10:00:00]"},
		{"[27-Dec-2026 10:00:00 UTC] PHP Warning:  x", "[27-Dec-2026 10:00:00 UTC]"},
		{"[27-Dec-2026 10:00:00 America/Sao_Paulo] x", "[27-Dec-2026 10:00:00"},
		{"10:00:00-11:00:00 busy", "10:00:00"},
		{"10:00:00 -5 items", "10:00:00"},
		{"10:00:00 Zone ready", "10:00:00"},
		{`time="2026-12-27T10:00:00Z" level=info`, `time="2026-12-27T10:00:00Z"`},
		{"[1766829600 x]", "[1766829600"},
	} {
		if got := tc.line[:readLogLine(tc.line).stamp]; got != tc.want {
			t.Errorf("%q: time %q, want %q", tc.line, got, tc.want)
		}
	}
}

func TestLogStampNearMisses(t *testing.T) {
	t.Parallel()
	for _, line := range []string{
		"1.2.3 released",
		"192.168.0.1 GET /",
		"10.0.0.1:8080 up",
		"1766829600123 id",
		"17668296001 id",
		"176682960 id",
		"1766829600, then",
		"1766829600. Then",
		"1766829600] x",
		"[1766829600,2]",
		"12:30 lunch",
		"at12:30:00",
		"we met at 10:00:00",
		"10:00:00:ab:cd:ef",
		"00:11:22:33:44:55 joined",
		"10:20:30:123:4::1",
		"10:00:00h",
		"10:00:000",
		"2026-12-27T10:00:00Zulu",
		"2026-12-27 started",
		"12026-12-27 10:00:00",
		"2026-12-2710:00:00",
		"run 18 10:20:30",
		"27-abc-2026 10:00:00",
		"Dec",
		"De",
		"December 18 10:20:30",
		"time=12ms",
		"time=",
		`time="`,
		"[",
		"[]",
		"[main] x",
		"１０:00:00",
	} {
		if got := readLogLine(line).stamp; got != 0 {
			t.Errorf("%q: false time %q", line, line[:got])
		}
	}
}

func TestLogLevels(t *testing.T) {
	t.Parallel()
	for word, rank := range map[string]logRank{
		"TRACE": logLow, "DEBUG": logLow, "VERBOSE": logLow,
		"INFO": logInfo, "NOTICE": logInfo,
		"WARN": logWarn, "WARNING": logWarn,
		"ERROR": logError, "ERR": logError, "SEVERE": logError,
		"FATAL": logFatal, "CRITICAL": logFatal, "PANIC": logFatal, "ALERT": logFatal, "EMERGENCY": logFatal,
	} {
		lower := strings.ToLower(word)
		title := word[:1] + lower[1:]
		for _, tc := range []struct {
			before, word, after string
			want                logRank
		}{
			{"", word, "", rank},
			{"", word, " x", rank},
			{"2026-12-27T10:00:00Z ", word, " x", rank},
			{"[10:00:00]", word, "x: y"[1:], rank},
			{"main.", word, ": x", rank},
			{"[", word, " ] x", rank},
			{"[", lower, "] x", rank},
			{"[ ", lower, " ] x", rank},
			{"[", title, "] x", rank},
			{"a level=", lower, " msg=x", rank},
			{"level=\"", lower, "\" msg=x", rank},
			{"lvl=", lower, "", rank},
			{"severity='", title, "' x", rank},
			{"", lower, ": x", rank},
			{"x ", title, ":", rank},
			{"", lower, "", logNone},
			{"an ", lower, " happened", logNone},
			{"", title, " x", logNone},
			{"", lower, ":x", logNone},
			{"[", lower, " x]", logNone},
			{"mylevel=", lower, " x", logNone},
			{"", word, "_CODE", logNone},
			{"", word, "2", logNone},
			{"MY", word, " x", logNone},
			{"_", word, " x", logNone},
			{"2", word, " x", logNone},
			{"É", word, " x", logNone},
			{"", word, "É", logNone},
		} {
			line := tc.before + tc.word + tc.after
			want := logLine{stamp: logStamp(line), rank: tc.want}
			if want.rank != logNone {
				want.from, want.to = len(tc.before), len(tc.before)+len(tc.word)
			}
			if got := readLogLine(line); got != want {
				t.Errorf("%q: got %+v, want %+v", line, got, want)
			}
		}
	}
}

// The first word that is a level wins, wherever the others are.
func TestLogFirstLevel(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		line, word string
		rank       logRank
	}{
		{"INFO: the last error 500", "INFO", logInfo},
		{"INFO then ERROR", "INFO", logInfo},
		{"GET /x level=info ERROR", "info", logInfo},
		{"ERROR_CODE MYERROR ERR2 level=warn", "warn", logWarn},
		{"no error yet [warn] x", "warn", logWarn},
		{"PHP Fatal error:  Uncaught", "error", logError},
		{"漢字 ERROR x", "ERROR", logError},
		{"漢字ERROR失敗", "ERROR", logError},
		{"👍🏽 ERROR x", "ERROR", logError},
		{"\xff\xfe ERROR", "ERROR", logError},
		{"panic: runtime error: index out of range", "panic", logFatal},
	} {
		got := readLogLine(tc.line)
		if got.rank != tc.rank || tc.line[got.from:got.to] != tc.word {
			t.Errorf("%q: got %+v (%q), want %q", tc.line, got, tc.line[got.from:got.to], tc.word)
		}
	}
}

// The limit is in characters, and a word that crosses it is not a level.
func TestLogLevelLimit(t *testing.T) {
	t.Parallel()
	for _, char := range []string{".", "é ", "漢", "😀"} {
		size := len([]rune(char))
		for _, tc := range []struct {
			before int
			want   logRank
		}{{logLevelChars - 5, logError}, {logLevelChars - 4, logNone}, {logLevelChars, logNone}} {
			lead := strings.Repeat(char, tc.before/size) + strings.Repeat(" ", tc.before%size)
			for _, after := range []string{"", " x", " " + strings.Repeat("x", 1000)} {
				if got := readLogLine(lead + "ERROR" + after).rank; got != tc.want {
					t.Errorf("%d of %q before: rank %d, want %d", tc.before, char, got, tc.want)
				}
			}
		}
	}
	// The word goes on after the limit, so what is inside it is not a level.
	if got := readLogLine(strings.Repeat(".", logLevelChars-5) + "ERRORS").rank; got != logNone {
		t.Errorf("part of a word read as a level: %d", got)
	}
	// The time counts for the limit.
	const stamp = "2026-12-27T10:00:00Z"
	if got := readLogLine(stamp + strings.Repeat(".", logLevelChars-len(stamp)-4) + "ERROR").rank; got != logNone {
		t.Errorf("level read after the limit: %d", got)
	}
}

func TestLogMarks(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		line string
		want logLine
	}{
		{"", logLine{}},
		{"    ", logLine{}},
		{" x", logLine{marked: true}},
		{"    10:00:00 ERROR x", logLine{marked: true}},
		{"at com.shop.Pay(Pay.java:88) ERROR", logLine{marked: true}},
		{"Caused by: java.io.IOException: ERROR", logLine{marked: true}},
		{"... 12 more", logLine{marked: true}},
		{"goroutine 1 [running]:", logLine{marked: true}},
		{"Traceback (most recent call last):", logLine{trace: true}},
		{"Traceback of the error", logLine{}},
		{"attempt 1", logLine{}},
		{"Caused by nothing", logLine{}},
		{"... more", logLine{}},
		{"... 12 others", logLine{}},
		{"...", logLine{}},
		{"goroutines", logLine{}},
	} {
		if got := readLogLine(tc.line); got != tc.want {
			t.Errorf("%q: got %+v, want %+v", tc.line, got, tc.want)
		}
	}
}

// Every line of the log is read on every key, so the usual ones allocate
// nothing.
func TestLogLineAllocatesNothing(t *testing.T) {
	for _, line := range []string{
		"2026-12-27T10:00:00.123Z INFO [main] request served in 12 ms",
		"rate(x[5m]) of [main] is 12",
		"[27-Dec-2026 10:00:00 UTC] warning: disk almost full",
		"Dec  8 10:20:30 host app[12]: started",
		`time="2026-12-27T10:00:00Z" level=error msg="refused"`,
		"plain text with 漢字 and no level at all",
		"at com.shop.Pay(Pay.java:88)",
	} {
		if n := testing.AllocsPerRun(100, func() { readLogLine(logText(line)) }); n != 0 {
			t.Errorf("%q: %v allocations", line, n)
		}
	}
}

func BenchmarkReadLogLine(b *testing.B) {
	for _, bc := range []struct{ name, line string }{
		{"usual", "2026-12-27T10:00:00.123Z INFO [main] request served in 12 ms"},
		{"no level", strings.Repeat("some plain words ", 7)},
		{"1 MiB", strings.Repeat("words ", maxRead/6)},
	} {
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				readLogLine(bc.line)
			}
		})
	}
}

// The level is looked for in the first 80 characters, the time included.
func TestLogLevelReach(t *testing.T) {
	t.Parallel()
	for spaces, want := range map[int]logRank{75: logError, 76: logNone} {
		line := "x" + strings.Repeat("-", spaces-1) + "ERROR"
		if got := readLogLine(line).rank; got != want {
			t.Errorf("a level ending at character %d: rank %d, want %d", spaces+5, got, want)
		}
	}
	if stamp := readLogLine("2026-12-27 10:00:00 GMT x").stamp; stamp != len("2026-12-27 10:00:00 GMT") {
		t.Errorf("GMT is not in the time: %d", stamp)
	}
}

// Seconds since 1970 are a bare number, so alone on a line they are taken for
// an identifier.
func TestLogEpoch(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]int{
		"1766829600": 0, "1766829600.123": 0, "1766829600 x": 10, "1766829600.123 x": 14,
		"[1766829600]": 12, "[1766829600.123] x": 16, "time=1766829600": 15, "time=1766829600 x": 15,
	} {
		if got := readLogLine(line).stamp; got != want {
			t.Errorf("%q: time ends at %d, want %d", line, got, want)
		}
	}
}
