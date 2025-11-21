package ui

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/moza0507/password-generator/pkg/passwords"
	"github.com/moza0507/password-generator/pkg/utils"
)

func NewTableWriter() *tabwriter.Writer {
	return tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
}

func PrintTable(w *tabwriter.Writer, listOfPass []passwords.PasswordStruct) {
	fmt.Fprintln(w, "ID\tSite\tPassword\tLast Update")
	for i, pass := range listOfPass {
		daysSince := utils.DaysAgo(pass.LastUpdated)
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", i+1, pass.Site, pass.Password, daysSince)
	}
}
