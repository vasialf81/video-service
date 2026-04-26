package entity

import (
	"errors"
	"strings"
)

type CreateVideo struct {
	AuthorID            string
	CreatedTimestamp    int
	Title               string
	Description         string
	VideoThumbnailRef   string
	VideoRef            string
	VideoVisibilityType VideoVisibilityType
}

func (v *CreateVideo) ValidateCreateVideoRequest() error {
	if err := validateTitle(v.Title); err != nil {
		return err
	}

	if err := validateDescription(v.Description); err != nil {
		return err
	}

	if err := validateTimestamp(v.CreatedTimestamp); err != nil {
		return err
	}

	if err := validateVideoRef(v.VideoRef); err != nil {
		return err
	}

	if err := validateThumbnailRef(v.VideoThumbnailRef); err != nil {
		return err
	}

	return nil
}

func validateVideoRef(ref string) error {
	if strings.TrimSpace(ref) == "" {
		return errors.New("video reference is required")
	}

	return nil
}

func validateThumbnailRef(ref string) error {
	ref = strings.TrimSpace(ref)

	if ref == "" {
		return nil // optional field
	}

	if len(ref) > 200 {
		return errors.New("thumbnail reference too long")
	}

	return nil
}

func validateTimestamp(ts int) error {
	if ts <= 0 {
		return errors.New("created timestamp must be greater than zero")
	}
	return nil
}

// - 10–100 chars
func validateTitle(title string) error {
	if len(title) < 10 || len(title) > 100 {
		return errors.New("invalid title length")
	}

	return nil
}

func validateDescription(desc string) error {
	if len(desc) > 500 {
		return errors.New("invalid description length")
	}

	return nil
}
