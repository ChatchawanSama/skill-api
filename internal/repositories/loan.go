package adaptor

import (
	"github.com/fusic/skill-api/internal/entities"
	"github.com/fusic/skill-api/internal/models"
	"gorm.io/gorm"
)

type LoanRepository interface { // outbound port
	Apply(entities.LoanApplication) error
	GetByID(string) (entities.LoanApplication, error)
	GetAll(entities.ListLoansQuery) ([]entities.LoanApplication, int64, error)
}

type loanRepository struct {
	db *gorm.DB
}

func NewLoanRepository(db *gorm.DB) LoanRepository {
	return &loanRepository{db: db}
}

func (r *loanRepository) GetByID(appId string) (entities.LoanApplication, error) {
	var loanAppData models.LoanApplication
	if err := r.db.First(&loanAppData, "application_id = ?", appId).Error; err != nil {
		return entities.LoanApplication{}, err
	}

	loanApplication := entities.LoanApplication{
		ApplicationID: loanAppData.ApplicationID,
		FullName: loanAppData.FullName,
		MonthlyIncome: loanAppData.MonthlyIncome,
		LoanAmount: loanAppData.LoanAmount,
		LoanPurpose: loanAppData.LoanPurpose,
		Age: loanAppData.Age,
		PhoneNumber: loanAppData.PhoneNumber,
		Email: loanAppData.Email,
		Eligible: loanAppData.Eligible,
		Reason: loanAppData.Reason,
	}

	return loanApplication, nil
}
// repository รับ entity เข้ามา เพราะ service กับ repository คุยกันผ่าน entity
func (r *loanRepository) Apply(loanApp entities.LoanApplication) (err error) {
	loanAppRepo := models.LoanApplication{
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
	return r.db.Create(&loanAppRepo).Error
}

func (r *loanRepository) GetAll(q entities.ListLoansQuery) (loanApps []entities.LoanApplication, total int64, err error) {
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
