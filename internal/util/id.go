package util

import (
	"fmt"
	"strings"
)

// BuildProjectScopedID creates a composite ID for project-scoped resources.
func BuildProjectScopedID(project, name string) string {
	return project + "/" + name
}

// ParseProjectScopedID parses a composite ID into project and name.
func ParseProjectScopedID(id string) (project, name string, err error) {
	parts := strings.SplitN(id, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid ID %q: expected format <project>/<name>", id)
	}
	return parts[0], parts[1], nil
}
