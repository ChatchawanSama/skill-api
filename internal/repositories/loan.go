package repositories

import (
	"github.com/fusic/skill-api/internal/entities"
	"github.com/fusic/skill-api/internal/models"
	"gorm.io/gorm"
)

type LoanRepository interface { // outbound port
	Create(entities.LoanApplication) error
	GetByID(string) (entities.LoanApplication, error)
	List(entities.ListLoansQuery) ([]entities.LoanApplication, int64, error)
}

type loanRepository struct {
	db *gorm.DB
}

func NewLoanRepository(db *gorm.DB) LoanRepository {
	return &loanRepository{db: db}
}

func (r *loanRepository) GetByID(applicationID string) (entities.LoanApplication, error) {
	var record models.LoanApplication
	if err := r.db.First(&record, "application_id = ?", applicationID).Error; err != nil {
		return entities.LoanApplication{}, err
	}

	loanApplication := entities.LoanApplication{
		ApplicationID: record.ApplicationID,
		FullName: record.FullName,
		MonthlyIncome: record.MonthlyIncome,
		LoanAmount: record.LoanAmount,
		LoanPurpose: record.LoanPurpose,
		Age: record.Age,
		PhoneNumber: record.PhoneNumber,
		Email: record.Email,
		Eligible: record.Eligible,
		Reason: record.Reason,
	}

	return loanApplication, nil
}

func (r *loanRepository) Create(loanApp entities.LoanApplication) (err error) {
	record := models.LoanApplication{
		ApplicationID: loanApp.ApplicationID,
		FullName: loanApp.FullName,
		MonthlyIncome: loanApp.MonthlyIncome,
		LoanAmount: loanApp.LoanAmount,
		LoanPurpose: loanApp.LoanPurpose,
		Age: loanApp.Age,
		PhoneNumber: loanApp.PhoneNumber,
		Email: loanApp.Email,
		Eligible: loanApp.Eligible,
		Reason: loanApp.Reason,
		Timestamp: loanApp.Timestamp,
	}
	return r.db.Create(&record).Error
}

func (r *loanRepository) List(q entities.ListLoansQuery) (loanApps []entities.LoanApplication, total int64, err error) {
	tx := r.db.Model(&models.LoanApplication{}).Session(&gorm.Session{})
	if q.Eligible != nil {
		tx = tx.Where("eligible = ?", *q.Eligible)
	}
	if q.Purpose != "" {
		tx = tx.Where("loan_purpose = ?", q.Purpose)
	}
	if err = tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (q.Page - 1) * q.Limit
	err = tx.Limit(q.Limit).Offset(offset).Find(&loanApps).Error
	return loanApps, total, err
}

// TODO: implement to support Apply, GetByID, List methods. Use MySQL database with GORM.
