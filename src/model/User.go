package model

type User struct {
	ID          uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	FullName    *string    `json:"name"`
	Phone       *string    `json:"phone"`
	CreditCards []Efficacy `gorm:"foreignKey:UserId"`
}
