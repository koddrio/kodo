package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"golang.org/x/term"
	"github.com/koddrio/kodo/client"
)

type sshTarget struct {
	User string
	Host string
	Port int
}

func resolveSSHTarget(site string) (*sshTarget, error) {
	var s client.Site
	if err := api.Get("/sites/"+site+"/", &s); err != nil {
		return nil, err
	}
	host, _ := s.Config["ssh.host"].(string)
	if host == "" {
		return nil, fmt.Errorf("no SSH gateway configured for this site")
	}
	port := 22
	if p, ok := s.Config["ssh.port"].(float64); ok {
		port = int(p)
	}
	var domains client.List[client.Domain]
	if err := api.Get("/domains/?site="+s.ID, &domains); err != nil {
		return nil, err
	}
	user := ""
	for _, d := range domains.Data {
		if d.Primary {
			user = d.Name
			break
		}
	}
	if user == "" && len(domains.Data) > 0 {
		user = domains.Data[0].Name
	}
	if user == "" {
		return nil, fmt.Errorf("site has no domains")
	}
	return &sshTarget{User: user, Host: host, Port: port}, nil
}

func runSSH(cmd *cobra.Command, args []string) error {
	t, err := resolveSSHTarget(args[0])
	if err != nil {
		return err
	}
	printFlag, _ := cmd.Flags().GetBool("print")
	sshArgs := []string{"ssh"}
	if term.IsTerminal(int(os.Stdin.Fd())) {
		sshArgs = append(sshArgs, "-t")
	}
	sshArgs = append(sshArgs, "-p", fmt.Sprint(t.Port), fmt.Sprintf("%s@%s", t.User, t.Host))
	if len(args) > 1 {
		sshArgs = append(sshArgs, args[1:]...)
	}
	if printFlag {
		fmt.Println(strings.Join(sshArgs, " "))
		return nil
	}
	binary, err := exec.LookPath("ssh")
	if err != nil {
		return fmt.Errorf("ssh not found in PATH")
	}
	return syscall.Exec(binary, sshArgs, os.Environ())
}

func runWP(cmd *cobra.Command, args []string) error {
	t, err := resolveSSHTarget(args[0])
	if err != nil {
		return err
	}
	sshArgs := []string{"ssh"}
	if term.IsTerminal(int(os.Stdin.Fd())) {
		sshArgs = append(sshArgs, "-t")
	}
	sshArgs = append(sshArgs, "-p", fmt.Sprint(t.Port), fmt.Sprintf("%s@%s", t.User, t.Host), "wp")
	if len(args) > 1 {
		sshArgs = append(sshArgs, args[1:]...)
	}
	binary, err := exec.LookPath("ssh")
	if err != nil {
		return fmt.Errorf("ssh not found in PATH")
	}
	return syscall.Exec(binary, sshArgs, os.Environ())
}

func runDB(cmd *cobra.Command, args []string) error {
	t, err := resolveSSHTarget(args[0])
	if err != nil {
		return err
	}
	sshArgs := []string{"ssh"}
	if term.IsTerminal(int(os.Stdin.Fd())) {
		sshArgs = append(sshArgs, "-t")
	}
	if len(args) > 1 {
		query := strings.Join(args[1:], " ")
		sshArgs = append(sshArgs, "-p", fmt.Sprint(t.Port), fmt.Sprintf("%s@%s", t.User, t.Host), fmt.Sprintf("wp db query '%s'", query))
	} else {
		sshArgs = append(sshArgs, "-p", fmt.Sprint(t.Port), fmt.Sprintf("%s@%s", t.User, t.Host), "wp db cli")
	}
	binary, err := exec.LookPath("ssh")
	if err != nil {
		return fmt.Errorf("ssh not found in PATH")
	}
	return syscall.Exec(binary, sshArgs, os.Environ())
}

