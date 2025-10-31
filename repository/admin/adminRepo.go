package adminrepo

import (
	"library/model"

	"gorm.io/gorm"
)

type Repo interface {
	AuthorsAgg() ([]model.AdminAuthorAgg, error)
	GenresAgg() ([]model.AdminGenreAgg, error)
	TopUsers(limit int) ([]model.AdminTopUser, error)
}
type repo struct{ db *gorm.DB }

func New(db *gorm.DB) Repo { return &repo{db} }

func (r *repo) AuthorsAgg() ([]model.AdminAuthorAgg, error) {
	var rows []model.AdminAuthorAgg
	err := r.db.Table("authors a").
		Select("a.id as author_id, a.first_name, a.last_name, COUNT(b.id) as book_count").
		Joins("LEFT JOIN books b ON b.author_id = a.id").
		Group("a.id, a.first_name, a.last_name").Order("book_count desc").Scan(&rows).Error
	return rows, err
}

func (r *repo) GenresAgg() ([]model.AdminGenreAgg, error) {
	var rows []model.AdminGenreAgg
	// count loans by genre via joins
	err := r.db.Table("genres g").
		Select("g.id as genre_id, g.name, COUNT(l.id) as loan_count").
		Joins("JOIN book_genres bg ON bg.genre_id = g.id").
		Joins("JOIN books b ON b.id = bg.book_id").
		Joins("LEFT JOIN loans l ON l.book_id = b.id").
		Group("g.id, g.name").Order("loan_count desc").Scan(&rows).Error
	return rows, err
}

func (r *repo) TopUsers(limit int) ([]model.AdminTopUser, error) {
	var rows []model.AdminTopUser
	err := r.db.Table("users u").
		Select("u.id as user_id, CONCAT(u.first_name,' ',u.last_name) as full_name, COUNT(l.id) as total_loans").
		Joins("LEFT JOIN loans l ON l.user_id = u.id").
		Group("u.id, full_name").Order("total_loans desc").Limit(limit).Scan(&rows).Error
	return rows, err
}
