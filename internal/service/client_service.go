package service

import (
	"context"
	"errors"
	"speczakaz/internal/model"
	"strings"
)

type ClientRepository interface {
	Create(ctx context.Context, client *model.Client) error
	GetByID(ctx context.Context, id int64) (*model.Client, error)
	GetAll(ctx context.Context) ([]model.Client, error)
	Update(ctx context.Context, client *model.Client) error
	Delete(ctx context.Context, id int64) error
}

type ClientService struct {
	repo ClientRepository
}

func NewClientService(repo ClientRepository) *ClientService {
	return &ClientService{
		repo: repo,
	}
}

func (s *ClientService) Create(
	ctx context.Context,
	client *model.Client,
) error {

	if client == nil {
		return errors.New("client must not be nil")
	}

	client.Name = strings.TrimSpace(client.Name)
	client.Phone = strings.TrimSpace(client.Phone)

	if strings.TrimSpace(client.Name) == "" {
		return errors.New("name must not be empty")
	}

	if strings.TrimSpace(client.Phone) == "" {
		return errors.New("phone must not be empty")
	}

	return s.repo.Create(ctx, client)
}

func (s *ClientService) GetByID(
	ctx context.Context,
	id int64,
) (*model.Client, error) {
	if id <= 0 {
		return nil, errors.New("id must be greater than zero.")
	}

	return s.repo.GetByID(ctx, id)
}

func (s *ClientService) GetAll(
	ctx context.Context,
) ([]model.Client, error) {
	return s.repo.GetAll(ctx)
}

func (s *ClientService) Update(
	ctx context.Context,
	client *model.Client,
) error {
	if client == nil {
		return errors.New("client must not be nil")
	}

	if client.ID <= 0 {
		return errors.New("id must be greater than zero")
	}

	client.Name = strings.TrimSpace(client.Name)
	client.Phone = strings.TrimSpace(client.Phone)

	if strings.TrimSpace(client.Name) == "" {
		return errors.New("name must not be empty")
	}

	if strings.TrimSpace(client.Phone) == "" {
		return errors.New("phone must not be empty")
	}

	return s.repo.Update(ctx, client)

}

func (s *ClientService) Delete(
	ctx context.Context,
	id int64,
) error {
	if id <= 0 {
		return errors.New("id must be greater than zero")
	}

	return s.repo.Delete(ctx, id)
}
