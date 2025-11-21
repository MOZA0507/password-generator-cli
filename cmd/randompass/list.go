package randompass

import (
	"fmt"

	"github.com/moza0507/password-generator/pkg/filemanager"
	"github.com/moza0507/password-generator/pkg/ui"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List of passwords",
	Run: func(cmd *cobra.Command, args []string) {
		fm, err := filemanager.New("passwordCli.json")
		if err != nil {
			fmt.Println("Error reading json config file")
		}

		listOfPass, err := fm.ReadFile()
		if err != nil {
			fmt.Println("There are errors on the saved passwords data")
		}

		fmt.Println("Added passwords saved in memory:")

		w := ui.NewTableWriter()
		ui.PrintTable(w, listOfPass)
		w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
