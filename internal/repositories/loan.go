package adaptor

import (
	"github.com/fusic/skill-api/internal/entities"
	"github.com/fusic/skill-api/internal/models"
	"gorm.io/gorm"
)

type LoanRepository interface { // outbound port
	Apply(entities.LoanApplication) error
	// GetByID(string) (models.LoanApplication, error)
	// GetAll(models.ListLoansQuery) ([]models.LoanApplication, int64, error)
}

type loanRepository struct {
	db *gorm.DB
}

func NewLoanRepository(db *gorm.DB) LoanRepository {
	return &loanRepository{db: db}
}

func (r *loanRepository) GetByID(appId string) (loanApplication models.LoanApplication, err error) {
	err = r.db.First(&loanApplication, "application_id = ?", appId).Error
	return loanApplication, err
}
// repository รับ entity เข้ามา เพราะ service กับ repository คุยกันผ่าน entity
func (r *loanRepository) Apply(loanApp entities.LoanApplication) (err error) {
	loanAppRepo := models.LoanApplication{
		ApplicationID: loanApp.ApplicationID(),
		FullName: loanApp.FullName(),
		MonthlyIncome: loanApp.MonthlyIncome(),
		LoanAmount: loanApp.LoanAmount(),
		LoanPurpose: loanApp.LoanPurpose(),
		Age: loanApp.Age(),
		PhoneNumber: loanApp.PhoneNumber(),
		Email: loanApp.Email(),
		Eligible: loanApp.Eligibility(),
		Reason: loanApp.Reason(),
		Timestamp: loanApp.Timestamp(),
	}
	return r.db.Create(&loanAppRepo).Error
}

func (r *loanRepository) GetAll(q models.ListLoansQuery) (loanApp []models.LoanApplication, total int64, err error) {
	tx := r.db.Model(&models.LoanApplication{}).Session(&gorm.Session{})
	if q.Eligible != nil {
		tx = tx.Where("eligible = ?", *q.Eligible)
	}
	if q.Purpose != "" {
		tx = tx.Where("loan_purpose = ?", q.Purpose)
	}
	if err = tx.Count(&total).Error; err != nil {
		return []models.LoanApplication{}, 0, err
	}
	err = tx.Limit(q.Limit).Offset((q.Page - 1) * q.Limit).Find(&loanApp).Error
	return loanApp, total, err
}

// TODO: implement to support Apply, GetByID, List methods. Use MySQL database with GORM.
