package entities

import (
	"time"

	"github.com/fusic/skill-api/internal/constants"
	"github.com/google/uuid"
)

type ApplyLoanRequest struct { // ที่ต้องมี input ก็เพื่อทำให้สร้าง object ของ loan application ใน service
	FullName      string
	MonthlyIncome float64
	LoanAmount    float64
	LoanPurpose   constants.LoanPurpose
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
	applicationID string
	fullName      string
	monthlyIncome float64
	loanAmount    float64
	loanPurpose   constants.LoanPurpose
	age           int
	phoneNumber   string
	email         string
	eligible      bool
	reason        string
	timestamp     time.Time
}

func NewLoanApplication(
	fullName string,
	monthlyIncome float64,
	loanAmount float64,
	loanPurpose constants.LoanPurpose,
	age int,
	phoneNumber string,
	email string,
) LoanApplication {
	loanApp := LoanApplication{
		applicationID: uuid.NewString(),
		fullName:      fullName,
		monthlyIncome: monthlyIncome,
		loanAmount:    loanAmount,
		loanPurpose:   loanPurpose,
		age:           age,
		phoneNumber:   phoneNumber,
		email:         email,
		timestamp:     time.Now(),
	}
	
	loanApp.UpdateEligibility()
	return loanApp
}

func (e *LoanApplication) UpdateEligibility() {
	switch {
	case e.monthlyIncome < constants.EligibilityMinIncome:
		e.reason = constants.EligibilityReasonInsufficientIncome

	case e.age < constants.EligibilityMinAge || e.age > constants.EligibilityMaxAge:
		e.reason = constants.EligibilityReasonAgeOutOfRange

	case e.loanPurpose == constants.EligibilityUnsupportedPurpose:
		e.reason = constants.EligibilityReasonBusinessNotSupported

	case e.loanAmount > e.monthlyIncome*constants.EligibilityIncomeMultiplier:
		e.reason = constants.EligibilityReasonLoanAmountTooHigh

	default:
		e.reason = constants.EligibilityReasonEligible
	}

	e.eligible = e.reason == constants.EligibilityReasonEligible
}

func (e *LoanApplication) ApplicationID() string {
	return e.applicationID
}

func (e *LoanApplication) FullName() string {
	return e.fullName
}

func (e *LoanApplication) SetFullName(fullName string) {
	e.fullName = fullName
}

func (e *LoanApplication) MonthlyIncome() float64 {
	return e.monthlyIncome
}

func (e *LoanApplication) SetMonthlyIncome(monthlyIncome float64) {
	e.monthlyIncome = monthlyIncome
	e.UpdateEligibility()
}

func (e *LoanApplication) LoanAmount() float64 {
	return e.loanAmount
}

func (e *LoanApplication) SetLoanAmount(loanAmount float64) {
	e.loanAmount = loanAmount
	e.UpdateEligibility()
}

func (e *LoanApplication) LoanPurpose() constants.LoanPurpose {
	return e.loanPurpose
}

func (e *LoanApplication) SetLoanPurpose(loanPurpose constants.LoanPurpose) {
	e.loanPurpose = loanPurpose
	e.UpdateEligibility()
}

func (e *LoanApplication) Age() int {
	return e.age
}

func (e *LoanApplication) SetAge(age int) {
	e.age = age
	e.UpdateEligibility()
}

func (e *LoanApplication) PhoneNumber() string {
	return e.phoneNumber
}

func (e *LoanApplication) SetPhoneNumber(phoneNumber string) {
	e.phoneNumber = phoneNumber
}

func (e *LoanApplication) Email() string {
	return e.email
}

func (e *LoanApplication) SetEmail(email string) {
	e.email = email
}

func (e *LoanApplication) Eligibility() bool {
	return e.eligible
}

func (e *LoanApplication) Reason() string {
	return e.reason
}

func (e *LoanApplication) Timestamp() time.Time {
	return e.timestamp
}