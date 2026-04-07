package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
	"github.com/koddrio/kodo/client"
)

var siteCmd = &cobra.Command{
	Use:   "site",
	Short: "Manage sites",
}

var siteListCmd = &cobra.Command{
	Use:   "list",
	Short: "List sites",
	RunE: func(cmd *cobra.Command, args []string) error {
		org := cfg.Org
		path := "/sites/"
		if org != "" {
			path += "?org=" + org
		}
		var result client.List[client.Site]
		if err := api.Get(path, &result); err != nil {
			return err
		}
		if len(result.Data) == 0 {
			fmt.Println(faintStyle.Sprint("No sites found."))
			return nil
		}
		fmt.Printf("\n  %-38s  %s\n", boldStyle.Sprint("ID"), boldStyle.Sprint("STATUS"))
		fmt.Printf("  %s\n", faintStyle.Sprint(strings.Repeat("─", 55)))
		for _, s := range result.Data {
			fmt.Printf("  %-38s  %s\n", s.ID, statusColor(s.Status))
		}
		fmt.Println()
		return nil
	},
}

var siteCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new site",
	RunE: func(cmd *cobra.Command, args []string) error {
		regionFlag, _ := cmd.Flags().GetString("region")
		fromFlag, _ := cmd.Flags().GetString("from")

		org := cfg.Org
		if org == "" {
			return fmt.Errorf("no active org — run: kodo org use <name>")
		}

		payload := map[string]interface{}{
			"org":    org,
			"region": regionFlag,
		}

		if fromFlag != "" {
			blueprint, err := loadBlueprint(fromFlag)
			if err != nil {
				return fmt.Errorf("failed to load blueprint: %w", err)
			}
			fmt.Printf("%s Blueprint loaded: %v\n", faintStyle.Sprint("→"), blueprint)
			for k, v := range blueprint {
				payload[k] = v
			}
			fmt.Printf("%s Payload: %v\n", faintStyle.Sprint("→"), payload)
		}

		var site client.Site
		if err := api.Post("/sites/", payload, &site); err != nil {
			return err
		}

		fmt.Println()
		printKV("Site ID", site.ID)
		printKV("URL", cyanStyle.Sprint(site.SiteURL))
		printKV("Admin user", site.AdminUser)
		printKV("Admin password", boldStyle.Sprint(site.AdminPassword))
		fmt.Println()
		printWarn("Save the admin password — it won't be shown again.")
		fmt.Println()

		if site.Job != nil {
			fmt.Printf("%s Provisioning...\n", faintStyle.Sprint("→"))
			if err := api.Wait(site.Job.ID, printStep); err != nil {
				printErr("Provisioning failed: " + err.Error())
				return err
			}
			printOK("Site is ready.")
			fmt.Println()
		}

		return nil
	},
}

var siteSetCmd = &cobra.Command{
	Use:   "set <site> <key> <value>",
	Short: "Update a site config setting",
	Long:  "Update a site config setting.\n\nAvailable keys:\n  php.version, php.workers, php.memory,\n  php.max_execution_time, php.upload_max_filesize,\n  database.memory, cache.driver, cache.memory, storage.size",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		return patchSite(args[0], map[string]interface{}{args[1]: args[2]})
	},
}

