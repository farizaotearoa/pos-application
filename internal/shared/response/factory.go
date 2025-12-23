package response

import "time"

func NewResponse(code Code, data interface{}) APIResponse {
	msg, ok := Registry[code]
	if !ok {
		msg = Message{
			EN: "Unknown error",
			ID: "Kesalahan tidak dikenal",
		}
		code = CodeUnknownError
	}

	return APIResponse{
		Code:      string(code),
		Message:   msg,
		Timestamp: time.Now(),
		Data:      data,
	}
}