func runLogs(cmd *cobra.Command, args []string) error {
	t, err := resolveSSHTarget(args[0])
	if err != nil {
		return err
	}
	follow, _ := cmd.Flags().GetBool("follow")
	lines, _ := cmd.Flags().GetString("lines")

	logFile := "~/logs/*.log"
	if len(args) > 1 {
		logFile = "~/logs/" + args[1]
	}

	tailArgs := "tail"
	if follow {
		tailArgs += " -f"
	}
	tailArgs += " -n " + lines + " " + logFile

	sshArgs := []string{"ssh"}
	if term.IsTerminal(int(os.Stdin.Fd())) {
		sshArgs = append(sshArgs, "-t")
	}
	sshArgs = append(sshArgs, "-p", fmt.Sprint(t.Port), fmt.Sprintf("%s@%s", t.User, t.Host), tailArgs)

	binary, err := exec.LookPath("ssh")
	if err != nil {
		return fmt.Errorf("ssh not found in PATH")
	}
	return syscall.Exec(binary, sshArgs, os.Environ())
}

var sshCmd = &cobra.Command{
	Use:   "ssh <site> [command...]",
	Short: "SSH into a site",
	Long:  "SSH into a site's sandbox container.\n\nExamples:\n  kodo ssh blog.koddr.io\n  kodo ssh blog.koddr.io wp option get home\n  kodo ssh blog.koddr.io --print",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runSSH,
}

var wpCmd = &cobra.Command{
	Use:   "wp <site> [args...]",
	Short: "Run WP-CLI on a site",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runWP,
}

var dbCmd = &cobra.Command{
	Use:   "db <site> [query]",
	Short: "Open MySQL shell or run a query",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runDB,
}

var logsCmd = &cobra.Command{
	Use:   "logs <site> [file]",
	Short: "Tail site logs",
	Long:  "Tail site logs.\n\nAvailable log files: access.log, error.log, php-errors.log, cron.log\nDefaults to all logs. Use --follow (-f) to stream.",
	Args:  cobra.RangeArgs(1, 2),
	RunE:  runLogs,
}

// Aliases under `kodo site ...` so users who think in terms of sites can
// reach the same operations without context switching.

var siteSSHCmd = &cobra.Command{
	Use:   "ssh <site> [command...]",
	Short: "SSH into a site (alias for `kodo ssh`)",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runSSH,
}

var siteWPCmd = &cobra.Command{
	Use:   "wp <site> [args...]",
	Short: "Run WP-CLI on a site (alias for `kodo wp`)",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runWP,
}

var siteDBCmd = &cobra.Command{
	Use:   "db <site> [query]",
	Short: "Open MySQL shell or run a query (alias for `kodo db`)",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runDB,
}

var siteLogsCmd = &cobra.Command{
	Use:   "logs <site> [file]",
	Short: "Tail site logs (alias for `kodo logs`)",
	Args:  cobra.RangeArgs(1, 2),
	RunE:  runLogs,
}

func init() {
	sshCmd.Flags().Bool("print", false, "Print the SSH command instead of connecting")
	logsCmd.Flags().BoolP("follow", "f", false, "Follow log output")
	logsCmd.Flags().StringP("lines", "n", "50", "Number of lines to show")

	siteSSHCmd.Flags().Bool("print", false, "Print the SSH command instead of connecting")
	siteLogsCmd.Flags().BoolP("follow", "f", false, "Follow log output")
	siteLogsCmd.Flags().StringP("lines", "n", "50", "Number of lines to show")

	rootCmd.AddCommand(sshCmd)
	rootCmd.AddCommand(wpCmd)
	rootCmd.AddCommand(dbCmd)
	rootCmd.AddCommand(logsCmd)

	siteCmd.AddCommand(siteSSHCmd)
	siteCmd.AddCommand(siteWPCmd)
	siteCmd.AddCommand(siteDBCmd)
	siteCmd.AddCommand(siteLogsCmd)
}
