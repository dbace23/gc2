package booksvc

import (
	"strconv"

	"library/model"
	bookrepo "library/repository/book"
)

type Service interface {
	List(genreParam string) ([]model.Book, error)
}
type service struct{ repo bookrepo.Repo }

func New(repo bookrepo.Repo) Service { return &service{repo} }

func (s *service) List(genreParam string) ([]model.Book, error) {
	if genreParam == "" {
		return s.repo.ListAll()
	}
	id, err := strconv.Atoi(genreParam)
	if err != nil {
		return s.repo.ListAll()
	}
	return s.repo.ListByGenre(uint(id))
}
