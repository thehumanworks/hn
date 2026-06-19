package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/mish/tools/hn/internal/client"
	"github.com/mish/tools/hn/internal/models"
	"github.com/mish/tools/hn/internal/output"
	"github.com/mish/tools/hn/internal/search"
	"github.com/spf13/cobra"
)

type APIClient interface {
	GetAskStories() ([]int, error)
	GetBestStories() ([]int, error)
	GetItem(id int) (*models.Item, error)
	GetItems(ids []int) ([]*models.Item, error)
	GetJobStories() ([]int, error)
	GetMaxItem() (int, error)
	GetNewStories() ([]int, error)
	GetShowStories() ([]int, error)
	GetTopStories() ([]int, error)
	GetUpdates() (*models.Updates, error)
	GetUser(id string) (*models.User, error)
}

type SearchClient interface {
	Search(opts search.SearchOptions) (*search.Result, error)
}

type app struct {
	api          APIClient
	search       SearchClient
	outputFormat string
	limit        int
}

// Execute runs the root command.
func Execute() {
	if err := NewRootCommand(client.New(), search.New()).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func NewRootCommand(api APIClient, searcher SearchClient) *cobra.Command {
	if api == nil {
		api = client.New()
	}
	if searcher == nil {
		searcher = search.New()
	}

	a := &app{
		api:          api,
		search:       searcher,
		outputFormat: "json",
		limit:        30,
	}

	root := &cobra.Command{
		Use:   "hn",
		Short: "Agent-friendly CLI for the Hacker News Firebase API",
		Long: `hn is a non-interactive CLI for exploring Hacker News data.

Designed for AI agents and automation:
  - JSON output by default (machine-readable on stdout)
  - Clear subcommands mapped to HN API endpoints
  - Run 'hn skills list' to discover modular agent skills for each workflow

Quick start:
  hn top --limit 10              Front page stories with metadata
  hn show --limit 5              Latest Show HN posts
  hn search --tag show_hn --days 30   Show HN from the last month
  hn item 8863                   Fetch a story or comment by ID
  hn skills get hn-show          Load the Show HN extraction skill

Global flags apply to all subcommands.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: `  hn top --limit 10
  hn search --tag show_hn --days 30
  hn skills list
  hn skills get hn-show --output ~/.cursor/skills/hn-show/SKILL.md`,
	}

	root.PersistentFlags().StringVarP(&a.outputFormat, "format", "f", a.outputFormat, "Output format: json (default, for agents) or table (human-readable)")
	root.PersistentFlags().IntVarP(&a.limit, "limit", "n", a.limit, "Maximum number of stories to return from feed commands")
	a.addCommands(root)
	return root
}

func (a *app) addCommands(root *cobra.Command) {
	a.addFeedCommands(root)
	root.AddCommand(
		a.newItemCommand(),
		a.newMaxitemCommand(),
		a.newSearchCommand(),
		a.newUpdatesCommand(),
		a.newUserCommand(),
		a.newSkillsCommand(),
	)
}

func (a *app) getFormat(cmd *cobra.Command) (output.Format, error) {
	return output.ParseFormat(a.outputFormat)
}

func stdout(cmd *cobra.Command) io.Writer {
	return cmd.OutOrStdout()
}

func writeAPIError(cmd *cobra.Command, err error) error {
	fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
	fmt.Fprintln(cmd.ErrOrStderr(), "Hint: check network connectivity and try again with --format json")
	return err
}
