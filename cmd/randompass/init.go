package randompass

import (
	"fmt"

	"github.com/moza0507/password-generator/pkg/config"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:     "init",
	Aliases: []string{"i"},
	Short:   "Initialize the program and create file",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		config.CreateConfig(args[0])
		fmt.Println("Config file with the file path was created correctly")
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
