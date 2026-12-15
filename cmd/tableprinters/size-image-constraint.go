package tableprinters

import (
	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
	"github.com/metal-stack/metal-lib/pkg/pointer"
)

func (t *TablePrinter) SizeImageConstraintTable(data []*apiv2.SizeImageConstraint, wide bool) ([]string, [][]string, error) {
	var (
		header = []string{"ID", "Name", "Description", "Image", "Constraint"}
		rows   [][]string
	)

	for _, size := range data {
		for _, c := range size.ImageConstraints {
			rows = append(rows, []string{size.Size, pointer.SafeDeref(size.Name), pointer.SafeDeref(size.Description), c.Image, c.SemverMatch})
		}
	}

	return header, rows, nil
}
