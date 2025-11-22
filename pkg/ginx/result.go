package ginx

type Result struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func NewResult(code int, message string) Result {
	return Result{
		Code:    code,
		Message: message,
	}
}

func (r Result) WithData(data any) Result {
	r.Data = data
	return r
}
