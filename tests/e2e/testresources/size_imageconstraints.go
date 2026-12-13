package testresources

import (
	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
)

var (
	SizeImageConstraint1 = func() *apiv2.SizeImageConstraint {
		return &apiv2.SizeImageConstraint{
			Size:        Size1().Id,
			Name:        new("constraint-a"),
			Description: new("first constraint"),
			ImageConstraints: []*apiv2.ImageConstraint{
				{
					Image:       "ubuntu",
					SemverMatch: ">= 24.04",
				},
			},
			Meta: &apiv2.Meta{
				Labels: &apiv2.Labels{
					Labels: map[string]string{
						"a": "b",
					},
				},
			},
		}
	}
	SizeImageConstraint2 = func() *apiv2.SizeImageConstraint {
		return &apiv2.SizeImageConstraint{
			Size:        Size2().Id,
			Name:        new("constraint-b"),
			Description: new("second constraint"),
			ImageConstraints: []*apiv2.ImageConstraint{
				{
					Image:       "debian",
					SemverMatch: ">= 12",
				},
			},
			Meta: &apiv2.Meta{},
		}
	}
)
