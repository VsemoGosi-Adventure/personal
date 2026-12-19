package service

import (
	"context"
	"math"

	"github.com/VsemoGosi-Adventure/personal/internal/db"
	"github.com/google/uuid"
)

func (s *profileService) SetLocation(ctx context.Context, userID string, latitude, longitude float64) error {
	id, err := parseUserID(userID)
	if err != nil {
		return err
	}
	// Store approximate coordinates for matching invitations.
	return s.queries.SetProfileLocation(ctx, db.SetProfileLocationParams{UserID: id,
		Latitude: math.Round(latitude*1000) / 1000, Longitude: math.Round(longitude*1000) / 1000})
}

func (s *profileService) ClearLocation(ctx context.Context, userID string) error {
	id, err := parseUserID(userID)
	if err != nil {
		return err
	}
	return s.queries.ClearProfileLocation(ctx, id)
}

func (s *profileService) NearbyProfiles(ctx context.Context, latitude, longitude, radius float64, interests []string) ([]string, error) {
	rows, err := s.queries.FindNearbyProfiles(ctx, db.FindNearbyProfilesParams{
		Latitude: latitude, Longitude: longitude, Radius: radius, Interests: interests,
	})
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, uuid.UUID(row.Bytes).String())
	}
	return ids, nil
}
