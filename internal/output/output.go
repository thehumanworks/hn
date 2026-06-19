package output

import (
	"encoding/json"
	"fmt"
	stdhtml "html"
	"io"
	"strings"
	"time"

	"github.com/mish/tools/hn/internal/models"
	"github.com/mish/tools/hn/internal/search"
	"github.com/pterm/pterm"
	xhtml "golang.org/x/net/html"
)

const (
	storyTitleWidth  = 72
	searchTitleWidth = 60
)

// Format selects stdout encoding.
type Format string

const (
	FormatJSON  Format = "json"
	FormatTable Format = "table"
)

type storyIDsPayload struct {
	Feed  string `json:"feed"`
	Count int    `json:"count"`
	IDs   []int  `json:"ids"`
}

type storiesPayload struct {
	Feed    string                `json:"feed"`
	Count   int                   `json:"count"`
	Stories []models.StorySummary `json:"stories"`
}

type maxItemPayload struct {
	MaxItem int    `json:"maxitem"`
	Hint    string `json:"hint,omitempty"`
}

func ParseFormat(s string) (Format, error) {
	switch Format(strings.ToLower(strings.TrimSpace(s))) {
	case "json", "":
		return FormatJSON, nil
	case "table":
		return FormatTable, nil
	default:
		return "", fmt.Errorf("unknown format %q (use json or table)", s)
	}
}

func WriteJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func WriteStoryIDs(w io.Writer, format Format, feed string, ids []int) error {
	switch format {
	case FormatTable:
		fmt.Fprintln(w, pterm.NewStyle(pterm.FgCyan, pterm.Bold).Sprintf("%s story IDs (%d)", feed, len(ids)))
		for i, id := range ids {
			fmt.Fprintf(w, "%3d  %d\n", i+1, id)
		}
		return nil
	default:
		return WriteJSON(w, storyIDsPayload{Feed: feed, Count: len(ids), IDs: ids})
	}
}

func WriteStories(w io.Writer, format Format, feed string, items []*models.Item) error {
	switch format {
	case FormatTable:
		fmt.Fprintln(w, pterm.NewStyle(pterm.FgCyan, pterm.Bold).Sprintf("%s stories (%d)", feed, len(items)))
		table := newTable(w)
		data := [][]string{{"ID", "Score", "Comments", "Author", "Title"}}
		for _, item := range items {
			title := truncate(stripHTML(item.Title), storyTitleWidth)
			data = append(data, []string{
				fmt.Sprintf("%d", item.ID),
				fmt.Sprintf("%d", item.Score),
				fmt.Sprintf("%d", item.Descendants),
				item.By,
				title,
			})
		}
		return table.WithData(data).Render()
	default:
		summaries := make([]models.StorySummary, 0, len(items))
		for _, item := range items {
			summaries = append(summaries, itemToSummary(item))
		}
		return WriteJSON(w, storiesPayload{Feed: feed, Count: len(summaries), Stories: summaries})
	}
}

func WriteItem(w io.Writer, format Format, item *models.Item) error {
	switch format {
	case FormatTable:
		fmt.Fprintln(w, pterm.NewStyle(pterm.FgCyan, pterm.Bold).Sprintf("Item %d (%s)", item.ID, item.Type))
		if item.Title != "" {
			fmt.Fprintf(w, "Title:   %s\n", stripHTML(item.Title))
		}
		if item.By != "" {
			fmt.Fprintf(w, "Author:  %s\n", item.By)
		}
		if item.Score > 0 {
			fmt.Fprintf(w, "Score:   %d\n", item.Score)
		}
		if item.Descendants > 0 {
			fmt.Fprintf(w, "Comments:%d\n", item.Descendants)
		}
		if item.URL != "" {
			fmt.Fprintf(w, "URL:     %s\n", item.URL)
		}
		if item.Time > 0 {
			fmt.Fprintf(w, "Time:    %s\n", time.Unix(item.Time, 0).UTC().Format(time.RFC3339))
		}
		if len(item.Kids) > 0 {
			fmt.Fprintf(w, "Kids:    %v\n", item.Kids)
		}
		if item.Text != "" {
			fmt.Fprintln(w, "\nText:")
			fmt.Fprintln(w, stripHTML(item.Text))
		}
		return nil
	default:
		return WriteJSON(w, item)
	}
}

