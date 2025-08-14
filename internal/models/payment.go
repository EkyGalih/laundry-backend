package models

import "time"

type PaymentMethod string

const (
	PayCash     PaymentMethod = "cash"
	PayTransfer PaymentMethod = "transfer"
	PayEWallet  PaymentMethod = "ewallet"
)

type Payment struct {
	Base
	TransactionID uint          `json:"transaction_id"`
	Transaction   Transaction   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"transaction"`
	Amount        float64       `json:"amount"`
	Method        PaymentMethod `gorm:"type:varchar(20)" json:"method"`
	PaidAt        time.Time     `json:"paid_at"`
}
