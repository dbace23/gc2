package adminsvc

import (
	"library/model"
	adminrepo "library/repository/admin"
)

type Service interface {
	Authors() ([]model.AdminAuthorAgg, error)
	Genres() ([]model.AdminGenreAgg, error)
	TopUsers() ([]model.AdminTopUser, error)
}
type service struct{ repo adminrepo.Repo }

func New(repo adminrepo.Repo) Service                       { return &service{repo} }
func (s *service) Authors() ([]model.AdminAuthorAgg, error) { return s.repo.AuthorsAgg() }
func (s *service) Genres() ([]model.AdminGenreAgg, error)   { return s.repo.GenresAgg() }
func (s *service) TopUsers() ([]model.AdminTopUser, error)  { return s.repo.TopUsers(5) }
