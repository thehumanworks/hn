package cmd

import (
	hnclient "github.com/mish/tools/hn/internal/client"
	"github.com/mish/tools/hn/internal/output"
	"github.com/spf13/cobra"
)

type feedSpec struct {
	name    string
	fetch   func(APIClient) ([]int, error)
	aliases []string
	short   string
	long    string
	example string
}

var feeds = []feedSpec{
	{
		name:    "top",
		fetch:   func(api APIClient) ([]int, error) { return api.GetTopStories() },
		aliases: []string{"topstories", "front"},
		short:   "Front page / top stories (up to 500 IDs available)",
		long: `Fetch ranked front-page stories from /v0/topstories.json.

Includes regular stories and jobs that have reached the front page.

AI agent guidance:
  - Default choice for "what's popular on HN right now?"
  - Use --limit to cap hydrated results (default 30).
  - Use --ids-only for a fast ID list before selective hydration with 'hn item'.`,
		example: `  hn top --limit 10
  hn top --ids-only
  hn top --limit 5 --format table`,
	},
	{
		name:    "new",
		fetch:   func(api APIClient) ([]int, error) { return api.GetNewStories() },
		aliases: []string{"newstories"},
		short:   "Newest stories in submission order",
		long: `Fetch the newest stories from /v0/newstories.json.

Chronological stream of recent submissions, not ranked by score.

AI agent guidance:
  - Use for breaking submissions or very fresh content.
  - Pair with 'hn maxitem' when walking backward from the latest ID.`,
		example: `  hn new --limit 20
  hn new --ids-only --limit 50`,
	},
	{
		name:    "best",
		fetch:   func(api APIClient) ([]int, error) { return api.GetBestStories() },
		aliases: []string{"beststories"},
		short:   "Best stories (HN best-of feed)",
		long: `Fetch best stories from /v0/beststories.json.

Higher-signal stories selected for the "Best" list.

AI agent guidance:
  - Use when the user wants quality over recency.
  - Good for research summaries and trend spotting.`,
		example: `  hn best --limit 15`,
	},
	{
		name:    "ask",
		fetch:   func(api APIClient) ([]int, error) { return api.GetAskStories() },
		aliases: []string{"askstories", "ask-hn"},
		short:   "Latest Ask HN questions (up to 200)",
		long: `Fetch Ask HN threads from /v0/askstories.json.

Ask HN posts are stories whose titles typically start with "Ask HN:".

AI agent guidance:
  - Use when the user asks a question, wants community advice, or mentions "Ask HN".
  - Hydrate with 'hn item' to read the question body in the text field.`,
		example: `  hn ask --limit 10
  hn ask --format table`,
	},
	{
		name:    "show",
		fetch:   func(api APIClient) ([]int, error) { return api.GetShowStories() },
		aliases: []string{"showstories", "show-hn"},
		short:   "Latest Show HN project launches (up to 200)",
		long: `Fetch Show HN posts from /v0/showstories.json.

Show HN posts are product/project launches, usually titled "Show HN: ...".

AI agent guidance:
  - Use when the user wants new products, demos, startups, or side projects.
  - URLs in hydrated items often point to live projects.`,
		example: `  hn show --limit 10
  hn show --ids-only`,
	},
	{
		name:    "jobs",
		fetch:   func(api APIClient) ([]int, error) { return api.GetJobStories() },
		aliases: []string{"jobstories", "job"},
		short:   "Latest job postings (up to 200)",
		long: `Fetch job posts from /v0/jobstories.json.

Monthly "Who is hiring?" threads and standalone job posts appear here.

AI agent guidance:
  - Use when the user asks about jobs, hiring, or careers on HN.
  - Job bodies are HTML in the text field; titles name the role/company.`,
		example: `  hn jobs --limit 10
  hn jobs --format table`,
	},
}

func (a *app) addFeedCommands(root *cobra.Command) {
	for _, spec := range feeds {
		root.AddCommand(a.newFeedCommand(spec))
	}
}

func (a *app) newFeedCommand(spec feedSpec) *cobra.Command {
	idsOnly := false
	c := &cobra.Command{
		Use:     spec.name,
		Aliases: spec.aliases,
		Short:   spec.short,
		Long:    spec.long,
		Example: spec.example,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runFeed(cmd, spec, idsOnly)
		},
	}

	c.Flags().BoolVar(&idsOnly, "ids-only", false, "Return only story IDs (single API call, no hydration)")
	return c
}

func (a *app) runFeed(cmd *cobra.Command, spec feedSpec, idsOnly bool) error {
	format, err := a.getFormat(cmd)
	if err != nil {
		return err
	}

	ids, err := spec.fetch(a.api)
	if err != nil {
		return writeAPIError(cmd, err)
	}

	ids = hnclient.LimitIDs(ids, a.limit)

	if idsOnly {
		return output.WriteStoryIDs(stdout(cmd), format, spec.name, ids)
	}

	items, err := a.api.GetItems(ids)
	if err != nil {
		return writeAPIError(cmd, err)
	}

	return output.WriteStories(stdout(cmd), format, spec.name, items)
}
