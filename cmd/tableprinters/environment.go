package tableprinters

import (
	"fmt"

	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
	"github.com/metal-stack/metal-lib/pkg/pointer"
)

func (t *TablePrinter) EnvironmentTable(data []*apiv2.Environment, wide bool) ([]string, [][]string, error) {
	var (
		rows   [][]string
		header = []string{"ID", "Name", "Description", "Contact Details"}
	)

	if wide {
		header = append(header, "Console Port", "After Login URL")
	}

	for _, e := range data {
		row := []string{e.Uuid, e.Name, e.Description, pointer.SafeDeref(e.ContactDetails)}

		if wide {
			consolePort := ""
			if e.MetalConsolePort != nil {
				consolePort = fmt.Sprintf("%d", *e.MetalConsolePort)
			}
			row = append(row, consolePort, pointer.SafeDeref(e.AfterLoginUrl))
		}

		rows = append(rows, row)
	}

	return header, rows, nil
}
