package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/koddrio/kodo/client"
)

var backupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Manage backups",
}

var backupListCmd = &cobra.Command{
	Use:   "list <site>",
	Short: "List backups for a site",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var result client.List[client.Backup]
		if err := api.Get("/backups/?site="+args[0], &result); err != nil {
			return err
		}
		if len(result.Data) == 0 {
			fmt.Println(faintStyle.Sprint("No backups found."))
			return nil
		}
		fmt.Printf("\n  %-38s  %-12s  %-10s  %s\n",
			boldStyle.Sprint("ID"), boldStyle.Sprint("STATUS"),
			boldStyle.Sprint("SIZE"), boldStyle.Sprint("DATE"))
		fmt.Printf("  %s\n", faintStyle.Sprint(strings.Repeat("─", 80)))
		for _, b := range result.Data {
			size := ""
			if b.Bytes > 0 {
				size = formatBytes(b.Bytes)
			}
			date := b.Created
			if t, err := time.Parse(time.RFC3339Nano, b.Created); err == nil {
				date = t.Format("2006-01-02 15:04")
			}
			fmt.Printf("  %-38s  %-21s  %-10s  %s\n",
				b.ID, statusColor(b.Status), faintStyle.Sprint(size), faintStyle.Sprint(date))
		}
		fmt.Println()
		return nil
	},
}

var backupCreateCmd = &cobra.Command{
	Use:   "create <site>",
	Short: "Create a new backup",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var result struct {
			client.Backup
			Job *client.Job `json:"job"`
		}
		if err := api.Post("/backups/", map[string]interface{}{"site": args[0]}, &result); err != nil {
			return err
		}

		fmt.Println()
		printKV("Backup ID", result.ID)
		fmt.Println()

		if result.Job != nil {
			fmt.Printf("%s Creating backup...\n", faintStyle.Sprint("→"))
			if err := api.Wait(result.Job.ID, printStep); err != nil {
				printErr("Backup failed: " + err.Error())
				return err
			}
			printOK("Backup created.")
			fmt.Println()
		}
		return nil
	},
}

var backupRestoreCmd = &cobra.Command{
	Use:   "restore <site> <backup> [--type full|files|database]",
	Short: "Restore a site from a backup",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		restoreType, _ := cmd.Flags().GetString("type")
		backupID, err := resolveBackup(args[0], args[1])
		if err != nil {
			return err
		}

		var backup client.Backup
		if err := api.Get("/backups/"+backupID+"/", &backup); err != nil {
			return err
		}

		fmt.Println()
		printKV("Backup", backup.ID)
		printKV("Status", statusColor(backup.Status))
		printKV("Type", restoreType)
		fmt.Println()

		yes, _ := cmd.Flags().GetBool("yes")
		if !yes && !confirm("Restore this backup?") {
			fmt.Println("Aborted.")
			return nil
		}
		fmt.Println()

		var job client.Job
		if err := api.Post("/backups/"+backupID+"/restore/",
			map[string]interface{}{"type": restoreType}, &job); err != nil {
			return err
		}

		fmt.Printf("%s Restoring...\n", faintStyle.Sprint("→"))
		if err := api.Wait(job.ID, printStep); err != nil {
			printErr("Restore failed: " + err.Error())
			return err
		}
		printOK("Restore complete.")
		fmt.Println()
		return nil
	},
}

var backupExportCmd = &cobra.Command{
	Use:   "export <site> <backup> [--type full|files|database]",
	Short: "Export a backup as a downloadable archive",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		exportType, _ := cmd.Flags().GetString("type")
		backupID, err := resolveBackup(args[0], args[1])
		if err != nil {
			return err
		}

		var job client.Job
		if err := api.Post("/backups/"+backupID+"/export/",
			map[string]interface{}{"type": exportType}, &job); err != nil {
			return err
		}

		fmt.Printf("%s Exporting...\n", faintStyle.Sprint("→"))
		if err := api.Wait(job.ID, printStep); err != nil {
			printErr("Export failed: " + err.Error())
			return err
		}
		printOK("Export complete.")

		// Fetch job result for download URL
		var finished client.Job
		if err := api.Get("/jobs/"+job.ID+"/", &finished); err == nil {
			if url, ok := finished.Result["url"].(string); ok {
				fmt.Println()
				printKV("Download URL", cyanStyle.Sprint(url))
			}
		}
		fmt.Println()
		return nil
	},
}

// resolveBackup resolves "latest" or a backup ID for a given site.
func resolveBackup(site, ref string) (string, error) {
	if ref == "latest" {
		var result client.List[client.Backup]
		if err := api.Get("/backups/?site="+site, &result); err != nil {
			return "", err
		}
		if len(result.Data) == 0 {
			return "", fmt.Errorf("no backups found for site %s", site)
		}
		// Find most recent with usable status
		for i := len(result.Data) - 1; i >= 0; i-- {
			b := result.Data[i]
			if b.Status == "ready" {
				return b.ID, nil
			}
		}
		return "", fmt.Errorf("no ready backups found for site %s", site)
	}
	return ref, nil
}

func formatBytes(b int64) string {
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1fG", float64(b)/float64(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.0fM", float64(b)/float64(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.0fK", float64(b)/float64(1<<10))
	default:
		return fmt.Sprintf("%dB", b)
	}
}

func init() {
	backupRestoreCmd.Flags().String("type", "full", "Restore type: full, files, or database")
	backupRestoreCmd.Flags().Bool("yes", false, "Skip confirmation")
	backupExportCmd.Flags().String("type", "full", "Export type: full, files, or database")

	backupCmd.AddCommand(backupListCmd)
	backupCmd.AddCommand(backupCreateCmd)
	backupCmd.AddCommand(backupRestoreCmd)
	backupCmd.AddCommand(backupExportCmd)
	rootCmd.AddCommand(backupCmd)
}
