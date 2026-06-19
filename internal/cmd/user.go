package cmd

import (
	"github.com/mish/tools/hn/internal/output"
	"github.com/spf13/cobra"
)

func (a *app) newUserCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "user <username>",
		Short: "Fetch a HN user profile by username",
		Long: `Fetch a user from /v0/user/<id>.json. Usernames are case-sensitive.

Returns karma, account creation time, optional about text, and the full list of
submitted item IDs (stories, polls, and comments).

AI agent guidance:
  - Use when researching an author's history or credibility.
  - The submitted array can be large; hydrate only the IDs you need with 'hn item'.
  - Only users with public activity are available; missing users return HTTP errors.`,
		Args: cobra.ExactArgs(1),
		Example: `  hn user pg
  hn user dhouston
  hn user jl --format table`,
		RunE: a.runUser,
	}
}

func (a *app) runUser(cmd *cobra.Command, args []string) error {
	format, err := a.getFormat(cmd)
	if err != nil {
		return err
	}

	user, err := a.api.GetUser(args[0])
	if err != nil {
		return writeAPIError(cmd, err)
	}
	return output.WriteUser(stdout(cmd), format, user)
}
