// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/discorgento/ouija/internal/termsafe"
)

// A line is read by hand and not by regexp: every line of the log goes
// through here on every key typed beside the preview, and regexp took seven times
// longer.

// logRank is how serious the level of a line is, from none to the worst.
type logRank int

const (
	logNone  logRank = iota
	logLow           // TRACE, DEBUG, VERBOSE
	logInfo          // INFO, NOTICE
	logWarn          // WARN, WARNING
	logError         // ERROR, ERR, SEVERE
	logFatal         // FATAL, CRITICAL, PANIC, ALERT, EMERGENCY
)

// logLine is what is recognized in a line of a log; offsets are bytes of it.
type logLine struct {
	stamp    int     // end of the time at its start, or 0
	from, to int     // where the word of its level is, when rank is not logNone
	rank     logRank // its level
	marked   bool    // it has the mark of a line that goes on from the one above
	trace    bool    // it opens a Python traceback, a group of its own unless under a warning or worse
}

// logLevelChars is how far into a line its level is looked for, in characters.
// Programs write it near the start; further on, the word is part of a message.
const logLevelChars = 80

// logText is a line of the file as it is drawn: without control characters,
// what is left of the colors of a program, or tabs.
func logText(line string) string {
	// The colors that still have their ESC go before Clean takes it, since
	// without it some read as text.
	line = termsafe.Clean(logUncolor(line, "\x1b["))
	if !utf8.ValidString(line) {
		// A stray byte can be a control of its own to a terminal.
		line = strings.ToValidUTF8(line, "\ufffd")
	}
	return strings.ReplaceAll(logUncolor(line, "["), "\t", "    ")
}

// logUncolor is line without its colors, which start with opener: "\x1b[", or
// "[" for the ones that lost their ESC, as all do in a file that the card reads.
// With the ESC it is always a color; without it, logBareColor tells.
func logUncolor(line, opener string) string {
	bare := opener == "["
	var out strings.Builder
	kept := 0
	for at := 0; ; {
		open := strings.Index(line[at:], opener)
		if open < 0 {
			break
		}
		open += at
		first := open + len(opener)
		at = first
		for at < len(line) && (logDigit(line[at]) || line[at] == ';') {
			at++
		}
		if at == len(line) || line[at] != 'm' {
			continue
		}
		if bare && !logBareColor(line[first:at], line[at+1:]) {
			continue
		}
		at++
		out.WriteString(line[kept:open])
		kept = at
	}
	if kept == 0 {
		return line
	}
	out.WriteString(line[kept:])
	return out.String()
}

// logBareColor reports whether "[", code and "m" are what is left of a color
// before the text after. With no number it is one only when nothing is joined
// to it, or "[main]" would lose its start, unless that is a level in capitals. Before a "]" a number alone is text,
// as the "[5m]" of "rate(x[5m])", unless it is one that ends a color, as in a
// green "info" between brackets: "[[32minfo[39m]".
func logBareColor(code, after string) bool {
	if code == "" {
		return after == "" || after[0] == ' ' || logOpensInCapitals(after)
	}
	if !strings.HasPrefix(after, "]") || strings.Contains(code, ";") {
		return true
	}
	switch code {
	case "0", "00", "22", "23", "24", "27", "28", "29", "39", "49":
		return true
	}
	return false
}

// logOpensInCapitals reports whether s starts with a level in capitals.
func logOpensInCapitals(s string) bool {
	end := 0
	for end < len(s) && end <= len("EMERGENCY") && s[end] >= 'A' && s[end] <= 'Z' {
		end++
	}
	return !logGlued(s, end) && logWordRank(s, 0, end) != logNone
}

// readLogLine recognizes the time, the level and the mark of a line, which is
// one that logText returned.
func readLogLine(line string) logLine {
	if line == "" || line[0] == ' ' && strings.TrimLeft(line, " ") == "" {
		return logLine{}
	}
	// The marks come first: a level or a time in a line of a trace belongs to
	// what the trace tells, not to the log.
	if logMarked(line) {
		return logLine{marked: true}
	}
	if strings.HasPrefix(line, "Traceback (most recent call last)") {
		return logLine{trace: true}
	}
	found := logLine{stamp: logStamp(line)}
	found.from, found.to, found.rank = logLevel(line, found.stamp)
	return found
}

