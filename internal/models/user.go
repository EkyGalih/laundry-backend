package models

type Role string

const (
	RoleAdmin    Role = "admin"
	RoleCashier  Role = "kasir"
	RoleCourier  Role = "kurir"
	RoleCustomer Role = "pelanggan"
)

type User struct {
	Base
	Name         string `json:"name"`
	Username     string `gorm:"uniqueIndex" json:"username"`
	PasswordHash string `json:"-"`
	Role         Role   `gorm:"typevarchar(20)" json:"role"`
	Phone        string `json:"phone"`
	Address      string `json:"address"`
}
