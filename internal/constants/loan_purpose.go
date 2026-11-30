package constants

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
