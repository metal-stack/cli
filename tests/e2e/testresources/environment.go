package testresources

import (
	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
)

var (
	Environment1 = func() *apiv2.Environment {
		return &apiv2.Environment{
			Uuid:             "e1a2b3c4-d5e6-7890-abcd-ef1234567890",
			Name:             "metal-stack-dev",
			Description:      "metal-stack development environment",
			ContactDetails:   new("ops@example.com"),
			MetalConsolePort: new(uint32(5222)),
			AfterLoginUrl:    new("https://console.example.com"),
		}
	}
)
