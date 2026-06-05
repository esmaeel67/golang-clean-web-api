package services

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"

	"github.com/esmaeel67/golang-clean-web-api/api/dto"
	"github.com/esmaeel67/golang-clean-web-api/common"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/constants"
	"github.com/esmaeel67/golang-clean-web-api/data/db"
	"github.com/esmaeel67/golang-clean-web-api/data/models"
	"github.com/esmaeel67/golang-clean-web-api/pkg/logging"
	"github.com/esmaeel67/golang-clean-web-api/pkg/serviceErrors"
	"gorm.io/gorm"
)

type preload struct {
	string
}

type BaseService[T any, Tc any, Tu any, Tr any] struct {
	Database *gorm.DB
	Logger   logging.Logger
	Preloads []preload
}

func NewBaseService[T any, Tc any, Tu any, Tr any](cfg *config.Config) *BaseService[T, Tc, Tu, Tr] {
	return &BaseService[T, Tc, Tu, Tr]{
		Database: db.GetDB(),
		Logger:   logging.NewLogger(cfg),
	}
}

func (s *BaseService[T, Tc, Tu, Tr]) Create(ctx context.Context, req *Tc) (*Tr, error) {
	model, _ := common.TypeConverter[T](req)
	tx := s.Database.WithContext(ctx).Begin()
	err := tx.Create(&model).Error
	if err != nil {
		tx.Rollback()
		s.Logger.Error(logging.Postgres, logging.Insert, err.Error(), nil)
		return nil, err
	}
	tx.Commit()
	baseModel, _ := common.TypeConverter[models.BaseModel](model)
	return s.GetById(ctx, baseModel.Id)
}

func (s *BaseService[T, Tc, Tu, Tr]) Update(ctx context.Context, id int, req *Tu) (*Tr, error) {
	updateMap, _ := common.TypeConverter[map[string]interface{}](req)
	snakeMap := map[string]interface{}{}
	for k, v := range *updateMap {
		snakeMap[common.ToSnakeCase(k)] = v
	}

	snakeMap["modified_by"] = &sql.NullInt64{Valid: true, Int64: int64(ctx.Value(constants.UserIdKey).(float64))}
	snakeMap["modified_at"] = &sql.NullTime{Time: time.Now().UTC(), Valid: true}

	model := new(T)
	tx := s.Database.WithContext(ctx).Begin()
	err := tx.Model(&model).Where("id= ? AND deleted_by IS NULL", id).Updates(snakeMap).Error

	if err != nil {
		tx.Rollback()
		s.Logger.Error(logging.Postgres, logging.Update, err.Error(), nil)
		return nil, err
	}
	tx.Commit()
	return s.GetById(ctx, id)
}

func (s *BaseService[T, Tc, Tu, Tr]) Delete(ctx context.Context, id int) error {
	tx := s.Database.WithContext(ctx).Begin()
	model := new(T)
	uid := ctx.Value(constants.UserIdKey)

	if uid == nil || uid == 0 {
		return &serviceErrors.ServiceError{EndUserMessage: serviceErrors.PermissionDenied}
	}
	deleteMap := map[string]interface{}{}
	deleteMap["deleted_by"] = &sql.NullInt64{Valid: true, Int64: int64(uid.(float64))}
	deleteMap["deleted_at"] = &sql.NullTime{Time: time.Now().UTC(), Valid: true}

	if cnt := tx.Model(&model).Where("id= ? AND deleted_by IS NULL", id).Updates(deleteMap).RowsAffected; cnt == 0 {
		tx.Rollback()
		s.Logger.Error(logging.Postgres, logging.Update, serviceErrors.RecordNotFound, nil)
		return &serviceErrors.ServiceError{EndUserMessage: serviceErrors.RecordNotFound}
	}
	tx.Commit()
	return nil
}

func (s *BaseService[T, Tc, Tu, Tr]) GetById(ctx context.Context, id int) (*Tr, error) {
	model := new(T)
	db := Preload(s.Database, s.Preloads)
	err := db.Where("id= ? AND deleted_by IS NULL", id).First(&model).Error
	if err != nil {
		return nil, err
	}
	return common.TypeConverter[Tr](model)
}

func (s *BaseService[T, Tc, Tu, Tr]) GetByFilter(ctx context.Context, req *dto.PaginationInputWithFilter) (*dto.PagedList[Tr], error) {
	return Paginate[T, Tr](req, s.Preloads, s.Database)
}

