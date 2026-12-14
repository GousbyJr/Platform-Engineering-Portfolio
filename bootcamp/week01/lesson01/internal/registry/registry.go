package registry

import (
	"errors"
	"strings"
)

// Application describes a requested application registration.
type Application struct {
	Name     string `json:"name"`
	Owner    string `json:"owner"`
	Replicas int    `json:"replicas"`
}

// Validate checks the introductory registration contract.
func Validate(app Application) error {
	if strings.TrimSpace(app.Name) == "" {
		return errors.New("application name is required")
	}
	if strings.TrimSpace(app.Owner) == "" {
		return errors.New("owner is required")
	}
	if app.Replicas < 1 || app.Replicas > 10 {
		return errors.New("replicas must be between 1 and 10")
	}
	return nil
}
