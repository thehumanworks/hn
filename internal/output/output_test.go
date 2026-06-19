package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mish/tools/hn/internal/models"
	"github.com/mish/tools/hn/internal/search"
)

func TestParseFormat(t *testing.T) {
	tests := []struct {
		in   string
		want Format
	}{
		{"json", FormatJSON},
		{"JSON", FormatJSON},
		{"table", FormatTable},
		{"", FormatJSON},
	}
	for _, tc := range tests {
		got, err := ParseFormat(tc.in)
		if err != nil {
			t.Fatalf("ParseFormat(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("ParseFormat(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestStripHTML(t *testing.T) {
	in := "<i>Ask</i> HN: <a href=\"/x\">link</a>"
	got := stripHTML(in)
	want := "Ask HN: link"
	if got != want {
		t.Fatalf("stripHTML() = %q, want %q", got, want)
	}
}

func TestStripHTMLUnescapesEntitiesAndBlockBreaks(t *testing.T) {
	in := "<p>Tom &amp; Jerry</p><p>2 &lt; 3<br>done</p>"
	got := stripHTML(in)
	want := "Tom & Jerry\n2 < 3\ndone"
	if got != want {
		t.Fatalf("stripHTML() = %q, want %q", got, want)
	}
}

func TestWriteStoriesTableUsesProvidedWriter(t *testing.T) {
	var out bytes.Buffer
	err := WriteStories(&out, FormatTable, "top", []*models.Item{
		{ID: 1, Score: 42, Descendants: 7, By: "pg", Title: "Launch"},
	})
	if err != nil {
		t.Fatal(err)
	}

	got := out.String()
	for _, want := range []string{"top stories (1)", "Launch", "pg"} {
		if !strings.Contains(got, want) {
			t.Fatalf("table output missing %q:\n%s", want, got)
		}
	}
}

func TestWriteSearchTableUsesCanonicalHitID(t *testing.T) {
	var out bytes.Buffer
	err := WriteSearch(&out, &search.Result{
		Query: "sqlite",
		Count: 1,
		Stories: []search.Hit{
			{ObjectID: "999", Title: "SQLite on HN", Author: "hnuser"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	got := out.String()
	for _, want := range []string{"Search \"sqlite\"", "999", "SQLite on HN"} {
		if !strings.Contains(got, want) {
			t.Fatalf("search output missing %q:\n%s", want, got)
		}
	}
}
