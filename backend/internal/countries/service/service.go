package service

import (
	"context"
	"time"

	"somotracker/internal/countries/store"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
)

// Service handles country business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates a countries service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{store: s, cfg: cfg, log: log}
}

// CountryResponse represents a country in the API response.
type CountryResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CountryListResponse is the response for listing countries.
type CountryListResponse struct {
	Countries []CountryResponse `json:"countries"`
}

// ListCountries returns a page of countries.
func (s *Service) ListCountries(ctx context.Context, limit, offset int32) (CountryListResponse, error) {
	countries, err := s.store.ListCountries(ctx, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list countries failed")
		return CountryListResponse{}, apperr.New(apperr.INTERNAL_ERROR, "list countries failed")
	}

	resp := CountryListResponse{
		Countries: make([]CountryResponse, len(countries)),
	}
	for i, c := range countries {
		resp.Countries[i] = CountryResponse{
			ID:        c.ID.String(),
			Name:      c.Name,
			Code:      c.Code,
			CreatedAt: c.CreatedAt,
			UpdatedAt: c.UpdatedAt,
		}
	}
	return resp, nil
}
