// kodo is the command line for Koddrio Cloud.
package main

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"
)

var version = "dev"

// buildVersion is the version a release was built with, or the one go install
// fetched, or "dev" for a build from a working copy.
func buildVersion() string {
	if version != "dev" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return version
}

// A command as the user types it, and what runs it.
type command struct {
	name   string
	usage  string
	bools  []string
	values []string
	run    func(c *ctx) error
}

// Flags every command takes.
var globalBools = []string{"json", "yes", "no-wait", "help"}

var commands = []command{
	{"login", "", nil, nil, login},
	{"logout", "", nil, nil, logout},
	{"whoami", "", nil, nil, whoami},

	{"clients list", "", nil, nil, clientsList},
	{"clients add", "<name>", nil, nil, clientsAdd},
	{"clients show", "<client>", nil, nil, clientsShow},
	{"clients rename", "<client> <name>", nil, nil, clientsRename},
	{"clients delete", "<client>", nil, nil, clientsDelete},
	{"clients invite", "<client> <email> --role <role>", nil, []string{"role"}, clientsInvite},

	{"users list", "", nil, []string{"client", "role", "status"}, usersList},
	{"users show", "<user>", nil, nil, usersShow},
	{"users invite", "<email> --role <role>", nil, []string{"role", "sites"}, usersInvite},
	{"users set", "<user>", nil, []string{"role", "sites"}, usersSet},
	{"users resend", "<user>", nil, nil, usersResend},
	{"users delete", "<user>", nil, nil, usersDelete},

	{"sites list", "", nil, nil, sitesList},
	{"sites create", "<name> [key=value ...]", nil, []string{"client", "region", "admin-email", "template"}, sitesCreate},
	{"sites show", "<site>", nil, nil, sitesShow},
	{"sites rename", "<site> <name>", nil, nil, sitesRename},
	{"sites move", "<site> <client|none>", nil, nil, sitesMove},
	{"sites set", "<site> key=value ...", nil, nil, sitesSet},
	{"sites delete", "<site>", nil, nil, sitesDelete},
	{"sites suspend", "<site>", nil, nil, sitesSuspend},
	{"sites unsuspend", "<site>", nil, nil, sitesUnsuspend},
	{"sites login", "<site>", []string{"open"}, nil, sitesLogin},

	{"domains list", "<site>", nil, nil, domainsList},
	{"domains add", "<site> <domain>", nil, []string{"type", "validation"}, domainsAdd},
	{"domains show", "<site> <domain>", nil, nil, domainsShow},
	{"domains set-type", "<site> <domain> <primary|alias|redirect>", nil, nil, domainsSetType},
	{"domains remove", "<site> <domain>", nil, nil, domainsRemove},

	{"backups list", "<site>", nil, []string{"limit"}, backupsList},
	{"backups create", "<site>", nil, []string{"name"}, backupsCreate},
	{"backups show", "<site> <backup>", nil, nil, backupsShow},
	{"backups restore", "<site> <backup>", nil, []string{"type"}, backupsRestore},
	{"backups download", "<site> <backup>", nil, []string{"type", "output"}, backupsDownload},

	{"staging create", "<site>", []string{"auto", "no-environment", "no-cron", "no-keys"}, []string{"name", "backup", "secrets", "username", "password", "branch"}, stagingCreate},
	{"staging pull", "<staging site>", nil, []string{"type", "backup"}, stagingPull},
	{"staging push", "<staging site>", nil, []string{"type"}, stagingPush},

	{"cron list", "<site>", nil, nil, cronList},
	{"cron add", "<site> <schedule> <command>", nil, nil, cronAdd},
	{"cron update", "<site> <cron>", nil, []string{"schedule", "command"}, cronUpdate},
	{"cron remove", "<site> <cron>", nil, nil, cronRemove},

	{"variables list", "<site>", nil, nil, variablesList},
	{"variables set", "<site> <name> <value>", []string{"secret"}, nil, variablesSet},
	{"variables remove", "<site> <name>", []string{"secret"}, nil, variablesRemove},

	{"deploys list", "<site>", nil, nil, deploysList},
	{"deploys check", "<site>", nil, nil, deploysCheck},
	{"deploys show", "<site> <build>", nil, nil, deploysShow},
	{"deploys deploy", "<site> <build>", nil, nil, deploysDeploy},
	{"deploys rebuild", "<site> <build>", nil, nil, deploysRebuild},

	{"updates list", "[site]", nil, []string{"client", "kind", "name"}, updatesList},
	{"updates apply", "<site> [id ...]", []string{"all"}, nil, updatesApply},

	{"cache purge", "<site>", nil, nil, cachePurge},
	{"health", "<site>", nil, nil, healthShow},
	{"activity", "", nil, []string{"site", "client", "user", "kind", "action", "since", "limit"}, activityList},
	{"billing", "", nil, []string{"month", "client", "site"}, billingShow},
	{"logs", "<site> <log>", []string{"follow"}, []string{"lines", "since", "q", "status", "method", "slower", "level"}, logsRead},

	{"ssh-keys list", "", nil, []string{"site"}, sshKeysList},
	{"ssh-keys add", "<public key or file>", nil, []string{"site", "name"}, sshKeysAdd},
	{"ssh-keys remove", "<key>", nil, []string{"site"}, sshKeysRemove},

	{"ssh", "[-i <key file>] <site> [command ...]", nil, nil, nil},
	{"wp", "[-i <key file>] <site> [arguments ...]", nil, nil, nil},
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		usage()
		return 0
	}
	if args[0] == "version" || args[0] == "--version" {
		fmt.Println("kodo " + buildVersion())
		return 0
	}
	// These hand everything after the site to the remote shell, flags included.
	if args[0] == "ssh" || args[0] == "wp" {
		return shell(args[0], args[1:])
	}

	found, rest := find(args)
	if found == nil {
		fmt.Fprintf(os.Stderr, "kodo: no such command: %s\nRun kodo help for the list.\n", strings.Join(args, " "))
		return 2
	}
	c, err := parse(rest, append(globalBools, found.bools...), found.values)
	if err != nil {
		fmt.Fprintf(os.Stderr, "kodo: %s\nUsage: kodo %s %s\n", err, found.name, found.usage)
		return 2
	}
	if c.has("help") {
		fmt.Printf("Usage: kodo %s %s\n", found.name, found.usage)
		printFlags(found)
		return 0
	}
	c.usage = "kodo " + found.name + " " + found.usage
	asJSON = c.has("json")

	if found.name != "login" && found.name != "logout" {
		key, err := loadKey()
		if err != nil {
			fmt.Fprintf(os.Stderr, "kodo: %s\n", err)
			return 1
		}
		if key == "" {
			fmt.Fprintln(os.Stderr, "kodo: not signed in. Run kodo login, or set KODDRIO_API_KEY.")
			return 1
		}
		c.api = newClient(key)
	}

	err = found.run(c)
	if err == nil {
		return 0
	}
	if _, wrong := err.(usageError); wrong {
		fmt.Fprintf(os.Stderr, "kodo: %s\nUsage: %s\n", err, c.usage)
		return 2
	}
	fmt.Fprintf(os.Stderr, "kodo: %s\n", err)
	return 1
}

