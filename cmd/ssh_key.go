package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/koddrio/kodo/client"
)

var sshKeyCmd = &cobra.Command{
	Use:     "ssh-key",
	Aliases: []string{"ssh-keys"},
	Short:   "Manage SSH keys",
}

var sshKeyListCmd = &cobra.Command{
	Use:   "list",
	Short: "List SSH keys",
	RunE: func(cmd *cobra.Command, args []string) error {
		var result client.List[client.SSHKey]
		if err := api.Get("/ssh-keys/", &result); err != nil {
			return err
		}
		if len(result.Data) == 0 {
			fmt.Println(faintStyle.Sprint("No SSH keys found."))
			return nil
		}
		fmt.Printf("\n  %-30s  %s\n", boldStyle.Sprint("ID"), boldStyle.Sprint("LABEL"))
		fmt.Printf("  %s\n", faintStyle.Sprint(strings.Repeat("─", 50)))
		for _, k := range result.Data {
			fmt.Printf("  %-30s  %s\n", k.ID, faintStyle.Sprint(k.Label))
		}
		fmt.Println()
		return nil
	},
}

var sshKeyAddCmd = &cobra.Command{
	Use:   "add <public-key-or-file>",
	Short: "Add an SSH public key",
	Long:  "Add an SSH public key. Pass the key string directly or a path to a .pub file.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pubkey := args[0]
		if _, err := os.Stat(pubkey); err == nil {
			data, err := os.ReadFile(pubkey)
			if err != nil {
				return fmt.Errorf("could not read file: %w", err)
			}
			contents := strings.TrimSpace(string(data))
			if strings.Contains(contents, "PRIVATE KEY") {
				return fmt.Errorf("that looks like a private key — use the .pub file instead")
			}
			pubkey = contents
		}
		label, _ := cmd.Flags().GetString("label")
		payload := map[string]interface{}{
			"public_key": pubkey,
		}
		if label != "" {
			payload["label"] = label
		}
		var key client.SSHKey
		if err := api.Post("/ssh-keys/", payload, &key); err != nil {
			return err
		}
		printOK(fmt.Sprintf("Added: %s (%s)", key.ID, key.Label))
		fmt.Println()
		return nil
	},
}

var sshKeyRemoveCmd = &cobra.Command{
	Use:   "remove <key-id>",
	Short: "Remove an SSH key",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := api.Delete("/ssh-keys/" + args[0] + "/"); err != nil {
			return err
		}
		printOK("SSH key removed.")
		fmt.Println()
		return nil
	},
}

func init() {
	sshKeyAddCmd.Flags().String("label", "", "Label for the key")

	sshKeyCmd.AddCommand(sshKeyListCmd)
	sshKeyCmd.AddCommand(sshKeyAddCmd)
	sshKeyCmd.AddCommand(sshKeyRemoveCmd)
	rootCmd.AddCommand(sshKeyCmd)
}
