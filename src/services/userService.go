package services

import (
	"github.com/esmaeel67/golang-clean-web-api/api/dto"
	"github.com/esmaeel67/golang-clean-web-api/common"
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/constants"
	"github.com/esmaeel67/golang-clean-web-api/data/db"
	"github.com/esmaeel67/golang-clean-web-api/data/models"
	"github.com/esmaeel67/golang-clean-web-api/pkg/logging"
	"github.com/esmaeel67/golang-clean-web-api/pkg/serviceErrors"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	logger       logging.Logger
	cfg          *config.Config
	otpService   *OtpService
	tokenService *TokenService
	database     *gorm.DB
}

func NewUserService(cfg *config.Config) *UserService {

	database := db.GetDB()
	logger := logging.NewLogger(cfg)

	return &UserService{
		cfg:          cfg,
		logger:       logger,
		database:     database,
		otpService:   NewOtpService(cfg),
		tokenService: NewTokenService(cfg),
	}
}

// Login by username
func (s *UserService) LoginByUsername(req *dto.LoginByUsernameRequest) (*dto.TokenDetail, error) {

	var user models.User
	err := s.database.Model(&models.User{}).Where("username=?", req.Username).Preload("UserRoles", func(tx *gorm.DB) *gorm.DB {
		return tx.Preload("Role")
	}).Find(&user).Error

	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, err
	}

	tdot := tokenDto{
		UserId:       user.Id,
		FirstName:    user.FirstName,
		LastName:     user.LastName,
		Email:        user.Email,
		MobileNumber: user.MobileNumber,
	}
	if len(*user.UserRoles) > 0 {
		for _, userRole := range *user.UserRoles {
			tdot.Roles = append(tdot.Roles, userRole.Role.Name)
		}
	}
	token, err := s.tokenService.GenerateToken(&tdot)

	if err != nil {
		return nil, err
	}
	return token, nil
}

// Register by username
func (s *UserService) RegisterByUsername(req *dto.RegisterByUsernameRequest) error {

	u := models.User{Username: req.Username, FirstName: req.FirstName,
		LastName: req.LastName, Email: req.Email,
	}

	exists, err := s.ExistsByEmail(req.Email)
	if err != nil {
		return err
	}
	if exists {
		return &serviceErrors.ServiceError{EndUserMessage: serviceErrors.EmailExists}
	}

	exists, err = s.ExistsByUsername(req.Username)
	if err != nil {
		return err
	}
	if exists {
		return &serviceErrors.ServiceError{EndUserMessage: serviceErrors.UsernameExists}
	}

	bp := []byte(req.Password)
	hp, err := bcrypt.GenerateFromPassword(bp, bcrypt.DefaultCost)

	if err != nil {
		s.logger.Error(logging.General, logging.HashPassword, err.Error(), nil)
		return err
	}
	u.Password = string(hp)
	roleId, err := s.GetDefaultRole()

	if err != nil {
		s.logger.Error(logging.Postgres, logging.DefaultRoleNotFound, err.Error(), nil)
		return err
	}

	tx := s.database.Begin()

	err = tx.Create(&u).Error
	if err != nil {
		tx.Rollback()
		s.logger.Error(logging.Postgres, logging.Rollback, err.Error(), nil)
		return err
	}

	err = tx.Create(&models.UserRole{RoleId: roleId, UserId: u.Id}).Error

	if err != nil {
		tx.Rollback()
		s.logger.Error(logging.Postgres, logging.Rollback, err.Error(), nil)
		return err
	}

	tx.Commit()
	return nil
}

