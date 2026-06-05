package services

import (
	"context"
	"database/sql"
	"time"

	"github.com/esmaeel67/golang-clean-web-api/api/dto"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/constants"
	"github.com/esmaeel67/golang-clean-web-api/data/db"
	"github.com/esmaeel67/golang-clean-web-api/data/models"
	"github.com/esmaeel67/golang-clean-web-api/pkg/logging"
	"gorm.io/gorm"
)

type CountryCopyService struct {
	cfg      *config.Config
	database *gorm.DB
	logger   logging.Logger
}

func NewCountryCopyService(cfg *config.Config) *CountryCopyService {
	logger := logging.NewLogger(cfg)
	return &CountryCopyService{
		cfg:      cfg,
		database: db.GetDB(),
		logger:   logger,
	}
}

func (s *CountryCopyService) Create(ctx context.Context, req *dto.CreateUpdateCountryRequest) (*dto.CountryResponse, error) {
	country := &models.Country{Name: req.Name}
	country.CreatedBy = int(ctx.Value(constants.UserIdKey).(float64))
	country.CreatedAt = time.Now().UTC()

	tx := s.database.WithContext(ctx).Begin()
	err := tx.Create(&country).Error

	if err != nil {
		tx.Rollback()
		s.logger.Error(logging.Postgres, logging.Insert, err.Error(), nil)
		return nil, err
	}

	tx.Commit()
	dto := &dto.CountryResponse{Id: country.Id, Name: country.Name}

	return dto, nil
}

func (s *CountryCopyService) Update(ctx context.Context, Id int, req *dto.CreateUpdateCountryRequest) (*dto.CountryResponse, error) {

	updateMap := map[string]interface{}{
		"Name":        req.Name,
		"modified_by": &sql.NullInt64{Valid: true, Int64: int64(ctx.Value(constants.UserIdKey).(float64))},
		"modified_at": &sql.NullTime{Time: time.Now().UTC(), Valid: true},
	}

	tx := s.database.WithContext(ctx).Begin()
	err := tx.Model(&models.Country{}).Where("id= ?", Id).Updates(updateMap).Error

	if err != nil {
		tx.Rollback()
		s.logger.Error(logging.Postgres, logging.Update, err.Error(), nil)
		return nil, err
	}

	country := &models.Country{}

	err = tx.Model(&models.Country{}).Where("id= ? AND deleted_by IS NULL", Id).First(&country).Error

	if err != nil {
		tx.Rollback()
		s.logger.Error(logging.Postgres, logging.Select, err.Error(), nil)
		return nil, err
	}

	tx.Commit()
	dto := &dto.CountryResponse{Name: country.Name}
	return dto, nil
}

func (s *CountryCopyService) Delete(ctx context.Context, id int) error {
	tx := s.database.WithContext(ctx).Begin()
	userId := int64(ctx.Value(constants.UserIdKey).(float64))
	deleteMap := map[string]interface{}{
		"deleted_by": &sql.NullInt64{Int64: userId, Valid: true},
		"deleted_at": sql.NullTime{Valid: true, Time: time.Now().UTC()},
	}

	if err := tx.Model(&models.Country{}).Where("id=?", id).Updates(deleteMap).Error; err != nil {
		tx.Rollback()
		s.logger.Error(logging.Postgres, logging.Delete, err.Error(), nil)
		return err
	}
	tx.Commit()
	return nil
}

func (s *CountryCopyService) GetById(ctx context.Context, id int) (*dto.CountryResponse, error) {
	country := &models.Country{}

	err := s.database.Where("id=?", id).First(&country).Error

	if err != nil {
		return nil, err
	}
	dto := &dto.CountryResponse{
		Name: country.Name,
		Id:   country.Id,
	}

	return dto, nil
}