var siteGetCmd = &cobra.Command{
	Use:   "get <site> [key]",
	Short: "Get site details, a config section, or a specific value",
	Long:  "Get site details, a config section, or a specific value.\n\nExamples:\n  kodo site get blog.koddr.io\n  kodo site get blog.koddr.io php\n  kodo site get blog.koddr.io php.workers\n  kodo site get blog.koddr.io --yaml",
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		yamlFlag, _ := cmd.Flags().GetBool("yaml")

		var site client.Site
		if err := api.Get("/sites/"+args[0]+"/", &site); err != nil {
			return err
		}

		if yamlFlag {
			cfg := site.Config
			if len(args) == 2 {
				cfg = filterConfig(cfg, args[1])
			}
			nested := unflattenConfig(cfg)
			out, err := yaml.Marshal(nested)
			if err != nil {
				return err
			}
			fmt.Print(string(out))
			return nil
		}

		if len(args) == 2 {
			key := args[1]
			// Exact match
			if val, ok := site.Config[key]; ok {
				fmt.Println(val)
				return nil
			}
			// Section prefix match
			prefix := key + "."
			found := false
			for k, v := range site.Config {
				if strings.HasPrefix(k, prefix) {
					if !found {
						fmt.Println()
						found = true
					}
					printKV(k, fmt.Sprint(v))
				}
			}
			if found {
				fmt.Println()
				return nil
			}
			return fmt.Errorf("key not found: %s", key)
		}
		fmt.Println()
		printKV("Site ID", site.ID)
		printKV("Status", statusColor(site.Status))
		fmt.Println()
		for k, v := range site.Config {
			if k == "cron" {
				continue
			}
			printKV(k, fmt.Sprint(v))
		}
		fmt.Println()
		return nil
	},
}

var siteDefaultCmd = &cobra.Command{
	Use:   "default <site> <key>",
	Short: "Reset a config setting to its default value",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		return patchSite(args[0], map[string]interface{}{args[1]: nil})
	},
}

var siteDestroyCmd = &cobra.Command{
	Use:   "destroy <site>",
	Short: "Destroy a site",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var site client.Site
		if err := api.Get("/sites/"+args[0]+"/", &site); err != nil {
			return err
		}
		if site.Status != "active" {
			return fmt.Errorf("site must be active to be destroyed (status: %s)", site.Status)
		}

		var domains client.List[client.Domain]
		if err := api.Get("/domains/?site="+site.ID, &domains); err != nil {
			return err
		}

		domainNames := make([]string, len(domains.Data))
		for i, d := range domains.Data {
			domainNames[i] = d.Name
		}

		fmt.Println()
		printKV("Site ID", site.ID)
		printKV("Status", statusColor(site.Status))
		printKV("Domains", strings.Join(domainNames, "\n                    "))
		fmt.Println()

		yes, _ := cmd.Flags().GetBool("yes")
		if !yes && !confirm("Destroy this site?") {
			fmt.Println("Aborted.")
			return nil
		}
		fmt.Println()

		var job client.Job
		if err := api.Delete("/sites/"+site.ID+"/", &job); err != nil {
			return err
		}

		fmt.Printf("%s Destroying...\n", faintStyle.Sprint("→"))
		if err := api.Wait(job.ID, printStep); err != nil {
			printErr("Destroy failed: " + err.Error())
			return err
		}
		printOK("Site destroyed.")
		fmt.Println()
		return nil
	},
}

var siteApplyCmd = &cobra.Command{
	Use:   "apply <site> -f <file>",
	Short: "Apply a YAML config file to a site",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileFlag, _ := cmd.Flags().GetString("file")
		if fileFlag == "" {
			return fmt.Errorf("flag -f / --file is required")
		}

		data, err := os.ReadFile(fileFlag)
		if err != nil {
			return err
		}
		var raw map[string]interface{}
		if err := yaml.Unmarshal(data, &raw); err != nil {
			return err
		}
		flat := flattenConfig(raw)
		if len(flat) == 0 {
			fmt.Printf("%s No config keys found in %s\n", faintStyle.Sprint("→"), fileFlag)
			return nil
		}

		return patchSite(args[0], flat)
	},
}

