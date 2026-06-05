package serviceErrors

const (
	// Token
	UnExpectedError = "Expected error"
	ClaimsNotFound  = "Claims not found"
	TokenRequired   = "Token required"
	TokenExpired    = "Token expired"
	TokenInvalid    = "Token invalid"
	// OTP
	OtpExists  = "Otp exists"
	OtpUsed    = "Otp used"
	OtpInValid = "Otp invalid"

	// user
	EmailExists      = "Email exists"
	UsernameExists   = "Username exists"
	PermissionDenied = "Permission denied"

	// DB
	RecordNotFound = "Record not found"
)
