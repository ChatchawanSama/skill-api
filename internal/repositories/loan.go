package adaptor

import (
	"github.com/fusic/skill-api/internal/models"
	encryptor "github.com/fusic/skill-api/internal/pkg/crypto"
	"gorm.io/gorm"
)

type LoanRepository interface {
	GetByID(string)	(models.LoanApplication, error)
	Apply(models.LoanApplication) error
}

type loanRepository struct {
	db *gorm.DB
	enc encryptor.Encryptor
}

func NewLoanRepository(db *gorm.DB, enc encryptor.Encryptor) LoanRepository {
	db.AutoMigrate(&models.LoanApplication{})
	return &loanRepository{db: db, enc: enc}
}

func (r *loanRepository) GetByID(appId string) (loanApplication models.LoanApplication, err error) {
	err = r.db.First(&loanApplication, appId).Error
	return loanApplication, err
}

func (r *loanRepository) Apply(loanApp models.LoanApplication) (err error) {
	loanApp.FullName, err = r.enc.Encrypt(loanApp.FullName)
	if err != nil {
		return err
	}
	loanApp.PhoneNumber, err = r.enc.Encrypt(loanApp.PhoneNumber)
	if err != nil {
		return err
	}
	loanApp.Email, err = r.enc.Encrypt(loanApp.Email)
	if err != nil {
		return err
	}
	return 	r.db.Create(&loanApp).Error
}
// TODO: implement to support Apply, GetByID, List methods. Use MySQL database with GORM.
