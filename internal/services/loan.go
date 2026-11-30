package services

import (
	"time"

	"github.com/fusic/skill-api/internal/constants"
	"github.com/fusic/skill-api/internal/entities"
	encryptor "github.com/fusic/skill-api/internal/pkg/crypto"
	adaptor "github.com/fusic/skill-api/internal/repositories"
	"github.com/google/uuid"
)

//go:generate mockery --name LoanService --output ./mocks

type LoanService interface { // inbound port
	Apply(entities.ApplyLoanRequest) (entities.ApplyLoanResponse, error)
	GetByID(string) (entities.LoanApplicationResponse, error)
	GetAll(entities.ListLoansQueryRequest) (entities.ListLoansResponse, error)
}

type loanService struct {
	loanRepo  adaptor.LoanRepository
	encryptor encryptor.Encryptor
}

func NewLoanService(loanRepo adaptor.LoanRepository, encryptor encryptor.Encryptor) LoanService {
	return &loanService{loanRepo, encryptor}
}

func (s *loanService) Apply(request entities.ApplyLoanRequest) (response entities.ApplyLoanResponse, err error) {
	eligible, reason := checkEligibility(request)

	if request.FullName, err = s.encryptor.Encrypt(request.FullName); err != nil {
		return entities.ApplyLoanResponse{}, err
	}
	if request.PhoneNumber, err = s.encryptor.Encrypt(request.PhoneNumber); err != nil {
		return entities.ApplyLoanResponse{}, err
	}
	if request.Email, err = s.encryptor.Encrypt(request.Email); err != nil {
		return entities.ApplyLoanResponse{}, err
	}

	loanApplication := entities.LoanApplication{
		ApplicationID: uuid.NewString(),
		FullName:      request.FullName,
		MonthlyIncome: request.MonthlyIncome,
		LoanAmount:    request.LoanAmount,
		LoanPurpose:   constants.LoanPurpose(request.LoanPurpose),
		Age:           request.Age,
		PhoneNumber:   request.PhoneNumber,
		Email:         request.Email,
		Eligible:      eligible,
		Reason:        reason,
		Timestamp:     time.Now(),
	}

	if err := s.loanRepo.Create(loanApplication); err != nil {
		return entities.ApplyLoanResponse{}, err
	}

	response = entities.ApplyLoanResponse{
		ApplicationID: loanApplication.ApplicationID,
		Eligible:      loanApplication.Eligible,
		Reason:        loanApplication.Reason,
		Timestamp:     loanApplication.Timestamp,
	}

	return response, nil
}

func checkEligibility(request entities.ApplyLoanRequest) (eligible bool, reason string) {
	switch {
	case request.MonthlyIncome < constants.EligibilityMinIncome:
		reason = constants.EligibilityReasonInsufficientIncome

	case request.Age < constants.EligibilityMinAge || request.Age > constants.EligibilityMaxAge:
		reason = constants.EligibilityReasonAgeOutOfRange

	case constants.LoanPurpose(request.LoanPurpose) == constants.EligibilityUnsupportedPurpose:
		reason = constants.EligibilityReasonBusinessNotSupported

	case request.LoanAmount > request.MonthlyIncome*constants.EligibilityIncomeMultiplier:
		reason = constants.EligibilityReasonLoanAmountTooHigh

	default:
		reason = constants.EligibilityReasonEligible
	}

	eligible = reason == constants.EligibilityReasonEligible
	return eligible, reason
}

func (s *loanService) GetByID(applicationID string) (response entities.LoanApplicationResponse, err error) {
	loanApplication, err := s.loanRepo.GetByID(applicationID)
	if err != nil {
		return entities.LoanApplicationResponse{}, err
	}

	if loanApplication.FullName, err = s.encryptor.Decrypt(loanApplication.FullName); err != nil {
		return entities.LoanApplicationResponse{}, err
	}
	if loanApplication.PhoneNumber, err = s.encryptor.Decrypt(loanApplication.PhoneNumber); err != nil {
		return entities.LoanApplicationResponse{}, err
	}
	if loanApplication.Email, err = s.encryptor.Decrypt(loanApplication.Email); err != nil {
		return entities.LoanApplicationResponse{}, err
	}

	response = entities.LoanApplicationResponse{
		ApplicationID: loanApplication.ApplicationID,
		FullName:      loanApplication.FullName,
		MonthlyIncome: loanApplication.MonthlyIncome,
		LoanAmount:    loanApplication.LoanAmount,
		LoanPurpose:   string(loanApplication.LoanPurpose),
		Age:           loanApplication.Age,
		PhoneNumber:   loanApplication.PhoneNumber,
		Email:         loanApplication.Email,
		Eligible:      loanApplication.Eligible,
		Reason:        loanApplication.Reason,
		Timestamp:     loanApplication.Timestamp,
	}

	return response, nil
}

func (s *loanService) GetAll(queryReq entities.ListLoansQueryRequest) (response entities.ListLoansResponse, err error) {
	listLoanQuery := entities.ListLoansQuery{
		Page:     queryReq.Page,
		Limit:    queryReq.Limit,
		Eligible: queryReq.Eligible,
		Purpose:  queryReq.Purpose,
	}

	loanApps, total, err := s.loanRepo.List(listLoanQuery)
	if err != nil {
		return entities.ListLoansResponse{}, err
	}

	for i := range loanApps {
		fullName, err := s.encryptor.Decrypt(loanApps[i].FullName)
		if err != nil {
			return entities.ListLoansResponse{}, err
		}
		phoneNumber, err := s.encryptor.Decrypt(loanApps[i].PhoneNumber)
		if err != nil {
			return entities.ListLoansResponse{}, err
		}
		email, err := s.encryptor.Decrypt(loanApps[i].Email)
		if err != nil {
			return entities.ListLoansResponse{}, err
		}

		loanApps[i].FullName = fullName
		loanApps[i].PhoneNumber = phoneNumber
		loanApps[i].Email = email
	}

	totalPages := int((total + int64(listLoanQuery.Limit) - 1) / int64(listLoanQuery.Limit))
	return entities.ListLoansResponse{
		Applications: loanApps,
		Page:         listLoanQuery.Page,
		TotalPages:   totalPages, // (20 + 3 -1)/3 = 7
	}, nil
}

// TODO: implement. Generate UUID applicationId, evaluate eligibility rules (see PROJECT.md),
// set timestamp in Asia/Bangkok, persist via repo.Apply, return ApplyLoanResponse.
// Eligibility rules:
//   - monthlyIncome >= 10000 else ErrMonthlyIncomeLow
//   - age 20..60 else ErrAgeOutOfRange
//   - loanPurpose != "business" else ErrBusinessNotSupported
//   - loanAmount <= 12*monthlyIncome else ErrLoanAmountTooHigh
// All pass -> eligible=true, reason=ReasonEligible.

// TODO: implement. Call repo.GetByID. Return ErrLoanNotFound when missing.

// TODO: implement. Apply pagination defaults (page=1, limit=10), call repo.List,
// build ListLoansResponse with applications + page + totalPages.