// logMarked reports whether line starts as one that goes on from another does.
func logMarked(line string) bool {
	switch line[0] {
	case ' ':
		return true
	case 'a':
		return strings.HasPrefix(line, "at ")
	case 'C':
		return strings.HasPrefix(line, "Caused by:")
	case 'g':
		return strings.HasPrefix(line, "goroutine ")
	case '.':
		count, ok := strings.CutPrefix(line, "... ")
		rest := strings.TrimLeft(count, "0123456789")
		return ok && len(rest) < len(count) && strings.HasPrefix(rest, " more")
	}
	return false
}

// logLevel finds the first level of line from the byte from on, which is after
// its time.
func logLevel(line string, from int) (start, end int, rank logRank) {
	start = -1
	// A time is ASCII, so its bytes are its characters.
	for i, chars := from, from; ; chars++ {
		size, inWord := logWordRune(line, i)
		switch {
		case inWord && start < 0:
			start = i
		case !inWord && start >= 0:
			if rank = logWordRank(line, start, i); rank != logNone {
				return start, i, rank
			}
			start = -1
		}
		// The character after the last one is read only to end a word there.
		if size == 0 || chars >= logLevelChars {
			return 0, 0, logNone
		}
		i += size
	}
}

// logWordRune is the bytes of the character of line at i, 0 at its end, and
// whether it is part of a word. A letter without case, as in Chinese, is not:
// those languages put no space before a level.
func logWordRune(line string, i int) (size int, inWord bool) {
	if i >= len(line) {
		return 0, false
	}
	if line[i] < utf8.RuneSelf {
		return 1, logWordByte(line[i])
	}
	r, size := utf8.DecodeRuneInString(line[i:])
	return size, unicode.IsUpper(r) || unicode.IsLower(r)
}

// logWordRank is the level that the word line[start:end] says. In capitals the
// word is enough. In any other case it is most often prose ("no error found"),
// and counts only where a program marks it as the level.
func logWordRank(line string, start, end int) logRank {
	word := line[start:end]
	if len(word) < len("ERR") || len(word) > len("EMERGENCY") {
		return logNone
	}
	var buffer [len("EMERGENCY")]byte
	capitals := true
	for i := range len(word) {
		c := word[i]
		if c >= 'a' && c <= 'z' {
			capitals = false
			c -= 'a' - 'A'
		}
		buffer[i] = c
	}
	rank := logNone
	switch string(buffer[:len(word)]) {
	case "TRACE", "DEBUG", "VERBOSE":
		rank = logLow
	case "INFO", "NOTICE":
		rank = logInfo
	case "WARN", "WARNING":
		rank = logWarn
	case "ERROR", "ERR", "SEVERE":
		rank = logError
	case "FATAL", "CRITICAL", "PANIC", "ALERT", "EMERGENCY":
		rank = logFatal
	}
	if rank == logNone || capitals || logLevelMark(line, start, end) {
		return rank
	}
	return logNone
}

// logLevelMark reports whether the word line[start:end] is written as a level:
// "[info]", "level=info" or "info: ".
func logLevelMark(line string, start, end int) bool {
	after := line[end:]
	if after == ":" || strings.HasPrefix(after, ": ") {
		return true
	}
	if strings.HasSuffix(strings.TrimRight(line[:start], " "), "[") {
		// Levels are padded to a common length, so a few spaces are enough, and
		// a long line is not read to its end.
		after = after[:min(len(after), logLevelChars)]
		return strings.HasPrefix(strings.TrimLeft(after, " "), "]")
	}
	before := line[:start]
	if quote := len(before) - 1; quote >= 0 && (before[quote] == '"' || before[quote] == '\'') {
		before = before[:quote]
	}
	for _, key := range [...]string{"level=", "lvl=", "severity="} {
		if name, ok := strings.CutSuffix(before, key); ok {
			return name == "" || !logWordByte(name[len(name)-1])
		}
	}
	return false
}

// logTimeShapes are the dates and hours a line can start with, up to the
// minutes. In a shape 0 is a digit, a the name of a month, _ a T or a space, +
// a sign, and anything else itself. Day and month are not told apart, since the
// time is only drawn in gray.
var logTimeShapes = [...]string{
	"0000-00-00_00:00",
	"0000/00/00 00:00",
	"00/00/0000 00:00",
	"00/00/00 00:00",
	"00/00 00:00",
	"00-a-0000 00:00",
	"0000-a-00 00:00",
	"a 00 00:00",
	"a  0 00:00",
	"a 00, 0000 00:00",
	"a 00, 0000 0:00",
	"a 0, 0000 00:00",
	"a 0, 0000 0:00",
	logHourShape,
}

// logHourShape is an hour with no date, which needs its seconds: "12:30" alone
// opens sentences too.
const logHourShape = "00:00"

