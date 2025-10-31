package bookrepo

import (
	"library/model"

	"gorm.io/gorm"
)

type Repo interface {
	ListAll() ([]model.Book, error)
	ListByGenre(genreID uint) ([]model.Book, error)
}
type repo struct{ db *gorm.DB }

func New(db *gorm.DB) Repo { return &repo{db} }

func (r *repo) ListAll() ([]model.Book, error) {
	var rows []model.Book
	err := r.db.Preload("Author").Preload("Genres").Find(&rows).Error
	return rows, err
}
func (r *repo) ListByGenre(genreID uint) ([]model.Book, error) {
	var rows []model.Book
	err := r.db.Joins("JOIN book_genres bg ON bg.book_id = books.id").
		Where("bg.genre_id = ?", genreID).
		Preload("Author").Preload("Genres").Find(&rows).Error
	return rows, err
}
