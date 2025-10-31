package userrepo

import (
	"library/model"

	"gorm.io/gorm"
)

type Repo interface {
	ByEmail(email string) (*model.User, error)
	Create(u *model.User) error
	WithLoans(userID uint) (*model.User, []model.Loan, error)
}
type repo struct{ db *gorm.DB }

func New(db *gorm.DB) Repo { return &repo{db} }

func (r *repo) ByEmail(email string) (*model.User, error) {
	var u model.User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}
func (r *repo) Create(u *model.User) error { return r.db.Create(u).Error }

func (r *repo) WithLoans(userID uint) (*model.User, []model.Loan, error) {
	var u model.User
	if err := r.db.First(&u, userID).Error; err != nil {
		return nil, nil, err
	}
	var loans []model.Loan
	err := r.db.Preload("Book").Where("user_id = ?", userID).Order("loan_date desc").Find(&loans).Error
	return &u, loans, err
}
