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

type PropertyService struct {
	cfg      *config.Config
	database *gorm.DB
	logger   logging.Logger
	base     *BaseService[models.Property, dto.CreatePropertyRequest, dto.CreatePropertyRequest, dto.PropertyResponse]
}

func NewPropertyService(cfg *config.Config) *PropertyService {
	logger := logging.NewLogger(cfg)
	return &PropertyService{
		base: &BaseService[models.Property, dto.CreatePropertyRequest, dto.CreatePropertyRequest, dto.PropertyResponse]{
			Database: db.GetDB(),
			Logger:   logger,
			Preloads: []preload{{string: "Category"}},
		},
		cfg: cfg,
	}
}

func (s *PropertyService) Create(ctx context.Context, req *dto.CreatePropertyRequest) (*dto.PropertyResponse, error) {
	return s.base.Create(ctx, req)
}

func (s *PropertyService) Update(ctx context.Context, id int, req *dto.CreatePropertyRequest) (*dto.PropertyResponse, error) {
	return s.base.Update(ctx, id, req)
}

func (s *PropertyService) Delete(ctx context.Context, id int) error {
	return s.base.Delete(ctx, id)
}

func (s *PropertyService) GetById(ctx context.Context, id int) (*dto.PropertyResponse, error) {
	return s.base.GetById(ctx, id)
}

// get by filter
func (s *PropertyService) GetByFilter(ctx context.Context, req *dto.PaginationInputWithFilter) (*dto.PagedList[dto.PropertyResponse], error) {
	return s.base.GetByFilter(ctx, req)
}
