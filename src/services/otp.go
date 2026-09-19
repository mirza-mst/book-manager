package services

import (
	"math/rand"
	"os"
	"strconv"

	"github.com/kavenegar/kavenegar-go"
)



func SendOtp(phone string) string {
	apiKey := os.Getenv("API_KEY")
	receptor := []string{phone}

	sender := os.Getenv("SENDER")
	code := rand.Intn(9000) + 1000
	kavenegar := kavenegar.New(apiKey)
	
	otp := strconv.Itoa(code)

	kavenegar.Message.Send(sender,receptor,otp,nil)

	return otp
}