package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
	"github.com/koddrio/kodo/client"
)

type config struct {
	APIURL string `yaml:"api_url"`
	Secret string `yaml:"secret"`
	Org    string `yaml:"org,omitempty"`
}

var cfg config

func configPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".kodo.yaml")
}

func loadConfig() config {
	data, err := os.ReadFile(configPath())
	if err != nil {
		return config{}
	}
	var c config
	_ = yaml.Unmarshal(data, &c)
	return c
}

func saveConfig(c config) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(configPath(), data, 0600)
}

const defaultAPIURL = "https://api.koddrio.com"

var (
	flagAPIURL string
	flagSecret string
	api        *client.Client
)

var rootCmd = &cobra.Command{
	Use:           "kodo",
	Short:         "Koddrio Cloud CLI",
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cfg = loadConfig()
		url := flagAPIURL
		if url == "" {
			url = os.Getenv("KODO_API_URL")
		}
		if url == "" {
			url = cfg.APIURL
		}
		if url == "" {
			url = defaultAPIURL
		}
		tok := flagSecret
		if tok == "" {
			tok = os.Getenv("KODO_SECRET")
		}
		if tok == "" {
			tok = cfg.Secret
		}
		if tok == "" {
			return fmt.Errorf("secret required — run: kodo auth login")
		}
		api = client.New(url, tok)
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		printErr(err.Error())
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagAPIURL, "api-url", "", "API base URL (or KODO_API_URL)")
	rootCmd.PersistentFlags().StringVar(&flagSecret, "secret", "", "API secret (or KODO_SECRET)")
}

// — Styles —

var (
	faintStyle  = color.New(color.Faint)
	boldStyle   = color.New(color.Bold)
	greenStyle  = color.New(color.FgGreen)
	redStyle    = color.New(color.FgRed)
	yellowStyle = color.New(color.FgYellow)
	cyanStyle   = color.New(color.FgCyan)
	blueStyle   = color.New(color.FgBlue)
)

// — Output —

func printKV(key, value string) {
	fmt.Printf("  %s  %s\n", faintStyle.Sprintf("%-16s", key), value)
}

func printStep(msg string) {
	fmt.Printf("  %s %s\n", blueStyle.Sprint("-"), msg)
}

func printOK(msg string) {
	fmt.Printf("%s %s\n", greenStyle.Sprint("✓"), msg)
}

func printErr(msg string) {
	fmt.Fprintf(os.Stderr, "%s %s\n", redStyle.Sprint("X"), msg)
}

func printWarn(msg string) {
	fmt.Printf("%s %s\n", yellowStyle.Sprint("!"), msg)
}

func statusColor(s string) string {
	switch s {
	case "active":
		return greenStyle.Sprint(s)
	case "pending", "pending-dns", "pending-tls", "creating":
		return yellowStyle.Sprint(s)
	case "deleting", "deleted", "timeout", "failed":
		return redStyle.Sprint(s)
	default:
		return faintStyle.Sprint(s)
	}
}