var siteEditCmd = &cobra.Command{
	Use:   "edit <site>",
	Short: "Edit site config in your editor",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var site client.Site
		if err := api.Get("/sites/"+args[0]+"/", &site); err != nil {
			return err
		}

		var domainList client.List[client.Domain]
		if err := api.Get("/domains/?site="+site.ID, &domainList); err != nil {
			return err
		}

		editable := editableConfig(site.Config)
		nested := unflattenConfig(editable)

		// Add domains to the YAML (only custom domains, not internal)
		var domainEntries []interface{}
		for _, d := range domainList.Data {
			if strings.HasSuffix(d.Name, ".koddrio.site") {
				continue
			}
			entry := map[string]interface{}{"name": d.Name}
			if d.Primary {
				entry["primary"] = true
			}
			domainEntries = append(domainEntries, entry)
		}
		if domainEntries != nil {
			nested["domains"] = domainEntries
		}

		original := marshalSiteYAML(nested)

		tmp, err := os.CreateTemp("", "kodo-site-*.yaml")
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name())

		if _, err := tmp.Write(original); err != nil {
			tmp.Close()
			return err
		}
		tmp.Close()

		editor := os.Getenv("EDITOR")
		if editor == "" {
			editor = "vi"
		}
		c := exec.Command(editor, tmp.Name())
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			return fmt.Errorf("editor exited with error: %w", err)
		}

		edited, err := os.ReadFile(tmp.Name())
		if err != nil {
			return err
		}
		if string(edited) == string(original) {
			fmt.Printf("%s No changes.\n", faintStyle.Sprint("→"))
			return nil
		}

		var raw map[string]interface{}
		if err := yaml.Unmarshal(edited, &raw); err != nil {
			return fmt.Errorf("invalid YAML: %w", err)
		}

		// Extract and apply domain changes before config
		if err := applyDomainChanges(site.ID, domainList.Data, raw["domains"]); err != nil {
			return err
		}
		delete(raw, "domains")

		flat := flattenConfig(raw)

		// Only send keys that actually changed
		changes := map[string]interface{}{}
		for k, v := range flat {
			if ov, ok := editable[k]; !ok || fmt.Sprint(ov) != fmt.Sprint(v) {
				changes[k] = v
			}
		}
		// Keys removed in the edit — reset to default
		for k := range editable {
			if _, ok := flat[k]; !ok {
				changes[k] = nil
			}
		}

		if len(changes) > 0 {
			if err := patchSite(site.ID, changes); err != nil {
				return err
			}
		}

		return nil
	},
}

// applyDomainChanges diffs edited domains against current and calls add/remove/set-primary.
func applyDomainChanges(siteID string, current []client.Domain, editedRaw interface{}) error {
	// Build set of current custom domains (skip internal)
	type domainInfo struct {
		id      string
		name    string
		primary bool
	}
	currentMap := map[string]domainInfo{}
	for _, d := range current {
		if strings.HasSuffix(d.Name, ".koddrio.site") {
			continue
		}
		currentMap[d.Name] = domainInfo{id: d.ID, name: d.Name, primary: d.Primary}
	}

	// Parse edited domains
	type editedDomain struct {
		name    string
		primary bool
	}
	var editedDomains []editedDomain
	if editedRaw != nil {
		entries, ok := editedRaw.([]interface{})
		if !ok {
			return fmt.Errorf("domains must be a list")
		}
		for _, entry := range entries {
			m, ok := entry.(map[string]interface{})
			if !ok {
				return fmt.Errorf("each domain entry must have a name")
			}
			name, _ := m["name"].(string)
			if name == "" {
				return fmt.Errorf("each domain entry must have a name")
			}
			primary, _ := m["primary"].(bool)
			editedDomains = append(editedDomains, editedDomain{name: name, primary: primary})
		}
	}

	editedMap := map[string]editedDomain{}
	for _, d := range editedDomains {
		editedMap[d.name] = d
	}

	// Remove domains that were deleted
	for name, info := range currentMap {
		if _, ok := editedMap[name]; !ok {
			fmt.Printf("%s Removing domain %s...\n", faintStyle.Sprint("→"), name)
			if err := api.Delete("/domains/" + info.id + "/"); err != nil {
				return err
			}
			printOK(fmt.Sprintf("Domain %s removed.", name))
		}
	}

	// Add new domains
	for _, d := range editedDomains {
		if _, ok := currentMap[d.name]; !ok {
			fmt.Printf("%s Adding domain %s...\n", faintStyle.Sprint("→"), d.name)
			var domain client.Domain
			if err := api.Post("/domains/", map[string]interface{}{
				"site": siteID,
				"name": d.name,
			}, &domain); err != nil {
				return err
			}
			if err := api.WaitDomain(domain.ID, func(status string) {
				printStep(fmt.Sprintf("%s: %s", d.name, status))
			}); err != nil {
				printErr(fmt.Sprintf("Domain %s verification failed: %s", d.name, err))
				continue
			}
			printOK(fmt.Sprintf("Domain %s active.", d.name))

			if d.primary {
				var updated client.Domain
				if err := api.Patch("/domains/"+domain.ID+"/", map[string]interface{}{"primary": true}, &updated); err != nil {
					return err
				}
				if updated.Job != nil {
					if err := api.Wait(updated.Job.ID, printStep); err != nil {
						return err
					}
				}
				printOK(fmt.Sprintf("Domain %s set as primary.", d.name))
			}
		}
	}

	// Handle primary changes on existing domains
	for _, d := range editedDomains {
		info, ok := currentMap[d.name]
		if !ok {
			continue
		}
		if d.primary && !info.primary {
			fmt.Printf("%s Setting %s as primary...\n", faintStyle.Sprint("→"), d.name)
			var updated client.Domain
			if err := api.Patch("/domains/"+info.id+"/", map[string]interface{}{"primary": true}, &updated); err != nil {
				return err
			}
			if updated.Job != nil {
				if err := api.Wait(updated.Job.ID, printStep); err != nil {
					return err
				}
			}
			printOK(fmt.Sprintf("Domain %s set as primary.", d.name))
		}
	}

	return nil
}

