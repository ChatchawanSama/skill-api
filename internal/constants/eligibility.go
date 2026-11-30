package constants

const (
	EligibilityReasonEligible             string = "Eligible under base rules"
	EligibilityReasonInsufficientIncome   string = "Monthly income is insufficient"
	EligibilityReasonAgeOutOfRange        string = "Age not in range (must be between 20-60)"
	EligibilityReasonBusinessNotSupported string = "Business loans not supported"
	EligibilityReasonLoanAmountTooHigh    string = "Loan amount cannot exceed 12 months of income"
)

const (
	EligibilityMinIncome          float64     = 10000
	EligibilityMinAge             int         = 20
	EligibilityMaxAge             int         = 60
	EligibilityUnsupportedPurpose LoanPurpose = LoanPurposeBusiness
	EligibilityIncomeMultiplier   float64     = 12
)
