package model

import (
	"errors"
	"regexp"
	"strings"
)

// Breeds maps breed names to their sub-breed slices.
type Breeds map[string][]string

// BreedEntry represents a single breed with its sub-breeds.
type BreedEntry struct {
	Name      string   `json:"name"`
	SubBreeds []string `json:"subBreeds"`
}

// ListOptions configures breed list queries.
type ListOptions struct {
	Search string
	Sort   string // "asc" or "desc"
}

// StatsResponse holds breed/sub-breed counts.
type StatsResponse struct {
	Breeds    int `json:"breeds"`
	SubBreeds int `json:"subBreeds"`
}

var (
	ErrBreedNotFound    = errors.New("breed not found")
	ErrBreedExists      = errors.New("breed already exists")
	ErrSubBreedNotFound = errors.New("sub-breed not found")
	ErrSubBreedExists   = errors.New("sub-breed already exists")
	ErrInvalidName      = errors.New("invalid name: must contain only lowercase letters")
)

var nameRegex = regexp.MustCompile(`^[a-z]+$`)

// ValidateName checks that a breed or sub-breed name is valid.
func ValidateName(name string) error {
	if !nameRegex.MatchString(name) {
		return ErrInvalidName
	}
	return nil
}

// NormalizeName lowercases and trims a name.
func NormalizeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
