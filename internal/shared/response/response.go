package response

import "time"

type APIResponse struct {
	Code      string      `json:"code"`
	Message   Message     `json:"message"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data,omitempty"`
}

type Message struct {
	EN string `json:"en"`
	ID string `json:"id"`
}
