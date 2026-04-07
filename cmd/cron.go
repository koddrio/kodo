package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/koddrio/kodo/client"
)

var cronCmd = &cobra.Command{
	Use:   "cron",
	Short: "Manage cron jobs",
}

var cronListCmd = &cobra.Command{
	Use:   "list <site>",
	Short: "List cron jobs for a site",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var result client.List[map[string]interface{}]
		if err := api.Get("/cron/?site="+args[0], &result); err != nil {
			return err
		}
		if len(result.Data) == 0 {
			fmt.Println(faintStyle.Sprint("No cron jobs."))
			return nil
		}
		fmt.Printf("\n  %-38s  %-20s  %s\n",
			boldStyle.Sprint("ID"), boldStyle.Sprint("SCHEDULE"), boldStyle.Sprint("COMMAND"))
		fmt.Printf("  %s\n", faintStyle.Sprint(strings.Repeat("─", 80)))
		for _, j := range result.Data {
			id, _ := j["id"].(string)
			schedule, _ := j["schedule"].(string)
			command, _ := j["command"].(string)
			fmt.Printf("  %-38s  %-20s  %s\n", faintStyle.Sprint(id), schedule, command)
		}
		fmt.Println()
		return nil
	},
}

var cronAddCmd = &cobra.Command{
	Use:   "add <site> <schedule> <command>",
	Short: "Add a cron job to a site",
	Long:  "Add a cron job to a site.\n\nExamples:\n  kodo cron add blog.koddr.io '*/5 * * * *' 'wp option get home'\n  kodo cron add blog.koddr.io daily 'wp cache flush'",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		var result struct {
			ID       string     `json:"id"`
			Schedule string     `json:"schedule"`
			Command  string     `json:"command"`
			Job      client.Job `json:"job"`
		}
		if err := api.Post("/cron/", map[string]interface{}{
			"site":     args[0],
			"schedule": args[1],
			"command":  args[2],
		}, &result); err != nil {
			return err
		}
		printOK(fmt.Sprintf("Added: %s %s", result.Schedule, result.Command))
		fmt.Printf("%s Applying...\n", faintStyle.Sprint("→"))
		if err := api.Wait(result.Job.ID, printStep); err != nil {
			printErr("Update failed: " + err.Error())
			return err
		}
		printOK("Done.")
		fmt.Println()
		return nil
	},
}

var cronRemoveCmd = &cobra.Command{
	Use:   "remove <site> <cron-id>",
	Short: "Remove a cron job",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		var job client.Job
		if err := api.Delete("/cron/"+args[1]+"/?site="+args[0], &job); err != nil {
			return err
		}
		printOK("Removed.")
		fmt.Printf("%s Applying...\n", faintStyle.Sprint("→"))
		if err := api.Wait(job.ID, printStep); err != nil {
			printErr("Update failed: " + err.Error())
			return err
		}
		printOK("Done.")
		fmt.Println()
		return nil
	},
}

func init() {
	cronCmd.AddCommand(cronListCmd)
	cronCmd.AddCommand(cronAddCmd)
	cronCmd.AddCommand(cronRemoveCmd)
	rootCmd.AddCommand(cronCmd)
}
