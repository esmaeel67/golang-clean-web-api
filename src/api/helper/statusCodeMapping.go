package helper

import (
	"net/http"

	"github.com/esmaeel67/golang-clean-web-api/pkg/serviceErrors"
)

var StatusCodeMapping = map[string]int{
	// otp
	serviceErrors.OtpExists:  409,
	serviceErrors.OtpUsed:    409,
	serviceErrors.OtpInValid: 400,

	// user
	serviceErrors.EmailExists:      409, //  conflict
	serviceErrors.UsernameExists:   409, //  conflict
	serviceErrors.PermissionDenied: 403,

	serviceErrors.RecordNotFound: 404,
}

func TranslateErrorToStatusCode(err error) int {

	value, ok := StatusCodeMapping[err.Error()]

	if !ok {
		return http.StatusInternalServerError
	}

	return value

}
