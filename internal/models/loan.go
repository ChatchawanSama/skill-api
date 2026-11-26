package models

import "time"

type LoanPurpose string

const (
	LoanPurposeEducation LoanPurpose = "education"
	LoanPurposeHome      LoanPurpose = "home"
	LoanPurposeCar       LoanPurpose = "car"
	LoanPurposeBusiness  LoanPurpose = "business"
	LoanPurposePersonal  LoanPurpose = "personal"
)

func ValidLoanPurposes() []LoanPurpose {
	return []LoanPurpose{
		LoanPurposeEducation,
		LoanPurposeHome,
		LoanPurposeCar,
		LoanPurposeBusiness,
		LoanPurposePersonal,
	}
}

type ApplyLoanRequest struct {
	FullName      string  `json:"fullName" validate:"required,min=2,max=255"`
	MonthlyIncome float64 `json:"monthlyIncome" validate:"required,gte=5000,lte=5000000"`
	LoanAmount    float64 `json:"loanAmount" validate:"required,gte=1000,lte=5000000"`
	LoanPurpose   string  `json:"loanPurpose" validate:"required,loan_purpose"`
	Age           int     `json:"age" validate:"required,gt=0"`
	PhoneNumber   string  `json:"phoneNumber" validate:"required,numeric,len=10,startswith=0"`
	Email         string  `json:"email" validate:"required,email"`
}

type LoanApplication struct {
	ApplicationID string      `json:"applicationId" gorm:"primaryKey"`
	FullName      string      `json:"fullName" gorm:"size:255;not null"`
	MonthlyIncome float64     `json:"monthlyIncome"`
	LoanAmount    float64     `json:"loanAmount"`
	LoanPurpose   LoanPurpose `json:"loanPurpose"`
	Age           int         `json:"age"`
	PhoneNumber   string      `json:"phoneNumber"`
	Email         string      `json:"email"`
	Eligible      bool        `json:"eligible"`
	Reason        string      `json:"reason"`
	Timestamp     time.Time   `json:"timestamp"`
}

type ApplyLoanResponse struct {
	ApplicationID string    `json:"applicationId"`
	Eligible      bool      `json:"eligible"`
	Reason        string    `json:"reason"`
	Timestamp     time.Time `json:"timestamp"`
}

type ListLoansResponse struct {
	Applications []LoanApplication `json:"applications"`
	Page         int               `json:"page"`
	TotalPages   int               `json:"totalPages"`
}

type ListLoansQuery struct {
	Page     int    `query:"page" validate:"gte=1"`
	Limit    int    `query:"limit" validate:"gte=1"`
	Eligible *bool  `query:"eligible" validate:"omitempty"`
	Purpose  string `query:"purpose" validate:"omitempty,loan_purpose"` // onitempty คือ ถ้า data ที่เข้ามาเป็นค่าว่าง จะไม่ validate ต่อ
}
