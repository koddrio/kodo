package main

import "fmt"

const docsURL = "https://koddrio.com/docs/cli/"

var typeFlag = [2]string{"--type <type>", "full, files or database (default: full)"}
var copyFlag = [2]string{"--type <type>", "what to copy: full, files or database (required)"}
var limitFlag = [2]string{"--limit <number>", "the most to list, newest first (default: 100)"}
var keySiteFlag = [2]string{"--site <site>", "work with the SSH keys of one site instead of your own"}

// What kodo <command> --help says about each of the command's flags.
var flagHelp = map[string][][2]string{
	"sites create": {
		{"--client <client>", "the client the site belongs to, by ID or name"},
		{"--region <region>", "the region to create the site in (default: lhr)"},
		{"--admin-email <email>", "email address of the WordPress administrator (default: your own)"},
		{"--template <template>", "the blueprint to apply: recommended or plain (default: recommended)"},
	},
	"clients invite": {
		{"--role <role>", "client_developer or viewer (required)"},
	},
	"users list": {
		{"--client <client>", "only a client's people, by ID or name. none lists the team"},
		{"--role <role>", "only the users with this role"},
		{"--status <status>", "only the users with this status: active, pending or expired"},
	},
	"users invite": {
		{"--role <role>", "administrator, developer, billing or collaborator (required)"},
		{"--sites <sites>", "a comma-separated list of the sites a collaborator can access"},
	},
	"users set": {
		{"--role <role>", "the new role"},
		{"--sites <sites>", "a comma-separated list of the sites a collaborator can access, replacing the list"},
	},
	"sites login": {
		{"--open", "open the link in your browser instead of printing it"},
	},
	"domains add": {
		{"--type <type>", "primary, alias or redirect (default: alias)"},
		{"--validation <method>", "how the certificate is validated: dns or http (default: dns)"},
	},
	"backups create": {
		{"--name <name>", "a name for the backup"},
	},
	"backups restore": {typeFlag},
	"backups download": {
		typeFlag,
		{"--output <file>", "the name of the file to save"},
	},
	"staging create": {
		{"--name <name>", "the staging site's name (default: Staging)"},
		{"--backup <backup>", "the ID of a ready backup to copy (default: a new backup)"},
		{"--no-environment", "don't copy the environment variables"},
		{"--secrets <names>", "a comma-separated list of the secrets to copy (default: none)"},
		{"--no-cron", "don't copy the cron jobs"},
		{"--no-keys", "don't copy the site's SSH keys"},
		{"--username <name>", "a username visitors must enter to view the staging site"},
		{"--password <password>", "the password for --username"},
		{"--branch <branch>", "a branch of the site's repository to build on the staging site"},
		{"--auto", "deploy each new commit on that branch"},
	},
	"staging pull": {
		copyFlag,
		{"--backup <backup>", "the ID of a ready backup of the production site (default: a new backup)"},
	},
	"staging push": {copyFlag},
	"cron update": {
		{"--schedule <schedule>", "the new schedule"},
		{"--command <command>", "the new command"},
	},
	"variables set": {
		{"--secret", "store the variable as a secret"},
	},
	"variables remove": {
		{"--secret", "remove a secret instead of an environment variable"},
	},
	"updates list": {
		{"--client <client>", "only a client's sites, by ID or name. none is the sites with no client"},
		{"--kind <kind>", "plugin or theme"},
		{"--name <name>", "only one plugin or theme, by its slug"},
	},
	"updates apply": {
		{"--all", "apply every available update"},
	},
	"logs": {
		{"-f, --follow", "keep printing new lines as they arrive"},
		{"--lines <number>", "the number of lines to print, up to 1000 (default: 50)"},
		{"--since <time>", "how far back to search: 15m, 1h, 2d or a timestamp (default: 1h)"},
		{"--q <text>", "only lines that contain this text"},
		{"--status <status>", "a status code, 2xx to 5xx, or a mail delivery status"},
		{"--method <method>", "a request method, for access.log"},
		{"--slower <seconds>", "only requests or queries that took at least this long"},
		{"--level <level>", "one of the log's own levels"},
	},
	"backups list": {limitFlag},
	"activity": {
		{"--site <site>", "only what was done to this site"},
		{"--client <client>", "only a client's activity, by ID or name. none is what belongs to no client"},
		{"--user <user>", "only what this user did, by ID or email address"},
		{"--kind <kind>", "users, health, system or api"},
		{"--action <action>", "only this action, such as backups.restore"},
		{"--since <time>", "how far back to go: 15m, 1h, 2d or a timestamp"},
		limitFlag,
	},
	"billing": {
		{"--month <YYYY-MM>", "the month to show (default: this month)"},
		{"--client <client>", "only a client's sites, by ID or name. none is the sites with no client"},
		{"--site <site>", "only this site"},
	},
	"ssh-keys list": {keySiteFlag},
	"ssh-keys add": {
		keySiteFlag,
		{"--name <name>", "a name for the key (default: the key's comment)"},
	},
	"ssh-keys remove": {keySiteFlag},
}

// The settings a site takes as key=value, and what each is.
var settingHelp = [][2]string{
	{"php.version", "the PHP version"},
	{"php.workers", "the number of PHP workers"},
	{"php.memory", "memory per PHP worker, in MB"},
	{"php.max_execution_time", "how long a request may run, in seconds"},
	{"php.upload_max_filesize", "the largest upload, in MB"},
	{"database.driver", "mariadb or sqlite, chosen when the site is created"},
	{"database.memory", "memory for the database, in MB"},
	{"cache.driver", "the object cache: none or redis"},
	{"cache.memory", "memory for the object cache, in MB"},
	{"storage.size", "storage, in GB. It can grow but not shrink"},
	{"backups.frequency", "hourly, daily, weekly or disabled"},
	{"backups.retention", "how long backups are kept, in days"},
	{"wordpress.updates", "auto, delayed or minor"},
}

func printPairs(pairs [][2]string) {
	width := 0
	for _, pair := range pairs {
		if len(pair[0]) > width {
			width = len(pair[0])
		}
	}
	for _, pair := range pairs {
		fmt.Printf("  %-*s  %s\n", width, pair[0], pair[1])
	}
}

func printFlags(cmd *command) {
	if flags := flagHelp[cmd.name]; len(flags) > 0 {
		fmt.Println()
		fmt.Println("Flags:")
		printPairs(flags)
	}
	if cmd.name == "sites create" || cmd.name == "sites set" {
		fmt.Println()
		fmt.Println("Settings:")
		printPairs(settingHelp)
		fmt.Println()
		fmt.Println("A value that isn't allowed is answered with the ones that are.")
		fmt.Println("The allowed values and the defaults: " + docsURL + "#settings")
	}
}
