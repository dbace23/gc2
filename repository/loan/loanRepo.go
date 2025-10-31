package loanrepo

import (
	"time"

	"library/model"

	"gorm.io/gorm"
)

type Repo interface {
	Create(userID, bookID uint, loanDate, dueDate time.Time) (*model.Loan, error)
}
type repo struct{ db *gorm.DB }

func New(db *gorm.DB) Repo { return &repo{db} }

func (r *repo) Create(userID, bookID uint, loanDate, dueDate time.Time) (*model.Loan, error) {
	l := model.Loan{UserID: userID, BookID: bookID, LoanDate: loanDate, DueDate: dueDate}
	return &l, r.db.Create(&l).Error
}
