package model

type TypeEnum string

const (
	Image TypeEnum = "image"
	Video TypeEnum = "video"
)

type Efficacy struct {
	UserID      uint `json:"user_id" `
	Type        TypeEnum
	User        User   `json:"user" gorm:"foreignKey:UserID"`
	Path        string `json:"path"`
	Caption     string `json:"caption"`
	IsPublished bool   `json:"is_publish"`
}
