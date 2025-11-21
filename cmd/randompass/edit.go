package randompass

import (
	"fmt"
	"strconv"

	"github.com/moza0507/password-generator/pkg/filemanager"
	"github.com/moza0507/password-generator/pkg/passwords"
	"github.com/moza0507/password-generator/pkg/randompass"
	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:     "edit",
	Aliases: []string{"e"},
	Short:   "Edit site password",
	Args:    cobra.ExactArgs(2),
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

		if isAllowed := passwords.IsAllowedSite(args[1]); !isAllowed {
			fmt.Println("Allowed Sites: ", passwords.AllowedSites())
			return
		}
		lenght, _ := strconv.Atoi(args[0])
		pass := randompass.RandomPassGenerator(lenght)
		listOfPass, err = passwords.EditPassword(listOfPass, args[1], pass)
		if err != nil {
			fmt.Println("Error editing the password")
			return
		}

		err = fm.WriteAll(listOfPass)
		if err != nil {
			fmt.Println("Error saving the file")
			return
		}

		fmt.Println("Password edited correctly")

	},
}

func init() {
	rootCmd.AddCommand(editCmd)
}
