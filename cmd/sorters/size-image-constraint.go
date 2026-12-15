package sorters

import (
	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
	"github.com/metal-stack/metal-lib/pkg/multisort"
	"github.com/metal-stack/metal-lib/pkg/pointer"
)

func SizeImageConstraintSorter() *multisort.Sorter[*apiv2.SizeImageConstraint] {
	return multisort.New(multisort.FieldMap[*apiv2.SizeImageConstraint]{
		"size": func(a, b *apiv2.SizeImageConstraint, descending bool) multisort.CompareResult {
			return multisort.Compare(a.Size, b.Size, descending)
		},
		"name": func(a, b *apiv2.SizeImageConstraint, descending bool) multisort.CompareResult {
			return multisort.Compare(pointer.SafeDeref(a.Name), pointer.SafeDeref(b.Name), descending)
		},
		"description": func(a, b *apiv2.SizeImageConstraint, descending bool) multisort.CompareResult {
			return multisort.Compare(pointer.SafeDeref(a.Description), pointer.SafeDeref(b.Description), descending)
		},
	}, multisort.Keys{{ID: "size"}, {ID: "name"}})
}