func NewPagedList[T any](items *[]T, count int64, pageNumber int, pageSize int64) *dto.PagedList[T] {
	pl := &dto.PagedList[T]{
		PageNumber: pageNumber,
		TotalRows:  count,
		Items:      items,
	}
	pl.TotalPages = int(math.Ceil(float64(count) / float64(pageSize)))
	pl.HasNextPage = pl.PageNumber < pl.TotalPages
	pl.HasPreviousPage = pl.PageNumber > 1

	return pl

}

// Paginate
func Paginate[T any, Tr any](pagination *dto.PaginationInputWithFilter, preloads []preload, db *gorm.DB) (*dto.PagedList[Tr], error) {

	model := new(T)
	var items *[]T
	var rItems *[]Tr

	db = Preload(db, preloads)
	query := getQuery[T](&pagination.DynamicFilter)
	sort := getSort[T](&pagination.DynamicFilter)

	var totalRows int64 = 0

	db.Model(model).Where(query).Count(&totalRows)

	err := db.Where(query).Offset(pagination.GetOffset()).Limit(pagination.PageSize).Order(sort).Find(&items).Error

	if err != nil {
		return nil, err
	}
	rItems, err = common.TypeConverter[[]Tr](items)

	if err != nil {
		return nil, err
	}
	return NewPagedList(rItems, totalRows, pagination.PageNumber, int64(pagination.PageSize)), err
}

// getQuery
func getQuery[T any](filter *dto.DynamicFilter) string {
	t := new(T)
	typeT := reflect.TypeOf(*t)
	query := make([]string, 0)
	query = append(query, "deleted_by IS NULL")

	if filter.Filter != nil {
		for name, filterItem := range filter.Filter {
			fld, ok := typeT.FieldByName(name)
			if ok {
				fld.Name = common.ToSnakeCase(fld.Name)
				switch filterItem.Type {
				case "contains":
					query = append(query, fmt.Sprintf("%s ILike '%%%s%%'", fld.Name, filterItem.From))
				case "notContains":
					query = append(query, fmt.Sprintf("%s not ILike '%%%s%%'", fld.Name, filterItem.From))
				case "startsWith":
					query = append(query, fmt.Sprintf("%s ILike '%s%%'", fld.Name, filterItem.From))
				case "endWith":
					query = append(query, fmt.Sprintf("%s ILike '%%%s'", fld.Name, filterItem.From))
				case "equal":
					query = append(query, fmt.Sprintf("%s = '%s'", fld.Name, filterItem.From))
				case "notEqual":
					query = append(query, fmt.Sprintf("%s != '%s'", fld.Name, filterItem.From))
				case "lessThan":
					query = append(query, fmt.Sprintf("%s < %s", fld.Name, filterItem.From))
				case "lessThanOrEqual":
					query = append(query, fmt.Sprintf("%s <= %s", fld.Name, filterItem.From))
				case "greaterThan":
					query = append(query, fmt.Sprintf("%s > %s", fld.Name, filterItem.From))
				case "greaterThanOrEqual":
					query = append(query, fmt.Sprintf("%s >= %s", fld.Name, filterItem.From))
				case "inRange":
					if fld.Type.Kind() == reflect.String {
						query = append(query, fmt.Sprintf("%s >= '%s'", fld.Name, filterItem.From))
						query = append(query, fmt.Sprintf("%s <= '%s'", fld.Name, filterItem.To))
					} else {
						query = append(query, fmt.Sprintf("%s >= %s", fld.Name, filterItem.From))
						query = append(query, fmt.Sprintf("%s <= %s", fld.Name, filterItem.To))
					}
				}
			}
		}
	}
	return strings.Join(query, " AND ")

}

// getSort
func getSort[T any](filter *dto.DynamicFilter) string {
	t := new(T)
	typeT := reflect.TypeOf(*t)
	sort := make([]string, 0)

	if filter.Sort != nil {
		for _, tp := range *filter.Sort {
			fld, ok := typeT.FieldByName(tp.ColId)
			if ok && (tp.Sort == "asc" || tp.Sort == "desc") {
				fld.Name = common.ToSnakeCase(fld.Name)
				sort = append(sort, fmt.Sprintf("%s %s", fld.Name, tp.Sort))
			}
		}

	}
	return strings.Join(sort, ", ")

}

// Preload
func Preload(db *gorm.DB, preloads []preload) *gorm.DB {

	for _, item := range preloads {
		db = db.Preload(item.string)
	}
	return db

}
