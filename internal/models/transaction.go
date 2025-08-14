package models

import "time"

type TxStatus string

type PayStatus string

const (
	TxtPending  TxStatus = "pending"
	TxtProcess  TxStatus = "proses"
	TxtDone     TxStatus = "selesai"
	TxtPickedUp TxStatus = "diambil"

	PayUnpaid PayStatus = "unpaid"
	PayPaid   PayStatus = "paid"
)

type Transaction struct {
	Base
	InvoiceNumber string     `gorm:"uniqueIndex" json:"invoice_number"`
	CustomerID    uint       `json:"customer_id"`
	Customer      Customer   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"customer"`
	ServiceID     uint       `json:"service_id"`
	Service       Service    `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"service"`
	WeightKg      float64    `json:"weight_kg"`
	PriceTotal    float64    `json:"price_total"`
	Status        TxStatus   `gorm:"type:varchar(20)" json:"status"`
	PaymentStatus PayStatus  `gorm:"type:varchar(20)" json:"payment_status"`
	PaidAt        *time.Time `json:"paid_at"`
}
