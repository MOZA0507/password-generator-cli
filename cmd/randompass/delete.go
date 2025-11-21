package randompass

import (
	"fmt"

	"github.com/moza0507/password-generator/pkg/filemanager"
	"github.com/moza0507/password-generator/pkg/passwords"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:     "delete",
	Aliases: []string{"d"},
	Short:   "Delete site password",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		fm, err := filemanager.New("passwordCli.json")
		if err != nil {
			fmt.Println("Error reading json config file")
			return
		}

		listOfPass, err := fm.ReadFile()
		if err != nil {
			fmt.Println("There are errors on the saved passwords data")
			return
		}

		if isAllowed := passwords.IsAllowedSite(args[0]); !isAllowed {
			fmt.Println("Allowed Sites: ", passwords.AllowedSites())
			return
		}

		listOfPass, err = passwords.DeletePassword(listOfPass, args[0])
		if err != nil {
			fmt.Println("Error trying to delete the password")
			return
		}

		err = fm.WriteAll(listOfPass)
		if err != nil {
			fmt.Println("Error trying to write file")
		}

		fmt.Println("password deleted correctly")
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
