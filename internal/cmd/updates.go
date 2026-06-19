package cmd

import (
	"github.com/mish/tools/hn/internal/output"
	"github.com/spf13/cobra"
)

func (a *app) newUpdatesCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "updates",
		Aliases: []string{"changed"},
		Short:   "Recently changed item IDs and user profiles",
		Long: `Fetch live change notifications from /v0/updates.json.

Returns two arrays: recently changed item IDs and recently changed profile usernames.
This mirrors Firebase-style change feeds for polling workflows.

AI agent guidance:
  - Use for incremental sync or monitoring ("what changed since last check?").
  - Hydrate changed IDs with 'hn item' and profiles with 'hn user'.
  - Poll periodically; there is currently no rate limit but be polite.`,
		Example: `  hn updates
  hn changed`,
		RunE: a.runUpdates,
	}
}

func (a *app) runUpdates(cmd *cobra.Command, args []string) error {
	format, err := a.getFormat(cmd)
	if err != nil {
		return err
	}

	updates, err := a.api.GetUpdates()
	if err != nil {
		return writeAPIError(cmd, err)
	}

	return output.WriteUpdates(stdout(cmd), format, updates)
}
