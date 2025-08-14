package models

type Customer struct {
	Base
	Name    string `json:"name"`
	Phone   string `gorm:"index" json:"phone"`
	Address string `json:"address"`
}