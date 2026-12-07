// Drill 06: Strings, Runes, Streaming I/O, JSON & Time (Go Essentials)
//
// Focus: Go-specific stdlib workhorses that show up constantly in CoderPad & production:
//   - UTF-8 runes vs bytes (unicode/utf8, []rune, strings.Builder)
//   - Streaming readers with bufio.Scanner + strings.Cut
//   - Bounded-memory streaming top-K over io.Reader
//   - encoding/json (struct tags, json.NewDecoder streaming NDJSON)
//   - time.Parse (Go's reference time: Mon Jan 2 15:04:05 MST 2006) & Truncate
//   - regexp extraction
//
// Useful stdlib packages: bufio, container/heap, encoding/json, io, regexp, slices, strings, time
// Run in VS Code: Cmd+Shift+B (or `go run ./drills/06_strings_io_json_time`)
package main

import (
	"io"
	"strings"

	"github.com/senthil1216/adventures/internal/drill"
)

// --- G1. UTF-8 safe ReverseRunes & TruncateRunes ---
// ReverseRunes reverses a UTF-8 string by runes (NOT bytes!).
// TruncateRunes truncates s to at most maxRunes runes; if truncated and maxRunes >= 3,
// replace the last 3 runes with "...". If maxRunes < 3, return the first maxRunes runes.
// Examples:
//   ReverseRunes("héllo🔥")      -> "🔥olléh"
//   TruncateRunes("héllo🔥!", 5) -> "hé..."
//   TruncateRunes("héllo", 5)    -> "héllo"

func ReverseRunes(s string) string {
	panic("TODO")
}

func TruncateRunes(s string, maxRunes int) string {
	panic("TODO")
}

// --- G2. Streaming line reader that skips & counts ---
// CleanReader wraps an io.Reader using bufio.Scanner and yields trimmed non-blank,
// non-comment ('#') lines one at a time without loading the whole stream into memory.
// After iteration completes, Skipped() returns how many lines were skipped, and Err()
// returns any scanner error.

type CleanReader struct {
	// add scanner, skipped count, current line
}

func NewCleanReader(r io.Reader) *CleanReader {
	panic("TODO")
}

func (cr *CleanReader) Next() bool {
	panic("TODO")
}

func (cr *CleanReader) Line() string {
	panic("TODO")
}

func (cr *CleanReader) Skipped() int {
	panic("TODO")
}

func (cr *CleanReader) Err() error {
	panic("TODO")
}

// --- G3. K longest lines from a stream ---
// Read lines from r using bufio.Scanner WITHOUT storing all lines in memory.
// Return the k longest lines (by byte length), longest first.
// Ties: whichever line appeared earlier in the stream comes first.

type LineStat struct {
	Len  int
	Text string
}

func LongestLines(r io.Reader, k int) ([]LineStat, error) {
	panic("TODO")
}

// --- G4. Streaming NDJSON event summary ---
// Input is newline-delimited JSON (one JSON object per line), e.g.:
//   {"user":"alice","action":"click","ms":120}
//   {"user":"bob","action":"click","ms":80,"error":true}
//   {"user":"alice","action":"view","ms":40}
// Decode with json.NewDecoder (streaming) and return per-user stats:
//   TotalCount (all events), ErrorCount (where error == true), TotalMS (sum of ms).
// Return an error on malformed JSON.

type UserStats struct {
	TotalCount int
	ErrorCount int
	TotalMS    int
}

func SummarizeNDJSON(r io.Reader) (map[string]UserStats, error) {
	panic("TODO")
}

// --- G5. Bucket RFC3339 timestamps by minute ---
// Parse each RFC3339 timestamp string, convert to UTC, truncate to the minute
// (formatted as "2006-01-02T15:04Z"), and return buckets sorted chronologically.
// Return an error if any timestamp is invalid.

type MinuteBucket struct {
	Minute string
	Count  int
}

func BucketByMinute(timestamps []string) ([]MinuteBucket, error) {
	panic("TODO")
}

// --- G6. Extract key=value pairs with regexp ---
// Extract all key=value pairs from a log line where key is [a-zA-Z_][a-zA-Z0-9_]*
// and value is either a double-quoted string (strip outer quotes) or non-whitespace chars.
// Example: `level=info msg="disk full" host=web-01 retries=3`
// -> map{"level":"info", "msg":"disk full", "host":"web-01", "retries":"3"}

func ExtractKeyValues(line string) map[string]string {
	panic("TODO")
}

func main() {
	var r drill.Runner

	r.Run("G1: ReverseRunes & TruncateRunes", func(c *drill.Check) {
		c.Equal(ReverseRunes("héllo🔥"), "🔥olléh")
		c.Equal(TruncateRunes("héllo🔥!", 5), "hé...")
		c.Equal(TruncateRunes("héllo", 5), "héllo")
		c.Equal(TruncateRunes("héllo", 2), "hé")
	})

	r.Run("G2: CleanReader", func(c *drill.Check) {
		raw := "# config\n\n  host=localhost \n  # comment\nport=8080\n   \n"
		cr := NewCleanReader(strings.NewReader(raw))
		var lines []string
		for cr.Next() {
			lines = append(lines, cr.Line())
		}
		c.Equal(cr.Err(), nil)
		c.Equal(lines, []string{"host=localhost", "port=8080"})
		c.Equal(cr.Skipped(), 4)
	})

	r.Run("G3: LongestLines", func(c *drill.Check) {
		raw := "hi\nalpha\nbeta\ngamma\nlongest line\n12345\n"
		got, err := LongestLines(strings.NewReader(raw), 3)
		c.Equal(err, nil)
		c.Equal(got, []LineStat{
			{Len: 12, Text: "longest line"},
			{Len: 5, Text: "alpha"},
			{Len: 5, Text: "gamma"},
		})
	})

	r.Run("G4: SummarizeNDJSON", func(c *drill.Check) {
		ndjson := `{"user":"alice","action":"click","ms":120}
{"user":"bob","action":"click","ms":80,"error":true}
{"user":"alice","action":"view","ms":40}
`
		got, err := SummarizeNDJSON(strings.NewReader(ndjson))
		c.Equal(err, nil)
		c.Equal(got, map[string]UserStats{
			"alice": {TotalCount: 2, ErrorCount: 0, TotalMS: 160},
			"bob":   {TotalCount: 1, ErrorCount: 1, TotalMS: 80},
		})
	})

	r.Run("G5: BucketByMinute", func(c *drill.Check) {
		ts := []string{
			"2026-05-01T10:02:45Z",
			"2026-05-01T10:01:10Z",
			"2026-05-01T12:01:55+02:00", // same UTC minute as 10:01!
			"2026-05-01T10:02:01Z",
		}
		got, err := BucketByMinute(ts)
		c.Equal(err, nil)
		c.Equal(got, []MinuteBucket{
			{Minute: "2026-05-01T10:01Z", Count: 2},
			{Minute: "2026-05-01T10:02Z", Count: 2},
		})
	})

	r.Run("G6: ExtractKeyValues", func(c *drill.Check) {
		line := `level=info msg="disk full" host=web-01 retries=3`
		got := ExtractKeyValues(line)
		c.Equal(got, map[string]string{
			"level":   "info",
			"msg":     "disk full",
			"host":    "web-01",
			"retries": "3",
		})
	})

	r.Summary()
}
