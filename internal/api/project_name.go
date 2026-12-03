package api

import (
	"errors"
	"regexp"
	"strings"
)

// A project name becomes a subdomain, so it has to be a valid DNS label.
var validNameRegex = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

const (
	invalidNameMessage = "Project name must be 1-63 lowercase letters, numbers or hyphens, and cannot start or end with a hyphen"
	takenNameMessage   = "Project name is already taken"
)

var errInvalidProjectName = errors.New(invalidNameMessage)

func normalizeProjectName(raw string) (string, error) {
	name := strings.ToLower(strings.TrimSpace(raw))
	if !validNameRegex.MatchString(name) {
		return "", errInvalidProjectName
	}
	return name, nil
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "23505")
}
