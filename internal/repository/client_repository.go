package repository

import (
	"context"
	"errors"
	"fmt"
	"speczakaz/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Отвечает за работу с данными клиента в PostgreSQL
type ClientRepository struct {
	db *pgxpool.Pool
}

// Создает новый экземпляр ClientRepository
func NewClientRepository(db *pgxpool.Pool) *ClientRepository {
	return &ClientRepository{
		db: db,
	}
}

func (r *ClientRepository) Create(
	ctx context.Context,
	client *model.Client,
) error {
	query := `
		INSERT INTO clients (name, email, phone)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		client.Name,
		client.Email,
		client.Phone,
	).Scan(
		&client.ID,
		&client.CreatedAt,
		&client.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("ошибка при добавлении клиента: %w", err)
	}

	return nil
}

func (r *ClientRepository) GetByID(
	ctx context.Context,
	id int64,
) (*model.Client, error) {
	query := `
	SELECT id, name, phone, email, created_at, updated_at
	FROM clients
	WHERE id = $1
	`

	client := &model.Client{}

	err := r.db.QueryRow(
		ctx,
		query,
		id,
	).Scan(
		&client.ID,
		&client.Name,
		&client.Phone,
		&client.Email,
		&client.CreatedAt,
		&client.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("клиент с ID %d не найден: %w", id, err)
	}

	if err != nil {
		return nil, fmt.Errorf("ошибка при получении клиента с ID %d: %w", id, err)
	}

	return client, nil
}

func (r *ClientRepository) GetAll(ctx context.Context) ([]model.Client, error) {
	query := `
	SELECT id, name, phone, email, created_at, updated_at
	FROM clients
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var clients []model.Client

	for rows.Next() {
		var client model.Client

		if err := rows.Scan(
			&client.ID,
			&client.Name,
			&client.Phone,
			&client.Email,
			&client.CreatedAt,
			&client.UpdatedAt,
		); err != nil {
			return nil, err
		}
		clients = append(clients, client)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return clients, nil
}

func (r *ClientRepository) Update(
	ctx context.Context,
	client *model.Client,
) error {
	query := `
	UPDATE clients 
	SET 
		name = $1, 
		phone = $2,
		email = $3,
		updated_at = NOW()
	WHERE id = $4
	`

	tag, err := r.db.Exec(
		ctx,
		query,
		client.Name,
		client.Phone,
		client.Email,
		client.ID,
	)
	if err != nil {
		return fmt.Errorf("ошибка при обновлении клиента: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("клиент с ID %d не найден", client.ID)
	}

	return nil

}

func (r *ClientRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	query := `
	DELETE FROM clients
	WHERE id = $1
	`

	tag, err := r.db.Exec(
		ctx,
		query,
		id,
	)
	if err != nil {
		return fmt.Errorf("ошибка при удалении клиента: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("клиент с ID %d не найден, RowsAffected: %d", id, tag.RowsAffected())
	}

	fmt.Println("Удалено строк:", tag.RowsAffected())

	return nil
}
