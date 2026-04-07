package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"golang.org/x/term"
	"github.com/koddrio/kodo/client"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Authentication commands",
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log in with email and password",
	Args:  cobra.NoArgs,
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
		api = client.New(url, "")
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Email: ")
		email, _ := reader.ReadString('\n')
		email = strings.TrimSpace(email)
		if email == "" {
			return fmt.Errorf("email is required")
		}

		fmt.Print("Password: ")
		pw, err := term.ReadPassword(int(syscall.Stdin))
		fmt.Println()
		if err != nil {
			return fmt.Errorf("could not read password")
		}
		password := string(pw)
		if password == "" {
			return fmt.Errorf("password is required")
		}

		var result struct {
			Token struct {
				ID     string `json:"id"`
				Secret string `json:"secret"`
			} `json:"token"`
			User struct {
				Email string `json:"email"`
			} `json:"user"`
		}
		if err := api.Post("/auth/login/", map[string]interface{}{
			"email":    email,
			"password": password,
		}, &result); err != nil {
			return err
		}

		cfg.Secret = result.Token.Secret
		cfg.APIURL = api.BaseURL()
		cfg.Org = ""

		// Set default org
		api = client.New(cfg.APIURL, cfg.Secret)
		var orgs client.List[client.Org]
		if err := api.Get("/orgs/", &orgs); err == nil && len(orgs.Data) > 0 {
			cfg.Org = orgs.Data[0].ID
		}

		if err := saveConfig(cfg); err != nil {
			return fmt.Errorf("could not save config: %w", err)
		}

		printOK(fmt.Sprintf("Logged in as %s", result.User.Email))
		fmt.Println()
		printKV("Token", result.Token.ID)
		if cfg.Org != "" {
			for _, o := range orgs.Data {
				if o.ID == cfg.Org {
					printKV("Org", fmt.Sprintf("%s (%s)", o.ID, o.Name))
					break
				}
			}
		}
		fmt.Println()
		return nil
	},
}

var authWhoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Show current user",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		var user struct {
			Email string `json:"email"`
		}
		if err := api.Get("/users/me/", &user); err != nil {
			return err
		}
		fmt.Println(user.Email)
		return nil
	},
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Log out and clear stored credentials",
	Args:  cobra.NoArgs,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cfg = loadConfig()
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg.Secret = ""
		if err := saveConfig(cfg); err != nil {
			return fmt.Errorf("could not save config: %w", err)
		}
		printOK("Logged out.")
		return nil
	},
}

func init() {
	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authWhoamiCmd)
	authCmd.AddCommand(authLogoutCmd)
	rootCmd.AddCommand(authCmd)
}
