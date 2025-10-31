package model

import "time"

type RegisterRequest struct {
	FirstName   string    `json:"first_name" validate:"required"`
	LastName    string    `json:"last_name" validate:"required"`
	Address     string    `json:"address" validate:"required"`
	Email       string    `json:"email" validate:"required,email"`
	Password    string    `json:"password" validate:"required,min=6"`
	DateOfBirth time.Time `json:"date_of_birth" validate:"required"`
}

type UserResponse struct {
	ID          uint      `json:"id"`
	FullName    string    `json:"full_name"`
	Address     string    `json:"address"`
	Email       string    `json:"email"`
	DateOfBirth time.Time `json:"date_of_birth"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type LoanCreateRequest struct {
	BookID   uint `json:"book_id" validate:"required"`
	Duration int  `json:"duration" validate:"required,gt=0"`
}

type LoanResponse struct {
	ID       uint      `json:"id"`
	BookID   uint      `json:"book_id"`
	Title    string    `json:"title"`
	LoanDate time.Time `json:"loan_date"`
	DueDate  time.Time `json:"due_date"`
}

type AdminAuthorAgg struct {
	AuthorID  uint   `json:"author_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	BookCount int64  `json:"book_count"`
}

type AdminGenreAgg struct {
	GenreID   uint   `json:"genre_id"`
	Name      string `json:"name"`
	LoanCount int64  `json:"loan_count"`
}

type AdminTopUser struct {
	UserID     uint   `json:"user_id"`
	FullName   string `json:"full_name"`
	TotalLoans int64  `json:"total_loans"`
}
