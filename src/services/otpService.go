package services

import (
	"fmt"
	"time"

	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/constants"
	"github.com/esmaeel67/golang-clean-web-api/data/cache"
	"github.com/esmaeel67/golang-clean-web-api/pkg/logging"
	"github.com/esmaeel67/golang-clean-web-api/pkg/logging/serviceErrors"
	"github.com/redis/go-redis/v9"
)

type OtpService struct {
	logger      logging.Logger
	cfg         *config.Config
	redisClient *redis.Client
}

type OtpDtp struct {
	Value string
	Used  bool
}

func NewOtpService(cfg *config.Config) *OtpService {
	redisClient := cache.GetRedis()
	return &OtpService{
		cfg:         cfg,
		logger:      logging.NewLogger(cfg),
		redisClient: redisClient,
	}
}

func (otpService *OtpService) SetOtp(mobileNumber string, otpValue string) error {

	// namespace
	key := fmt.Sprintf("%s:%s", constants.RedisOtpDefaultKey, mobileNumber)

	val := &OtpDtp{Value: otpValue, Used: false}

	res, err := cache.Get[OtpDtp](otpService.redisClient, key)

	if err == nil && !res.Used {
		return &serviceErrors.ServiceError{EndUserMessage: serviceErrors.OtpExists}
	} else if err == nil && res.Used {
		return &serviceErrors.ServiceError{EndUserMessage: serviceErrors.OtpUsed}
	}
	err = cache.Set[OtpDtp](otpService.redisClient, key, val, otpService.cfg.Otp.ExpireTime*time.Second)

	if err != nil {
		return err
	}

	return nil
}

func (otpService *OtpService) ValidateOtp(mobileNumber string, otpValue string) error {

	// namespace
	key := fmt.Sprintf("%s:%s", constants.RedisOtpDefaultKey, mobileNumber)
	res, err := cache.Get[OtpDtp](otpService.redisClient, key)

	if err != nil {
		return err
	} else if err == nil && res.Used {
		return &serviceErrors.ServiceError{EndUserMessage: serviceErrors.OtpUsed}
	} else if err == nil && !res.Used && res.Value != otpValue {
		return &serviceErrors.ServiceError{EndUserMessage: serviceErrors.OtpInValid}
	} else if err == nil && !res.Used && res.Value == otpValue {
		res.Used = true
		err = cache.Set[OtpDtp](otpService.redisClient, key, otpValue, otpService.cfg.Otp.ExpireTime*time.Second)
		if err != nil {
			return err
		}
	}

	return nil
}
