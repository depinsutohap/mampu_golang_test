package main

type User struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	Name    string `gorm:"size:100" json:"name"`
	Balance int64  `gorm:"not null;default:0" json:"balance"`
}

type TransactionRecord struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	UserID uint   `json:"user_id"`
	Amount int64  `json:"amount"`
	Type   string `json:"type"`
}
