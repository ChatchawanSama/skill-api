package services

import (
	"github.com/fusic/skill-api/internal/entities"
	encryptor "github.com/fusic/skill-api/internal/pkg/crypto"
	adaptor "github.com/fusic/skill-api/internal/repositories"
)

//go:generate mockery --name LoanService --output ./mocks

type LoanService interface { // inbound port
	Apply(entities.ApplyLoanRequest) (entities.ApplyLoanResponse, error)
	// GetByID(string) (models.LoanApplication, error)
	// GetAll(dto.ListLoansQuery) (dto.ListLoansResponse, error)
}

type loanService struct {
	loanRepo adaptor.LoanRepository
	encryptor encryptor.Encryptor
}

func NewLoanService(loanRepo adaptor.LoanRepository, encryptor encryptor.Encryptor) LoanService {
	return &loanService{loanRepo, encryptor}
}


func (s *loanService) Apply(request entities.ApplyLoanRequest) (entities.ApplyLoanResponse, error) {
	loanApplication := entities.NewLoanApplication(
		request.FullName,
		request.MonthlyIncome,
		request.LoanAmount,
		request.LoanPurpose,
		request.Age,
		request.PhoneNumber,
		request.Email,
	)
	
	if err := s.encryptLoan(&loanApplication); err != nil {
		return entities.ApplyLoanResponse{}, err
	}
	
	if err := s.loanRepo.Apply(loanApplication); err != nil {
		return entities.ApplyLoanResponse{}, err
	}

	return entities.ApplyLoanResponse{
		ApplicationID: loanApplication.ApplicationID(),
		Eligible: loanApplication.Eligibility(),
		Reason: loanApplication.Reason(),
		Timestamp: loanApplication.Timestamp(),
	}, nil
}

// func (s *loanService) GetByID(applicationID string) (loanApplication models.LoanApplication, err error) {
// 	loanApplication, err = s.loanRepo.GetByID(applicationID)
// 	if err != nil {
// 		return models.LoanApplication{}, err
// 	}

// 	if err = s.decryptLoanSevice(&loanApplication); err != nil {
// 		return models.LoanApplication{}, err
// 	}

// 	return loanApplication, err
// }

// func (s *loanService) GetAll(q dto.ListLoansQuery) (dto.ListLoansResponse, error) {
// 	apps, total, err := s.loanRepo.GetAll(q)
// 	if err != nil {
// 		return dto.ListLoansResponse{}, err
// 	}
	
// 	for i := range apps {
// 		err = s.decryptLoanSevice(&apps[i])
// 		if err != nil {
// 			return dto.ListLoansResponse{}, err
// 		}
// 	}
	
// 	return dto.ListLoansResponse{
// 		Applications: apps,
// 		Page: q.Page,
// 		TotalPages: int((total + int64(q.Limit) - 1) / int64(q.Limit)), // (20 + 3 -1)/3 = 7
// 		}, nil
// 	}
	
func (s *loanService) encryptLoan(loanApplication *entities.LoanApplication) (err error) {
	var fullName, phoneNumber, email string 
	if fullName, err = s.encryptor.Encrypt(loanApplication.FullName()); err != nil { // function ได้
		return err
	}
	if phoneNumber, err = s.encryptor.Encrypt(loanApplication.PhoneNumber()); err != nil {
		return err
	}
	if email, err = s.encryptor.Encrypt(loanApplication.Email()); err != nil {
		return err
	}
	
	loanApplication.SetFullName(fullName)
	loanApplication.SetPhoneNumber(phoneNumber)
	loanApplication.SetEmail(email)
	return nil
}
	
func (s *loanService) decryptLoanSevice(app *entities.LoanApplication) (err error) {
		var fullName, phoneNumber, email string 
	if fullName, err = s.encryptor.Decrypt(app.FullName()); err != nil {
		return err
	}
	if phoneNumber, err = s.encryptor.Decrypt(app.PhoneNumber()); err != nil {
		return err
	}
	if email, err = s.encryptor.Decrypt(app.Email()); err != nil {
		return err
	}
	app.SetFullName(fullName)
	app.SetPhoneNumber(phoneNumber)
	app.SetEmail(email)
	return nil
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