// patchSite sends a config PATCH and waits for any resulting jobs.
func patchSite(siteID string, config map[string]interface{}) error {
	payload := map[string]interface{}{
		"config": config,
	}
	var result struct {
		Changes map[string]interface{} `json:"changes"`
		Jobs    []client.Job           `json:"jobs"`
	}
	if err := api.Patch("/sites/"+siteID+"/", payload, &result); err != nil {
		return err
	}
	if len(result.Changes) == 0 {
		fmt.Printf("%s No changes.\n", faintStyle.Sprint("→"))
		fmt.Println()
		return nil
	}
	for k, v := range result.Changes {
		printOK(fmt.Sprintf("%s = %v", k, v))
	}
	for _, j := range result.Jobs {
		fmt.Printf("%s Applying...\n", faintStyle.Sprint("→"))
		if err := api.Wait(j.ID, printStep); err != nil {
			printErr("Update failed: " + err.Error())
			return err
		}
		printOK("Done.")
	}
	fmt.Println()
	return nil
}

// unflattenConfig converts dot-notation keys to nested maps.
// e.g. {"php.workers": 4, "php.memory": 256} → {"php": {"workers": 4, "memory": 256}}
func unflattenConfig(flat map[string]interface{}) map[string]interface{} {
	result := map[string]interface{}{}
	keys := make([]string, 0, len(flat))
	for k := range flat {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		v := flat[k]
		parts := strings.SplitN(k, ".", 2)
		if len(parts) == 1 {
			result[k] = v
			continue
		}
		group := parts[0]
		sub := parts[1]
		if existing, ok := result[group]; ok {
			if m, ok := existing.(map[string]interface{}); ok {
				m[sub] = v
			}
		} else {
			result[group] = map[string]interface{}{sub: v}
		}
	}
	return result
}

// flattenConfig converts nested maps to dot-notation keys.
// e.g. {"php": {"workers": 4}} → {"php.workers": 4}
func flattenConfig(nested map[string]interface{}) map[string]interface{} {
	flat := map[string]interface{}{}
	for k, v := range nested {
		if m, ok := v.(map[string]interface{}); ok {
			for subk, subv := range m {
				flat[k+"."+subk] = subv
			}
		} else {
			flat[k] = v
		}
	}
	return flat
}

// filterConfig returns only keys matching a section prefix or exact key.
func filterConfig(cfg map[string]interface{}, key string) map[string]interface{} {
	if _, ok := cfg[key]; ok {
		return map[string]interface{}{key: cfg[key]}
	}
	filtered := map[string]interface{}{}
	prefix := key + "."
	for k, v := range cfg {
		if strings.HasPrefix(k, prefix) {
			filtered[k] = v
		}
	}
	return filtered
}

