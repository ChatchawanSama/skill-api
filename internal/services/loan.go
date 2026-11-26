package services

import (
	"time"
	"github.com/fusic/skill-api/internal/models"
	encryptor "github.com/fusic/skill-api/internal/pkg/crypto"
	adaptor "github.com/fusic/skill-api/internal/repositories"
	"github.com/google/uuid"
)

//go:generate mockery --name LoanService --output ./mocks

type LoanService interface {
	GetByID(string) (models.LoanApplication, error)
	Apply(models.ApplyLoanRequest) (models.ApplyLoanResponse, error)
	GetAll(models.ListLoansQuery) (models.ListLoansResponse, error)
}

type loanService struct {
	loanRepo adaptor.LoanRepository
	encryptor encryptor.Encryptor
}

func NewLoanService(loanRepo adaptor.LoanRepository, encryptor encryptor.Encryptor) LoanService {
	return &loanService{loanRepo, encryptor}
}

func (s *loanService) GetByID(applicationID string) (loanApplication models.LoanApplication, err error) {
	loanApplication, err = s.loanRepo.GetByID(applicationID)
	if err != nil {
		return models.LoanApplication{}, err
	}

	if err = s.decryptLoanSevice(&loanApplication); err != nil {
		return models.LoanApplication{}, err
	}

	return loanApplication, err
}

func (s *loanService) Apply(req models.ApplyLoanRequest) (models.ApplyLoanResponse, error) {

	app := models.LoanApplication{ // ชื่อ, ทำหลังจาก business logic
		ApplicationID: uuid.NewString(),
		FullName:      req.FullName,
		MonthlyIncome: req.MonthlyIncome,
		LoanAmount:    req.LoanAmount,
		LoanPurpose:   models.LoanPurpose(req.LoanPurpose),
		Age:           req.Age,
		PhoneNumber:   req.PhoneNumber,
		Email:         req.Email,
		Eligible:      false,
		Timestamp:     time.Now(), // ใช้ time.now ?
		Reason:        "Eligible under base rules", // folder constance, path เดียวกับ service
	}

	if req.MonthlyIncome < 10000 { // function ได้
		app.Reason = "Monthly income is insufficient" // สามารถสร้าง constance มาก่อนได้
	} else if req.Age < 20 || req.Age > 60 {
		app.Reason = "Age not in range (must be between 20-60)"
	} else if req.LoanPurpose != "business" {
		app.Reason = "Business loans not supported"
	} else if req.LoanAmount > 12*req.MonthlyIncome {
		app.Reason = "Loan amount cannot exceed 12 months of income"
	} else {
		app.Eligible = true
	}

	var err error
	if app.FullName, err = s.encryptor.Encrypt(app.FullName); err != nil { // function ได้
		return models.ApplyLoanResponse{}, err
	}
	if app.PhoneNumber, err = s.encryptor.Encrypt(app.PhoneNumber); err != nil {
		return models.ApplyLoanResponse{}, err
	}
	if app.Email, err = s.encryptor.Encrypt(app.Email); err != nil {
		return models.ApplyLoanResponse{}, err
	}

	if err := s.loanRepo.Apply(app); err != nil {
		return models.ApplyLoanResponse{}, err
	}
	
	return models.ApplyLoanResponse{
		ApplicationID: app.ApplicationID,
		Eligible:      app.Eligible,
		Reason:        app.Reason,
		Timestamp:     app.Timestamp,
		}, nil
	}
	
func (s *loanService) GetAll(q models.ListLoansQuery) (models.ListLoansResponse, error) {
	apps, total, err := s.loanRepo.GetAll(q)
	if err != nil {
		return models.ListLoansResponse{}, err
	}

	for i := range apps {
		err = s.decryptLoanSevice(&apps[i])
		if err != nil {
			return models.ListLoansResponse{}, err
		}
	}
	
	return models.ListLoansResponse{
		Applications: apps,
		Page: q.Page,
		TotalPages: int((total + int64(q.Limit) - 1) / int64(q.Limit)), // (20 + 3 -1)/3 = 7
	}, nil
}
	
func (s *loanService) decryptLoanSevice(app *models.LoanApplication) (err error) {
	if app.FullName, err = s.encryptor.Decrypt(app.FullName); err != nil {
		return err
	}
	if app.PhoneNumber, err = s.encryptor.Decrypt(app.PhoneNumber); err != nil {
		return err
	}
	if app.Email, err = s.encryptor.Decrypt(app.Email); err != nil {
		return err
	}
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
