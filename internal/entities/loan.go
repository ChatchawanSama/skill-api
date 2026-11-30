package entities

import (
	"time"

	"github.com/fusic/skill-api/internal/constants"
)

type ApplyLoanRequest struct { // ที่ต้องมี input ก็เพื่อทำให้สร้าง object ของ loan application ใน service
	FullName      string
	MonthlyIncome float64
	LoanAmount    float64
	LoanPurpose   string
	Age           int
	PhoneNumber   string
	Email         string
}

type ApplyLoanResponse struct {
	ApplicationID string
	Eligible      bool
	Reason        string
	Timestamp     time.Time
}

type LoanApplication struct {
	ApplicationID string
	FullName      string
	MonthlyIncome float64
	LoanAmount    float64
	LoanPurpose   constants.LoanPurpose
	Age           int
	PhoneNumber   string
	Email         string
	Eligible      bool
	Reason        string
	Timestamp     time.Time
}

type LoanApplicationResponse struct {
	ApplicationID string
	FullName      string
	MonthlyIncome float64
	LoanAmount    float64
	LoanPurpose   string
	Age           int
	PhoneNumber   string
	Email         string
	Eligible      bool
	Reason        string
	Timestamp     time.Time
}

type ListLoansQueryRequest struct {
	Page     int
	Limit    int
	Eligible *bool
	Purpose  string
}

type ListLoansQuery struct {
	Page     int
	Limit    int
	Eligible *bool
	Purpose  string
}

type ListLoansResponse struct {
	Applications []LoanApplication
	Page         int
	TotalPages   int
}
