package constants

const (
	AdminRoleName   string = "admin"
	DefaultRoleName string = "default"
	DefaultUserName string = "admin"

	// otp
	RedisOtpDefaultKey string = "otp"

	AuthorizationHeaderKey string = "Authorization"

	// Claims
	UserIdKey                string = "UserId"
	FirstNameKey             string = "FirstName"
	LastNameKey              string = "LastName"
	UsernameKey              string = "Username"
	EmailKey                 string = "Email"
	MobileNumberKey          string = "MobileNumber"
	RolesKey                 string = "Roles"
	AccessTokenExpireTimeKey        = ""
)
