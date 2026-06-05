package services

import (
	"context"

	"github.com/esmaeel67/golang-clean-web-api/api/dto"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/data/db"
	"github.com/esmaeel67/golang-clean-web-api/data/models"
	"github.com/esmaeel67/golang-clean-web-api/pkg/logging"
	"gorm.io/gorm"
)

type CountryService struct {
	cfg      *config.Config
	database *gorm.DB
	logger   logging.Logger
	base     *BaseService[models.Country, dto.CreateUpdateCountryRequest, dto.CreateUpdateCountryRequest, dto.CountryResponse]
}

func NewCountryService(cfg *config.Config) *CountryService {
	logger := logging.NewLogger(cfg)
	return &CountryService{
		base: &BaseService[models.Country, dto.CreateUpdateCountryRequest, dto.CreateUpdateCountryRequest, dto.CountryResponse]{
			Database: db.GetDB(),
			Logger:   logger,
			Preloads: []preload{{string: "Cities"}},
		},
		cfg: cfg,
	}
}

func (s *CountryService) Create(ctx context.Context, req *dto.CreateUpdateCountryRequest) (*dto.CountryResponse, error) {
	return s.base.Create(ctx, req)
}

func (s *CountryService) Update(ctx context.Context, id int, req *dto.CreateUpdateCountryRequest) (*dto.CountryResponse, error) {
	return s.base.Update(ctx, id, req)
}

func (s *CountryService) Delete(ctx context.Context, id int) error {
	return s.base.Delete(ctx, id)
}

func (s *CountryService) GetById(ctx context.Context, id int) (*dto.CountryResponse, error) {
	return s.base.GetById(ctx, id)
}

// get by filter
func (s *CountryService) GetByFilter(ctx context.Context, req *dto.PaginationInputWithFilter) (*dto.PagedList[dto.CountryResponse], error) {
	return s.base.GetByFilter(ctx, req)
}
