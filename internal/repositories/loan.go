package adaptor

import (
	"github.com/fusic/skill-api/internal/models"
	"gorm.io/gorm"
)

type LoanRepository interface {
	GetByID(string) (models.LoanApplication, error)
	Apply(models.LoanApplication) error
	GetAll(models.ListLoansQuery) ([]models.LoanApplication, int64, error)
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

func (r *loanRepository) Apply(loanApp models.LoanApplication) (err error) {

	return r.db.Create(&loanApp).Error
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