// Register/Login by mobile number
func (s *UserService) RegisterLoginByMobileNumber(req *dto.RegisterLoginByMobileRequest) (*dto.TokenDetail, error) {

	err := s.otpService.ValidateOtp(req.MobileNumber, req.Otp)
	if err != nil {
		return nil, err
	}
	exists, err := s.ExistsByMobileNumber(req.MobileNumber)
	if err != nil {
		return nil, err
	}
	u := models.User{MobileNumber: req.MobileNumber, Username: req.MobileNumber}
	if exists {
		var user models.User
		err = s.database.Model(&models.User{}).Where("username=?", u.Username).Preload("UserRoles", func(tx *gorm.DB) *gorm.DB {
			return tx.Preload("Role")
		}).Find(&user).Error

		if err != nil {
			return nil, err
		}
		tdot := tokenDto{
			UserId:       user.Id,
			FirstName:    user.FirstName,
			LastName:     user.LastName,
			Email:        user.Email,
			MobileNumber: user.MobileNumber,
		}
		if len(*user.UserRoles) > 0 {
			for _, userRole := range *user.UserRoles {
				tdot.Roles = append(tdot.Roles, userRole.Role.Name)
			}
		}
		token, err := s.tokenService.GenerateToken(&tdot)

		if err != nil {
			return nil, err
		}
		return token, nil
	}
	// else
	// when not exists Mobile number
	bp := []byte(common.GeneratePassword())
	hp, err := bcrypt.GenerateFromPassword(bp, bcrypt.DefaultCost)

	if err != nil {
		s.logger.Error(logging.General, logging.HashPassword, err.Error(), nil)
		return nil, err
	}
	u.Password = string(hp)
	roleId, err := s.GetDefaultRole()

	if err != nil {
		s.logger.Error(logging.Postgres, logging.DefaultRoleNotFound, err.Error(), nil)
		return nil, err
	}

	tx := s.database.Begin()

	err = tx.Create(&u).Error
	if err != nil {
		tx.Rollback()
		s.logger.Error(logging.Postgres, logging.Rollback, err.Error(), nil)
		return nil, err
	}

	err = tx.Create(&models.UserRole{RoleId: roleId, UserId: u.Id}).Error

	if err != nil {
		tx.Rollback()
		s.logger.Error(logging.Postgres, logging.Rollback, err.Error(), nil)
		return nil, err
	}
	tx.Commit()

	var user models.User
	err = s.database.Model(&models.User{}).Where("username=?", u.Username).Preload("UserRoles", func(tx *gorm.DB) *gorm.DB {
		return tx.Preload("Role")
	}).Find(&user).Error

	if err != nil {
		return nil, err
	}
	tdot := tokenDto{
		UserId:       user.Id,
		FirstName:    user.FirstName,
		LastName:     user.LastName,
		Email:        user.Email,
		MobileNumber: user.MobileNumber,
	}
	if len(*user.UserRoles) > 0 {
		for _, userRole := range *user.UserRoles {
			tdot.Roles = append(tdot.Roles, userRole.Role.Name)
		}
	}
	token, err := s.tokenService.GenerateToken(&tdot)

	if err != nil {
		return nil, err
	}
	return token, nil

}

func (s *UserService) SendOtp(req *dto.GetOtpRequest) error {
	otp := common.GenerateOtp()
	s.logger.Info(logging.Internal, logging.Api, otp, nil)
	err := s.otpService.SetOtp(req.MobileNumber, otp)

	if err != nil {
		return err
	}
	return nil
}

func (s *UserService) ExistsByEmail(email string) (bool, error) {

	var exists bool

	if err := s.database.Model(&models.User{}).Select("COUNT(*) > 0").
		Where("email = ?", email).
		Find(&exists).
		Error; err != nil {
		s.logger.Error(logging.Postgres, logging.Select, err.Error(), nil)
		return false, nil
	}
	return exists, nil
}

func (s *UserService) ExistsByUsername(username string) (bool, error) {
	var exists bool
	if err := s.database.Model(&models.User{}).
		Select("COUNT(*) > 0").
		Where("username = ?", username).
		Find(&exists).Error; err != nil {
		s.logger.Error(logging.Postgres, logging.Select, err.Error(), nil)
		return false, err
	}
	return exists, nil
}

func (s *UserService) ExistsByMobileNumber(mobileNumber string) (bool, error) {
	var exists bool
	if err := s.database.Model(&models.User{}).
		Select("COUNT(*) > 0").
		Where("mobile_number = ?", mobileNumber).
		Find(&exists).Error; err != nil {
		s.logger.Error(logging.Postgres, logging.Select, err.Error(), nil)
		return false, err
	}
	return exists, nil
}

func (s *UserService) GetDefaultRole() (roleId int, err error) {
	if err = s.database.Model(&models.Role{}).
		Select("id").
		Where("name =?", constants.DefaultRoleName).
		First(&roleId).Error; err != nil {
		return 0, err
	}
	return roleId, nil
}
