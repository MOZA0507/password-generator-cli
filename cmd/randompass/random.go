package randompass

import (
	"fmt"
	"strconv"

	"github.com/moza0507/password-generator/pkg/filemanager"
	"github.com/moza0507/password-generator/pkg/passwords"
	"github.com/moza0507/password-generator/pkg/randompass"
	"github.com/spf13/cobra"
)

var savePass bool
var randompassCmd = &cobra.Command{
	Use:     "random",
	Aliases: []string{"rand"},
	Short:   "random password",
	Args:    cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		lenght, _ := strconv.Atoi(args[0])
		pass := randompass.RandomPassGenerator(lenght)
		site := args[1]
		isAllowedSite := passwords.IsAllowedSite(site)
		if !isAllowedSite {
			fmt.Println("Allowed Sites: ", passwords.AllowedSites())
		} else {

			dataForTxt := passwords.NewPassStruct(args[1], pass)
			fmt.Printf("Your generated password %s\n", pass)
			if savePass {
				fm, err := filemanager.New("passwordCli.json")
				if err != nil {
					fmt.Println("passwordCli.json was not found")
					return
				}
				fm.WriteFile(*dataForTxt)
				fmt.Println("Password saved!")
			}
		}
	},
}

func init() {
	randompassCmd.Flags().BoolVarP(&savePass, "save", "s", false, "Save password generated")
	rootCmd.AddCommand(randompassCmd)
}
