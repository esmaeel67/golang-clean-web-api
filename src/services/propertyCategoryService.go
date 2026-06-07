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

type PropertyCategoryService struct {
	cfg      *config.Config
	database *gorm.DB
	logger   logging.Logger
	base     *BaseService[models.PropertyCategory, dto.CreatePropertyCategoryRequest, dto.CreatePropertyCategoryRequest, dto.PropertyCategoryResponse]
}

func NewPropertyCategoryService(cfg *config.Config) *PropertyCategoryService {
	logger := logging.NewLogger(cfg)
	return &PropertyCategoryService{
		base: &BaseService[models.PropertyCategory, dto.CreatePropertyCategoryRequest, dto.CreatePropertyCategoryRequest, dto.PropertyCategoryResponse]{
			Database: db.GetDB(),
			Logger:   logger,
			Preloads: []preload{{string: "Properties"}},
		},
		cfg: cfg,
	}
}

func (s *PropertyCategoryService) Create(ctx context.Context, req *dto.CreatePropertyCategoryRequest) (*dto.PropertyCategoryResponse, error) {
	return s.base.Create(ctx, req)
}

func (s *PropertyCategoryService) Update(ctx context.Context, id int, req *dto.CreatePropertyCategoryRequest) (*dto.PropertyCategoryResponse, error) {
	return s.base.Update(ctx, id, req)
}

func (s *PropertyCategoryService) Delete(ctx context.Context, id int) error {
	return s.base.Delete(ctx, id)
}

func (s *PropertyCategoryService) GetById(ctx context.Context, id int) (*dto.PropertyCategoryResponse, error) {
	return s.base.GetById(ctx, id)
}

// get by filter
func (s *PropertyCategoryService) GetByFilter(ctx context.Context, req *dto.PaginationInputWithFilter) (*dto.PagedList[dto.PropertyCategoryResponse], error) {
	return s.base.GetByFilter(ctx, req)
}