// logZoneShapes are what can follow the hour: a time zone, or its half of the day. After a space the
// offset needs its minutes, or "10:00:00 -5 items" would have one.
var logZoneShapes = [...]string{"Z", "+00:00", "+0000", "+00", " Z", " +00:00", " +0000", " UTC", " GMT", " AM", " PM"}

// logStamp is the end of the time line starts with, or 0.
func logStamp(line string) int {
	at, closer := 0, byte(0)
	switch {
	case strings.HasPrefix(line, "["):
		at, closer = 1, ']'
	case strings.HasPrefix(line, `time="`):
		at, closer = len(`time="`), '"'
	case strings.HasPrefix(line, "time="):
		at = len("time=")
	}
	end := logEpoch(line, at, closer)
	if end == 0 {
		end = logTime(line, at)
	}
	if end > 0 && closer != 0 && end < len(line) && line[end] == closer {
		end++
	}
	return end
}

// logEpoch is the end of the seconds since 1970 at a byte of line, or 0. It is
// a bare number, so it must have the 10 digits of the years 2001 to 2286 and
// something after it, or a line with only an identifier would be a time; closer
// is what may end it besides a space.
func logEpoch(line string, at int, closer byte) int {
	end := logShape(line, at, "0000000000")
	if end == 0 {
		return 0
	}
	end = logFraction(line, end, ".")
	if end == len(line) {
		// After "time=" it says itself what it is.
		if strings.HasPrefix(line, "time=") {
			return end
		}
		return 0
	}
	if line[end] == ' ' || closer != 0 && line[end] == closer {
		return end
	}
	return 0
}

// logTime is the end of the date and hour at a byte of line, or 0.
func logTime(line string, at int) int {
	for _, shape := range logTimeShapes {
		end := logShape(line, at, shape)
		if end == 0 {
			continue
		}
		dated := shape != logHourShape
		if seconds := logShape(line, end, ":00"); seconds > 0 {
			end = logFraction(line, seconds, ".,")
			// Some programs part the milliseconds with a colon.
			if millis := logShape(line, seconds, ":000"); millis > 0 && !logGlued(line, millis) {
				end = millis
			}
		} else if !dated {
			return 0
		}
		for _, zone := range logZoneShapes {
			if after := logShape(line, end, zone); after > 0 && !logGlued(line, after) {
				return after
			}
		}
		// "2026-12-27 10:00:00:text" is a time, "10:00:00:ab:cd:ef" an address.
		if logGlued(line, end) && !(dated && line[end] == ':') {
			return 0
		}
		return end
	}
	return 0
}

// logFraction is the end of the fraction of a second at a byte of line, after
// one of the separators, or at itself when there is none.
func logFraction(line string, at int, separators string) int {
	if at+1 >= len(line) || strings.IndexByte(separators, line[at]) < 0 || !logDigit(line[at+1]) {
		return at
	}
	for at++; at < len(line) && logDigit(line[at]); at++ {
	}
	return at
}

// logShape is the end of what is at a byte of line when it has the shape, which
// logTimeShapes explains, or 0.
func logShape(line string, at int, shape string) int {
	for i := range len(shape) {
		if at >= len(line) {
			return 0
		}
		c, ok := line[at], false
		switch shape[i] {
		case '0':
			ok = logDigit(c)
		case '_':
			ok = c == 'T' || c == ' '
		case '+':
			ok = c == '+' || c == '-'
		case 'a':
			ok = logMonth(line[at:])
			at += len("Jan") - 1
		default:
			ok = c == shape[i]
		}
		if !ok {
			return 0
		}
		at++
	}
	return at
}

// logMonth reports whether s starts with the short name of a month, in English
// as the programs that write one do, in any case.
func logMonth(s string) bool {
	if len(s) < len("Jan") {
		return false
	}
	switch string([]byte{s[0] | 0x20, s[1] | 0x20, s[2] | 0x20}) {
	case "jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec":
		return true
	}
	return false
}

// logGlued reports whether what ends at a byte of line goes on there, so that
// it is part of a longer word or number.
func logGlued(line string, end int) bool {
	if end >= len(line) {
		return false
	}
	if line[end] == ':' && end+1 < len(line) {
		return line[end+1] == ':' || logWordByte(line[end+1])
	}
	return logWordByte(line[end])
}

// logWordByte reports whether c is an ASCII letter, a digit or an underscore,
// which make one word with a level beside them.
func logWordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || logDigit(c)
}

// logDigit reports whether c is a digit.
func logDigit(c byte) bool { return c >= '0' && c <= '9' }
