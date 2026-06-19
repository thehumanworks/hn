package cmd

import (
	"fmt"
	"strconv"

	"github.com/mish/tools/hn/internal/models"
	"github.com/mish/tools/hn/internal/output"
	"github.com/spf13/cobra"
)

type itemWithKidsPayload struct {
	Item *models.Item   `json:"item"`
	Kids []*models.Item `json:"kids"`
}

type itemsPayload struct {
	Count int            `json:"count"`
	Items []*models.Item `json:"items"`
}

func (a *app) newItemCommand() *cobra.Command {
	withKids := false
	c := &cobra.Command{
		Use:   "item <id> [id...]",
		Short: "Fetch one or more HN items by numeric ID",
		Long: `Fetch items from /v0/item/<id>.json.

Items include stories, comments, jobs, polls, and poll options. Use this when you
already know an item ID from another command or from a URL like news.ycombinator.com/item?id=8863.

AI agent guidance:
  - Use after feed commands when you need full text, comment trees, or poll details.
  - For a story discussion, fetch the story first, then use kid IDs from the "kids" field.
  - Set --with-kids to also fetch direct child comments (one level only).
  - Prefer JSON output to inspect all fields including kids, parent, and text HTML.`,
		Args: cobra.MinimumNArgs(1),
		Example: `  hn item 8863
  hn item 2921983 2922097
  hn item 8863 --with-kids
  hn item 8863 --format table`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runItem(cmd, args, withKids)
		},
	}
	c.Flags().BoolVar(&withKids, "with-kids", false, "Also fetch direct child comments listed in kids (one level deep)")
	return c
}

func (a *app) runItem(cmd *cobra.Command, args []string, withKids bool) error {
	format, err := a.getFormat(cmd)
	if err != nil {
		return err
	}

	ids, err := parseItemIDs(args)
	if err != nil {
		return err
	}

	if len(ids) == 1 {
		return a.writeSingleItem(cmd, format, ids[0], withKids)
	}

	items, err := a.api.GetItems(ids)
	if err != nil {
		return writeAPIError(cmd, err)
	}
	if format == output.FormatTable {
		for _, item := range items {
			if err := output.WriteItem(stdout(cmd), format, item); err != nil {
				return err
			}
		}
		return nil
	}
	return output.WriteJSON(stdout(cmd), itemsPayload{Count: len(items), Items: items})
}

func parseItemIDs(args []string) ([]int, error) {
	ids := make([]int, 0, len(args))
	for _, arg := range args {
		id, err := strconv.Atoi(arg)
		if err != nil {
			return nil, fmt.Errorf("invalid item id %q: must be an integer", arg)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (a *app) writeSingleItem(cmd *cobra.Command, format output.Format, id int, withKids bool) error {
	item, err := a.api.GetItem(id)
	if err != nil {
		return writeAPIError(cmd, err)
	}

	if withKids && len(item.Kids) > 0 {
		kids, err := a.api.GetItems(item.Kids)
		if err != nil {
			return writeAPIError(cmd, err)
		}
		return output.WriteJSON(stdout(cmd), itemWithKidsPayload{Item: item, Kids: kids})
	}

	return output.WriteItem(stdout(cmd), format, item)
}
