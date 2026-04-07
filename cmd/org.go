package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/koddrio/kodo/client"
)

var orgCmd = &cobra.Command{
	Use:   "org",
	Short: "Manage organizations",
}

var orgListCmd = &cobra.Command{
	Use:   "list",
	Short: "List organizations",
	RunE: func(cmd *cobra.Command, args []string) error {
		var result client.List[client.Org]
		if err := api.Get("/orgs/", &result); err != nil {
			return err
		}
		if len(result.Data) == 0 {
			fmt.Println(faintStyle.Sprint("No organizations found."))
			return nil
		}
		fmt.Printf("\n  %-38s  %s\n", boldStyle.Sprint("ID"), boldStyle.Sprint("NAME"))
		fmt.Printf("  %s\n", faintStyle.Sprint(strings.Repeat("─", 50)))
		for _, o := range result.Data {
			current := ""
			if o.ID == cfg.Org || o.Name == cfg.Org {
				current = greenStyle.Sprint(" ✓")
			}
			fmt.Printf("  %-38s  %s%s\n", o.ID, o.Name, current)
		}
		fmt.Println()
		return nil
	},
}

var orgUseCmd = &cobra.Command{
	Use:   "use <name-or-id>",
	Short: "Set the active organization",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var result client.List[client.Org]
		if err := api.Get("/orgs/", &result); err != nil {
			return err
		}
		var found *client.Org
		for i, o := range result.Data {
			if o.ID == args[0] || o.Name == args[0] {
				found = &result.Data[i]
				break
			}
		}
		if found == nil {
			return fmt.Errorf("org not found: %s", args[0])
		}
		cfg.Org = found.ID
		if err := saveConfig(cfg); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}
		printOK(fmt.Sprintf("Using org %s", boldStyle.Sprint(found.Name)))
		return nil
	},
}

func init() {
	orgCmd.AddCommand(orgListCmd)
	orgCmd.AddCommand(orgUseCmd)
	rootCmd.AddCommand(orgCmd)
}