// editableConfig returns config keys that are user-editable (excludes internal keys).
func editableConfig(cfg map[string]interface{}) map[string]interface{} {
	skip := map[string]bool{
		"site_url": true, "site_title": true, "admin_user": true,
		"admin_email": true, "backups.destination": true, "cache.salt": true,
		"purge_key": true, "ssh.host": true, "ssh.port": true,
		"database.driver": true, "storage.driver": true, "run": true,
	}
	result := map[string]interface{}{}
	for k, v := range cfg {
		if skip[k] {
			continue
		}
		if k == "cron" {
			result[k] = stripCronIDs(v)
			continue
		}
		result[k] = v
	}
	return result
}

// stripCronIDs removes internal id fields from cron entries for display/editing.
func stripCronIDs(v interface{}) interface{} {
	entries, ok := v.([]interface{})
	if !ok {
		return v
	}
	cleaned := make([]interface{}, 0, len(entries))
	for _, entry := range entries {
		if m, ok := entry.(map[string]interface{}); ok {
			c := map[string]interface{}{}
			for k, v := range m {
				if k != "id" {
					c[k] = v
				}
			}
			cleaned = append(cleaned, c)
		} else {
			cleaned = append(cleaned, entry)
		}
	}
	return cleaned
}

// marshalSiteYAML produces ordered YAML with 2-space indent and blank lines between sections.
// Section order follows kodo.md: php, environment, storage, database, cache, domains, cron, backups.
func marshalSiteYAML(nested map[string]interface{}) []byte {
	sectionOrder := []string{
		"php", "environment", "storage", "database",
		"cache", "domains", "cron", "backups",
	}
	ordered := make([]string, 0, len(nested))
	seen := map[string]bool{}
	for _, s := range sectionOrder {
		if _, ok := nested[s]; ok {
			ordered = append(ordered, s)
			seen[s] = true
		}
	}
	// Append any remaining keys not in the predefined order
	extras := []string{}
	for k := range nested {
		if !seen[k] {
			extras = append(extras, k)
		}
	}
	sort.Strings(extras)
	ordered = append(ordered, extras...)

	var buf strings.Builder
	for i, key := range ordered {
		if i > 0 {
			buf.WriteString("\n")
		}
		v := nested[key]
		node := &yaml.Node{}
		node.Encode(v)

		doc := &yaml.Node{
			Kind: yaml.MappingNode,
			Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Value: key},
				node,
			},
		}
		enc := yaml.NewEncoder(&buf)
		enc.SetIndent(2)
		enc.Encode(doc)
		enc.Close()
	}
	return []byte(buf.String())
}

// loadBlueprint reads a YAML blueprint file and returns the payload fields
// (config with flattened dot-notation keys, and run as a list of commands).
func loadBlueprint(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	config := map[string]interface{}{}
	result := map[string]interface{}{}
	for k, v := range raw {
		switch k {
		case "run":
			result["run"] = v
		default:
			// Nested config: flatten to dot-notation
			if m, ok := v.(map[string]interface{}); ok {
				for subk, subv := range m {
					config[k+"."+subk] = subv
				}
			} else {
				config[k] = v
			}
		}
	}
	if len(config) > 0 {
		result["config"] = config
	}
	return result, nil
}

func init() {
	siteCreateCmd.Flags().String("region", "dca", "Region")
	siteCreateCmd.Flags().String("from", "", "Path to a blueprint YAML file")
	siteGetCmd.Flags().Bool("yaml", false, "Output as YAML")
	siteApplyCmd.Flags().StringP("file", "f", "", "Path to a YAML config file")
	siteDestroyCmd.Flags().Bool("yes", false, "Skip confirmation")

	siteCmd.AddCommand(siteListCmd)
	siteCmd.AddCommand(siteCreateCmd)
	siteCmd.AddCommand(siteGetCmd)
	siteCmd.AddCommand(siteSetCmd)
	siteCmd.AddCommand(siteDefaultCmd)
	siteCmd.AddCommand(siteApplyCmd)
	siteCmd.AddCommand(siteEditCmd)
	siteCmd.AddCommand(siteDestroyCmd)
	rootCmd.AddCommand(siteCmd)
}
