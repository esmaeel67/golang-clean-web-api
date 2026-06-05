package validations

import (
	"fmt"

	"github.com/esmaeel67/golang-clean-web-api/common"
	"github.com/go-playground/validator/v10"
)

func IranianMobileNumberValidator(fld validator.FieldLevel) bool {

	value, ok := fld.Field().Interface().(string)
	fmt.Println(value, ok)
	if !ok {
		return false
	}

	return common.IranianMobileNumberValidate(value)
}
