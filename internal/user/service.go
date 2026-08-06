package user

import (
	"context"
	"errors"
)


type Service interface {
	Register(ctx context.Context, name, email string) (*User, error)
	Get(ctx context.Context, id int64) (*User, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Register(ctx context.Context, name, email string) (*User, error) {
	if name == "" || email == "" {
		return nil, errors.New("name and email required")
	}
	u := &User{Name: name, Email: email}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *service) Get(ctx context.Context, id int64) (*User, error) {
	return s.repo.GetByID(ctx, id)
}