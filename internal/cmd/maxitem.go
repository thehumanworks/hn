package cmd

import (
	"github.com/mish/tools/hn/internal/output"
	"github.com/spf13/cobra"
)

func (a *app) newMaxitemCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "maxitem",
		Aliases: []string{"max"},
		Short:   "Return the current largest item ID on HN",
		Long: `Fetch the current max item ID from /v0/maxitem.json.

The HN API has no "list all items" endpoint; new content is discovered by walking
backward from maxitem or by using feed endpoints.

AI agent guidance:
  - Use to detect new activity or iterate backward for custom discovery.
  - Compare with a previously stored maxitem to find newly created items.`,
		Example: `  hn maxitem
  hn max`,
		RunE: a.runMaxitem,
	}
}

func (a *app) runMaxitem(cmd *cobra.Command, args []string) error {
	format, err := a.getFormat(cmd)
	if err != nil {
		return err
	}

	maxID, err := a.api.GetMaxItem()
	if err != nil {
		return writeAPIError(cmd, err)
	}

	return output.WriteMaxItem(stdout(cmd), format, maxID)
}
