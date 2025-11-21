package randompass

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "0.0.1"

var rootCmd = &cobra.Command{
	Use:     "randompass",
	Version: version,
	Short:   "randompass - a CLI to create random passwords",
	Long: `randompass is a cli app that allows you to create random passwords
	
	based on the lenght of the password that you desire`,
	Run: func(cmd *cobra.Command, args []string) {},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "There was an error, while executing the CLI '%s'", err)
		os.Exit(1)
	}
}
