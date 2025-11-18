package models

import "time"

type Loan struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	BookID     uint      `json:"book_id"`
	MemberID   uint      `json:"member_id"`
	Status     string    `json:"status"` // borrowed / returned
	LoanDate   time.Time `json:"loan_date"`
	ReturnDate time.Time `json:"return_date"`
}
