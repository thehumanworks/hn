package cmd

import (
	"strings"

	"github.com/mish/tools/hn/internal/output"
	"github.com/mish/tools/hn/internal/search"
	"github.com/spf13/cobra"
)

type searchFlags struct {
	tag       string
	days      int
	page      int
	minPoints int
}

func (a *app) newSearchCommand() *cobra.Command {
	flags := searchFlags{days: 30}
	c := &cobra.Command{
		Use:   "search [query]",
		Short: "Search HN history by topic and date range (Algolia)",
		Long: `Search Hacker News via the Algolia mirror. Supports date ranges beyond Firebase feed windows.

Use when the user asks for "last week", "last month", or topic queries that current
feeds do not cover. Pair with 'hn skills get hn-search' and 'hn skills get hn-filter'.

AI agent guidance:
  - Feeds (hn show, hn top) only cover recent ranked IDs (~days)
  - Use --days 30 for one-month windows
  - Use --tag show_hn to extract Show HN launches only
  - Run multiple queries with different keywords, then dedupe and filter results
  - Hydrate finalists with 'hn item' for full bodies and comment trees`,
		Example: `  hn search postgres --days 30
  hn search --tag show_hn --days 30 --limit 100
  hn search "launch hn" --days 14 --min-points 20
  hn search "open source" --tag show_hn --days 30`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runSearch(cmd, args, flags)
		},
	}
	c.Flags().StringVarP(&flags.tag, "tag", "t", "", "Algolia tag filter: story, show_hn, ask_hn, comment, poll, job")
	c.Flags().IntVarP(&flags.days, "days", "d", flags.days, "Lookback window in days (0 = no date filter)")
	c.Flags().IntVarP(&flags.page, "page", "p", 0, "Result page (0-based)")
	c.Flags().IntVar(&flags.minPoints, "min-points", 0, "Minimum upvote count")
	return c
}

func (a *app) runSearch(cmd *cobra.Command, args []string, flags searchFlags) error {
	result, err := a.search.Search(search.SearchOptions{
		Query:     strings.Join(args, " "),
		Tag:       flags.tag,
		Days:      flags.days,
		Limit:     a.limit,
		Page:      flags.page,
		MinPoints: flags.minPoints,
	})
	if err != nil {
		return writeAPIError(cmd, err)
	}

	format, err := a.getFormat(cmd)
	if err != nil {
		return err
	}

	if format == output.FormatTable {
		return output.WriteSearch(stdout(cmd), result)
	}
	return output.WriteJSON(stdout(cmd), result)
}
