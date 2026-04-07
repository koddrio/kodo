package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/koddrio/kodo/client"
)

var domainCmd = &cobra.Command{
	Use:   "domain",
	Short: "Manage domains",
}

// findDomain looks up a domain by name within a site's domain list.
func findDomain(site, name string) (*client.Domain, error) {
	var result client.List[client.Domain]
	if err := api.Get("/domains/?site="+site, &result); err != nil {
		return nil, err
	}
	for i, d := range result.Data {
		if d.Name == name {
			return &result.Data[i], nil
		}
	}
	return nil, fmt.Errorf("domain %s not found on site %s", name, site)
}

var domainListCmd = &cobra.Command{
	Use:   "list <site>",
	Short: "List domains for a site",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var result client.List[client.Domain]
		if err := api.Get("/domains/?site="+args[0], &result); err != nil {
			return err
		}
		if len(result.Data) == 0 {
			fmt.Println(faintStyle.Sprint("No domains found."))
			return nil
		}
		fmt.Printf("\n  %-12s  %-10s  %s\n",
			boldStyle.Sprint("STATUS"), boldStyle.Sprint("PRIMARY"), boldStyle.Sprint("NAME"))
		fmt.Printf("  %s\n", faintStyle.Sprint(strings.Repeat("─", 50)))
		for _, d := range result.Data {
			primary := ""
			if d.Primary {
				primary = greenStyle.Sprint("✓")
			}
			fmt.Printf("  %-21s  %-10s  %s\n", statusColor(d.Status), primary, d.Name)
		}
		fmt.Println()
		return nil
	},
}

var domainAddCmd = &cobra.Command{
	Use:   "add <site> <domain>",
	Short: "Add a custom domain to a site",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		site, name := args[0], args[1]
		primary, _ := cmd.Flags().GetBool("primary")

		payload := map[string]interface{}{
			"site": site,
			"name": name,
		}
		var domain client.Domain
		if err := api.Post("/domains/", payload, &domain); err != nil {
			return err
		}

		fmt.Println()
		printKV("Name", domain.Name)
		printKV("Status", statusColor(domain.Status))
		fmt.Println()

		fmt.Printf("%s Waiting for DNS and TLS verification...\n", faintStyle.Sprint("→"))
		if err := api.WaitDomain(domain.ID, func(status string) {
			printStep(status)
		}); err != nil {
			printErr("Domain verification failed: " + err.Error())
			return err
		}
		printOK("Domain is active.")

		if primary {
			fmt.Println()
			var updated client.Domain
			if err := api.Patch("/domains/"+domain.ID+"/", map[string]interface{}{"primary": true}, &updated); err != nil {
				return err
			}
			if updated.Job != nil {
				fmt.Printf("%s Setting as primary...\n", faintStyle.Sprint("→"))
				if err := api.Wait(updated.Job.ID, printStep); err != nil {
					printErr("Failed to set primary: " + err.Error())
					return err
				}
			}
			printOK("Domain set as primary.")
		}

		fmt.Println()
		return nil
	},
}

var domainPrimaryCmd = &cobra.Command{
	Use:   "set-primary <site> <domain>",
	Short: "Make a domain the primary domain for its site",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		domain, err := findDomain(args[0], args[1])
		if err != nil {
			return err
		}

		var updated client.Domain
		if err := api.Patch("/domains/"+domain.ID+"/", map[string]interface{}{"primary": true}, &updated); err != nil {
			return err
		}

		fmt.Println()
		printKV("Domain", updated.Name)
		printKV("Primary", greenStyle.Sprint("yes"))
		fmt.Println()

		if updated.Job != nil {
			fmt.Printf("%s Updating...\n", faintStyle.Sprint("→"))
			if err := api.Wait(updated.Job.ID, printStep); err != nil {
				printErr("Update failed: " + err.Error())
				return err
			}
		}
		printOK("Done.")
		fmt.Println()
		return nil
	},
}

var domainRemoveCmd = &cobra.Command{
	Use:   "remove <site> <domain>",
	Short: "Remove a custom domain from a site",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		domain, err := findDomain(args[0], args[1])
		if err != nil {
			return err
		}

		fmt.Println()
		printKV("Domain", domain.Name)
		printKV("Status", statusColor(domain.Status))
		fmt.Println()

		yes, _ := cmd.Flags().GetBool("yes")
		if !yes && !confirm("Remove this domain?") {
			fmt.Println("Aborted.")
			return nil
		}
		fmt.Println()

		if err := api.Delete("/domains/" + domain.ID + "/"); err != nil {
			return err
		}
		printOK("Domain removal queued.")
		fmt.Println()
		return nil
	},
}

func init() {
	domainAddCmd.Flags().Bool("primary", false, "Make this the primary domain")
	domainRemoveCmd.Flags().Bool("yes", false, "Skip confirmation")

	domainCmd.AddCommand(domainListCmd)
	domainCmd.AddCommand(domainAddCmd)
	domainCmd.AddCommand(domainPrimaryCmd)
	domainCmd.AddCommand(domainRemoveCmd)
	rootCmd.AddCommand(domainCmd)
}
