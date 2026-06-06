package helper

type ResultCode int

const (
	Success         ResultCode = 0
	ValidationError ResultCode = 40001
	NotFoundError   ResultCode = 40401
	ForbiddenError  ResultCode = 40301
	LimiterError    ResultCode = 42901
	OtpLimiterError ResultCode = 42902
	CustomRecovery  ResultCode = 50001
	InternalError   ResultCode = 50002
	AuthError       ResultCode = 40001
)
