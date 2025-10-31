package loansvc

import (
	"time"

	"library/model"
	loanrepo "library/repository/loan"
)

type Service interface {
	Create(userID uint, req model.LoanCreateRequest) (*model.LoanResponse, error)
}
type service struct{ repo loanrepo.Repo }

func New(repo loanrepo.Repo) Service { return &service{repo} }

func (s *service) Create(userID uint, req model.LoanCreateRequest) (*model.LoanResponse, error) {
	loanDate := time.Now()
	due := loanDate.AddDate(0, 0, req.Duration)
	l, err := s.repo.Create(userID, req.BookID, loanDate, due)
	if err != nil {
		return nil, err
	}
	return &model.LoanResponse{ID: l.ID, BookID: l.BookID, Title: l.Book.Title, LoanDate: l.LoanDate, DueDate: l.DueDate}, nil
}
