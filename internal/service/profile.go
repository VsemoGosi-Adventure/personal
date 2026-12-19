package service

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/VsemoGosi-Adventure/personal/internal/db"
	"github.com/VsemoGosi-Adventure/personal/internal/domain"
	"github.com/jackc/pgx/v5"
)

type profileService struct {
	queries db.Querier
}

func NewProfileService(queries db.Querier) ProfileService {
	return &profileService{queries: queries}
}

func (s *profileService) Get(ctx context.Context, userID string) (domain.Profile, error) {
	id, err := parseUserID(userID)
	if err != nil {
		return domain.Profile{}, err
	}
	row, err := s.queries.GetProfile(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Profile{}, domain.ErrProfileNotFound
	}
	if err != nil {
		return domain.Profile{}, err
	}
	return domain.Profile{
		UserID:      userID,
		Username:    row.Username,
		DisplayName: optionalText(row.DisplayName),
		Bio:         optionalText(row.Bio),
		AvatarURL:   optionalText(row.AvatarUrl),
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}, nil
}

func (s *profileService) Upsert(ctx context.Context, userID string, update domain.ProfileUpdate) (domain.Profile, error) {
	id, err := parseUserID(userID)
	if err != nil {
		return domain.Profile{}, err
	}
	username := strings.TrimSpace(update.Username)
	if username == "" || utf8.RuneCountInString(username) > 50 {
		return domain.Profile{}, domain.ErrInvalidProfile
	}
	if update.DisplayName != nil {
		name := strings.TrimSpace(*update.DisplayName)
		if name == "" || utf8.RuneCountInString(name) > 60 {
			return domain.Profile{}, domain.ErrInvalidProfile
		}
		update.DisplayName = &name
	}
	if update.AvatarURL != nil && !validAvatarImage(*update.AvatarURL) {
		return domain.Profile{}, domain.ErrInvalidProfile
	}
	row, err := s.queries.UpsertProfile(ctx, db.UpsertProfileParams{
		UserID: id, Username: username, DisplayName: textValue(update.DisplayName),
		Bio: textValue(update.Bio), AvatarUrl: textValue(update.AvatarURL),
	})
	if err != nil {
		return domain.Profile{}, mapWriteError(err)
	}
	return domain.Profile{
		UserID:      userID,
		Username:    row.Username,
		DisplayName: optionalText(row.DisplayName),
		Bio:         optionalText(row.Bio),
		AvatarURL:   optionalText(row.AvatarUrl),
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}, nil
}

func validAvatarImage(value string) bool {
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(value)), "data:") {
		return true // Existing profiles and API clients can still use image URLs.
	}
	header, encoded, ok := strings.Cut(value, ",")
	if !ok || len(encoded) > 900_000 {
		return false
	}
	switch header {
	case "data:image/jpeg;base64", "data:image/png;base64", "data:image/webp;base64":
		image, err := base64.StdEncoding.Strict().DecodeString(encoded)
		return err == nil && header == "data:"+http.DetectContentType(image)+";base64"
	default:
		return false
	}
}
