package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mish/tools/hn/internal/output"
	"github.com/mish/tools/hn/internal/skill"
	"github.com/spf13/cobra"
)

type skillsListPayload struct {
	Count  int          `json:"count"`
	Skills []skill.Meta `json:"skills"`
}

func (a *app) newSkillsCommand() *cobra.Command {
	outputPath := ""
	skillsCmd := &cobra.Command{
		Use:   "skills",
		Short: "List and fetch modular agent skills for HN exploration workflows",
		Long: `Modular agent skills document how to extract and filter Hacker News entries.

Each skill covers one workflow (feeds, Show HN extraction, search, filtering, discussion).
Load the index first, then pull focused skills for the task at hand.

AI agent guidance:
  - Run 'hn skills list' to see available modules
  - Run 'hn skills get hn-show' when user wants Show HN / product launches
  - Run 'hn skills get hn-search' when user specifies a date range beyond current feeds
  - Run 'hn skills get hn-filter' when ranking or topic-filtering results
  - Chain skills: feeds → search → filter → discuss`,
		Example: `  hn skills list
  hn skills get hackernews-cli
  hn skills get hn-show --output ~/.cursor/skills/hn-show/SKILL.md`,
	}

	skillsListCmd := &cobra.Command{
		Use:   "list",
		Short: "List all embedded agent skills (name and summary)",
		Long: `Print every embedded skill module with its name and first-line summary.

AI agent guidance:
  - Start here to discover which skill matches the user's HN exploration task
  - Load hackernews-cli for the index, then pull focused skills as needed`,
		Example: `  hn skills list
  hn skills list --format table`,
		RunE: a.runSkillsList,
	}

	skillsGetCmd := &cobra.Command{
		Use:   "get <name>",
		Short: "Print one agent skill by name (e.g. hn-show)",
		Long: `Fetch a single embedded SKILL.md module by name.

Names match the skill id: hackernews-cli, hn-feeds, hn-show, hn-search, hn-filter, hn-discuss.

AI agent guidance:
  - Load hn-show before curating Show HN / product lists
  - Load hn-search + hn-filter for "last month" or topic-specific picks
  - Write to your skills directory with --output for persistent agent context`,
		Args: cobra.ExactArgs(1),
		Example: `  hn skills get hn-show
  hn skills get hn-filter --output ~/.cursor/skills/hn-filter/SKILL.md`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSkillsGet(cmd, args, outputPath)
		},
	}

	skillsGetCmd.Flags().StringVarP(&outputPath, "output", "o", "", "Write skill to file instead of stdout")
	skillsCmd.AddCommand(skillsListCmd, skillsGetCmd)
	return skillsCmd
}

func (a *app) runSkillsList(cmd *cobra.Command, args []string) error {
	metas, err := skill.List()
	if err != nil {
		return err
	}

	format, err := a.getFormat(cmd)
	if err != nil {
		return err
	}

	switch format {
	case output.FormatTable:
		for _, m := range metas {
			fmt.Fprintf(stdout(cmd), "%-16s  %s\n", m.Name, m.Summary)
		}
		return nil
	default:
		return output.WriteJSON(stdout(cmd), skillsListPayload{Count: len(metas), Skills: metas})
	}
}

func runSkillsGet(cmd *cobra.Command, args []string, outputPath string) error {
	data, err := skill.Get(args[0])
	if err != nil {
		return err
	}

	if outputPath == "" {
		_, err = cmd.OutOrStdout().Write(data)
		return err
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("create skill directory: %w", err)
	}
	if err := os.WriteFile(outputPath, data, 0o644); err != nil {
		return fmt.Errorf("write skill file: %w", err)
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "Wrote skill %q to %s\n", args[0], outputPath)
	return nil
}
