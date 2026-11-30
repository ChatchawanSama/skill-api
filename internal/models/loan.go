package models

import (
	"time"
	"github.com/fusic/skill-api/internal/constants"
)



type LoanApplication struct {
	ApplicationID string                `gorm:"column:application_id;primaryKey"`
	FullName      string                `gorm:"column:full_name;size:255;not null"`
	MonthlyIncome float64               `gorm:"column:monthly_income"` // gorm tag ทุกๆ column, table name, no json tag
	LoanAmount    float64               `gorm:"column:loan_amount"`
	LoanPurpose   constants.LoanPurpose `gorm:"column:loan_purpose"`
	Age           int                   `gorm:"column:age"`
	PhoneNumber   string                `gorm:"column:phone_number"`
	Email         string                `gorm:"column:email"`
	Eligible      bool                  `gorm:"column:eligible"`
	Reason        string                `gorm:"column:reason"`
	Timestamp     time.Time             `gorm:"column:timestamp"`
}


type ListLoansQuery struct {
	Page     int
	Limit    int
	Eligible *bool
	Purpose  string
}