// find matches the longest command name the arguments start with.
func find(args []string) (*command, []string) {
	if len(args) >= 2 {
		two := args[0] + " " + args[1]
		for i := range commands {
			if commands[i].name == two {
				return &commands[i], args[2:]
			}
		}
	}
	for i := range commands {
		if commands[i].name == args[0] {
			return &commands[i], args[1:]
		}
	}
	return nil, nil
}

func usage() {
	fmt.Println("kodo is the command line for Koddrio Cloud.")
	fmt.Println()
	fmt.Println("Usage: kodo <command> [arguments]")
	fmt.Println()
	group := ""
	for _, cmd := range commands {
		first := strings.SplitN(cmd.name, " ", 2)[0]
		if first != group && group != "" && (strings.Contains(cmd.name, " ") || first == "health") {
			fmt.Println()
		}
		group = first
		fmt.Println("  kodo " + strings.TrimSpace(cmd.name+" "+cmd.usage))
	}
	fmt.Println()
	fmt.Println("A site is its ID or any of its domains.")
	fmt.Println()
	fmt.Println("Flags for every command:")
	fmt.Println("  --json      print the API's response")
	fmt.Println("  --yes, -y   do not ask before deleting or overwriting")
	fmt.Println("  --no-wait   return as soon as the work has started")
	fmt.Println()
	fmt.Println("kodo <command> --help lists a command's own flags.")
}
