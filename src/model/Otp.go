package model



import "time"

type Otp struct {
	Code      *string   `json:"code"`
	Phone      string   `json:"phone"`
	ExpiresAt time.Time `json:"expires_at"`
	Used		bool	 `json:"used"`
}


