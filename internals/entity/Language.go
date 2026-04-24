package entity

import (
	"errors"
	"strings"
)

// Step 1: Define the enum
type Language int

const (
	ENGLISH Language = iota
	GERMAN
)

// Step 2: Implement a String method to convert the enum to a string
func (l Language) String() string {
	switch l {
	case ENGLISH:
		return "en"
	case GERMAN:
		return "de"
	default:
		return "unknown"
	}
}

// Step 3: Convert string to enum (from string to Language enum)
func LanguageFromString(s string) (Language, error) {
	switch strings.ToLower(s) { // Ensure case-insensitive matching
	case "en":
		return ENGLISH, nil
	case "de":
		return GERMAN, nil
	default:
		return -1, errors.New("unknown language") // Return error for unknown language
	}
}
