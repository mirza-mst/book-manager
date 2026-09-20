package model

import "github.com/google/uuid"

type User struct {
	Id       uuid.UUID `json:"id"`
	FullName *string 	`json:"name"`
	Phone    *string 	`json:"phone"`
}
