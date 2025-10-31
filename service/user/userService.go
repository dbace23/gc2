package usersvc

import (
	"errors"

	"library/model"
	userrepo "library/repository/user"
	"library/util/hash"
	jwtutil "library/util/jwt"
)

type Service interface {
	Register(req model.RegisterRequest) (*model.UserResponse, error)
	Login(req model.LoginRequest, jwtSecret string, ttlHours int) (*model.LoginResponse, error)
	Me(userID uint, userRole string, ur userrepo.Repo) (*model.UserResponse, []model.LoanResponse, error)
}

type service struct{ repo userrepo.Repo }

func New(repo userrepo.Repo) Service { return &service{repo} }

func (s *service) Register(req model.RegisterRequest) (*model.UserResponse, error) {
	pw, err := hash.Make(req.Password)
	if err != nil {
		return nil, err
	}
	u := &model.User{
		FirstName: req.FirstName, LastName: req.LastName,
		Email: req.Email, Address: req.Address, DateOfBirth: req.DateOfBirth,
		PasswordHash: pw,
	}
	if err := s.repo.Create(u); err != nil {
		return nil, err
	}
	return &model.UserResponse{
		ID: u.ID, FullName: u.FirstName + " " + u.LastName,
		Address: u.Address, Email: u.Email, DateOfBirth: u.DateOfBirth,
	}, nil
}

func (s *service) Login(req model.LoginRequest, jwtSecret string, ttlHours int) (*model.LoginResponse, error) {
	u, err := s.repo.ByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	if !hash.Check(u.PasswordHash, req.Password) {
		return nil, errors.New("invalid credentials")
	}
	tkn, err := jwtutil.Issue(jwtSecret, u.ID, "user", ttlHours)
	if err != nil {
		return nil, err
	}
	return &model.LoginResponse{Token: tkn}, nil
}

func (s *service) Me(userID uint, userRole string, ur userrepo.Repo) (*model.UserResponse, []model.LoanResponse, error) {
	u, loans, err := ur.WithLoans(userID)
	if err != nil {
		return nil, nil, err
	}
	resp := &model.UserResponse{
		ID: u.ID, FullName: u.FirstName + " " + u.LastName,
		Address: u.Address, Email: u.Email, DateOfBirth: u.DateOfBirth,
	}
	var lrs []model.LoanResponse
	for _, l := range loans {
		lrs = append(lrs, model.LoanResponse{
			ID: l.ID, BookID: l.BookID, Title: l.Book.Title, LoanDate: l.LoanDate, DueDate: l.DueDate,
		})
	}
	return resp, lrs, nil
}
