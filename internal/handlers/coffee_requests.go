package handlers

import "strings"

type CreateCoffeeRequest struct {
	Name string `json:"name"`
}

func (r CreateCoffeeRequest) Validate() ([]string, bool) {
	errors := []string{}

	if strings.TrimSpace(r.Name) == "" {
		errors = append(errors, "name is required")
	}

	return errors, len(errors) > 0
}
