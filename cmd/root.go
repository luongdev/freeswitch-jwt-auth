package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	version = "0.1.0"
)

var rootCmd = &cobra.Command{
	Use:     "fsauth",
	Short:   "FreeSWITCH JWT Auth Service",
	Long:    "Auth Service - middleware/adapter between FreeSWITCH and authentication providers (OIDC, OAuth2, Custom API)",
	Version: version,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(configCmd)
}
