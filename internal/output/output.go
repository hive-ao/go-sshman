// @author Seok Kyun. Choi.
// @since 2026-09-07

// Package output renders CLI command results as human-readable tables or
// JSON. It has no dependency on any domain package.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Format identifies how command results should be rendered.
type Format string

const (
	FormatHuman Format = "human"
	FormatJSON  Format = "json"
)

// ParseFormat validates a user-supplied --output value.
func ParseFormat(s string) (Format, error) {
	switch s {
	case "", "human", "text":
		return FormatHuman, nil
	case "json":
		return FormatJSON, nil
	default:
		return "", fmt.Errorf("알 수 없는 출력 포맷: %s (human|json)", s)
	}
}

// Tabler is implemented by data that can be rendered as a table in human
// format. Data that does not implement it falls back to fmt.Fprintf("%v").
type Tabler interface {
	Header() []string
	Rows() [][]string
}

// Write renders data to w according to format.
func Write(w io.Writer, format Format, data any) error {
	if format == FormatJSON {
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return enc.Encode(data)
	}
	if t, ok := data.(Tabler); ok {
		return writeTable(w, t)
	}
	_, err := fmt.Fprintf(w, "%v\n", data)
	return err
}

func writeTable(w io.Writer, t Tabler) error {
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, strings.Join(t.Header(), "\t")); err != nil {
		return err
	}
	for _, row := range t.Rows() {
		if _, err := fmt.Fprintln(tw, strings.Join(row, "\t")); err != nil {
			return err
		}
	}
	return tw.Flush()
}
