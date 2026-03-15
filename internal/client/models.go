package client

import "fmt"

import "encoding/json"

// CommonResource is the envelope for all BuzzHPC Kubernetes-style objects.
type CommonResource struct {
	APIVersion string          `json:"apiVersion"`
	Kind       string          `json:"kind"`
	Metadata   Metadata        `json:"metadata"`
	Spec       json.RawMessage `json:"spec,omitempty"`
	Status     json.RawMessage `json:"status,omitempty"`
}

// Metadata holds standard resource metadata.
type Metadata struct {
	Name        string            `json:"name"`
	Project     string            `json:"project,omitempty"`
	DisplayName string            `json:"displayName,omitempty"`
	Description string            `json:"description,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
	CreatedBy   *UserRef          `json:"createdBy,omitempty"`
	ModifiedBy  *UserRef          `json:"modifiedBy,omitempty"`
}

// UserRef is a reference to a user embedded in metadata.
type UserRef struct {
	Username string `json:"username,omitempty"`
}

// ListResponse is the envelope returned by list endpoints.
type ListResponse struct {
	APIVersion string            `json:"apiVersion"`
	Kind       string            `json:"kind"`
	Metadata   ListMetadata      `json:"metadata"`
	Items      []json.RawMessage `json:"items"`
}

// ListMetadata describes pagination state in a list response.
type ListMetadata struct {
	Count  int64 `json:"count"`
	Limit  int64 `json:"limit"`
	Offset int64 `json:"offset"`
}

// APIError represents a structured error response from the API.
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

func (e *APIError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("API error (code %d): %s: %s", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("API error (code %d): %s", e.Code, e.Message)
}