func WriteUser(w io.Writer, format Format, user *models.User) error {
	switch format {
	case FormatTable:
		fmt.Fprintln(w, pterm.NewStyle(pterm.FgCyan, pterm.Bold).Sprintf("User %s", user.ID))
		fmt.Fprintf(w, "Karma:     %d\n", user.Karma)
		fmt.Fprintf(w, "Created:   %s\n", time.Unix(user.Created, 0).UTC().Format(time.RFC3339))
		fmt.Fprintf(w, "Submitted: %d items\n", len(user.Submitted))
		if user.About != "" {
			fmt.Fprintln(w, "\nAbout:")
			fmt.Fprintln(w, stripHTML(user.About))
		}
		return nil
	default:
		return WriteJSON(w, user)
	}
}

func WriteSearch(w io.Writer, result *search.Result) error {
	fmt.Fprintf(w, "Search %q", result.Query)
	if result.Tag != "" {
		fmt.Fprintf(w, " tag=%s", result.Tag)
	}
	if result.Days > 0 {
		fmt.Fprintf(w, " days=%d", result.Days)
	}
	fmt.Fprintf(w, " (%d hits)\n\n", result.Count)

	table := newTable(w)
	data := [][]string{{"ID", "Pts", "Cmt", "Author", "Title"}}
	for _, hit := range result.Stories {
		title := truncate(hit.Title, searchTitleWidth)
		data = append(data, []string{
			fmt.Sprintf("%d", hit.ID()),
			fmt.Sprintf("%d", hit.Points),
			fmt.Sprintf("%d", hit.NumComments),
			hit.Author,
			title,
		})
	}
	return table.WithData(data).Render()
}

func WriteUpdates(w io.Writer, format Format, updates *models.Updates) error {
	switch format {
	case FormatTable:
		fmt.Fprintf(w, "Items:    %d\n", len(updates.Items))
		fmt.Fprintf(w, "Profiles: %d\n", len(updates.Profiles))
		if len(updates.Items) > 0 {
			fmt.Fprintf(w, "Item IDs: %v\n", updates.Items)
		}
		if len(updates.Profiles) > 0 {
			fmt.Fprintf(w, "Profiles: %v\n", updates.Profiles)
		}
		return nil
	default:
		return WriteJSON(w, updates)
	}
}

func WriteMaxItem(w io.Writer, format Format, id int) error {
	switch format {
	case FormatTable:
		fmt.Fprintf(w, "Max item: %d\n", id)
		return nil
	default:
		return WriteJSON(w, maxItemPayload{
			MaxItem: id,
			Hint:    "Walk backward from this ID or use feed commands for ranked lists",
		})
	}
}

func itemToSummary(item *models.Item) models.StorySummary {
	return models.StorySummary{
		ID:          item.ID,
		Type:        item.Type,
		Title:       stripHTML(item.Title),
		By:          item.By,
		Score:       item.Score,
		Descendants: item.Descendants,
		URL:         item.URL,
		Time:        item.Time,
	}
}

func newTable(w io.Writer) *pterm.TablePrinter {
	return pterm.DefaultTable.WithWriter(w).WithHasHeader().WithBoxed(false)
}

func truncate(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}

func stripHTML(s string) string {
	tokenizer := xhtml.NewTokenizer(strings.NewReader(s))
	var out strings.Builder

	for {
		switch tokenizer.Next() {
		case xhtml.ErrorToken:
			return strings.TrimSpace(stdhtml.UnescapeString(out.String()))
		case xhtml.TextToken:
			out.Write(tokenizer.Text())
		case xhtml.StartTagToken, xhtml.SelfClosingTagToken:
			if isBlockBreakTag(tokenizer.Token().Data) {
				out.WriteByte('\n')
			}
		}
	}
}

func isBlockBreakTag(tag string) bool {
	switch tag {
	case "br", "p", "div", "li":
		return true
	default:
		return false
	}
}
