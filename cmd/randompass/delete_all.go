package randompass

import (
	"fmt"

	"github.com/moza0507/password-generator/pkg/filemanager"
	"github.com/spf13/cobra"
)

var deleteAllCmd = &cobra.Command{
	Use:     "delete-all",
	Aliases: []string{"da"},
	Short:   "Deletes the whole txt file",
	Run: func(cmd *cobra.Command, args []string) {
		fm, err := filemanager.New("passwordCli.json")
		if err != nil {
			fmt.Println("Error reading json config file")
			return
		}

		err = fm.DeleteFile()
		if err != nil {
			fmt.Println("There was an error deleting the file")
			return
		}

		fmt.Println("File deleted")
	},
}

func init() {
	rootCmd.AddCommand(deleteAllCmd)
}
