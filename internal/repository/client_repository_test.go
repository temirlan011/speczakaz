package repository

import (
	"context"
	"errors"
	"speczakaz/internal/config"
	"speczakaz/internal/model"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func TestClientRepository_Create(t *testing.T) {
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := config.ConnectDB(ctx)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	repo := NewClientRepository(pool)

	client := model.Client{
		Name:  "Иван",
		Phone: "+79997776407",
		Email: nil,
	}

	err = repo.Create(ctx, &client)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)

		defer cancel()

		_, err := pool.Exec(
			cleanupCtx,
			"DELETE FROM clients WHERE id = $1",
			client.ID)
		if err != nil {
			t.Errorf("Не удалось удалить тестового клиента: %v", err)
		}
	})

	if client.ID <= 0 {
		t.Errorf("Ожидался положительный ID, получили %d", client.ID)
	}

	if client.CreatedAt.IsZero() {
		t.Error("CreatedAt не был заполнен")
	}

	if client.UpdatedAt.IsZero() {
		t.Error("UpdatedAt не был заполнен")
	}

}

func TestClientRepository_GetByID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := config.ConnectDB(ctx)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	repo := NewClientRepository(pool)

	client := model.Client{
		Name:  "Иван",
		Phone: "+79997776407",
		Email: nil,
	}

	err = repo.Create(ctx, &client)
	if err != nil {
		t.Fatal(err)
	}

	foundClient, err := repo.GetByID(ctx, client.ID)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)

		defer cancel()

		_, err := pool.Exec(
			cleanupCtx,
			"DELETE FROM clients WHERE id = $1",
			client.ID)
		if err != nil {
			t.Errorf("Не удалось удалить тестового клиента: %v", err)
		}
	})

	if foundClient == nil {
		t.Fatal("Ожидался клиент, но получил nil")
	}

	if foundClient.ID != client.ID {
		t.Errorf("Ожидался ID %d, получили %d", client.ID, foundClient.ID)
	}

	if foundClient.Name != client.Name {
		t.Errorf("Ожидался Name %s, получили %s", client.Name, foundClient.Name)
	}

	if foundClient.Phone != client.Phone {
		t.Errorf("Ожидался Phone %s, получили %s", client.Phone, foundClient.Phone)
	}

	if foundClient.Email != nil {
		t.Errorf("Ожидался Email nil, получили %v", *foundClient.Email)
	}

}

func TestClientRepository_GetAll(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := config.ConnectDB(ctx)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	repo := NewClientRepository(pool)

	client := model.Client{
		Name:  "Иван",
		Phone: "+79997776407",
		Email: nil,
	}

	err = repo.Create(ctx, &client)
	if err != nil {
		t.Fatal(err)
	}

	allClient, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_, err := pool.Exec(
			cleanupCtx,
			"DELETE FROM clients WHERE id = $1",
			client.ID,
		)
		if err != nil {
			t.Errorf("Не удалось удалить тестового клиента: %v", err)
		}
	})

	if len(allClient) < 1 {
		t.Fatal("Ожидался хотя бы один клиент")
	}

	found := false

	for _, c := range allClient {
		if c.ID == client.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("Созданный клиент не найден в списке")
	}
}

func TestClientRepository_Update(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := config.ConnectDB(ctx)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	repo := NewClientRepository(pool)

	client := model.Client{
		Name:  "Иван",
		Phone: "+79997776407",
		Email: nil,
	}

	err = repo.Create(ctx, &client)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_, err := pool.Exec(
			cleanupCtx,
			"DELETE FROM clients WHERE id = $1",
			client.ID,
		)
		if err != nil {
			t.Errorf("Не удалось удалить тестового клиента: %v", err)
		}
	})

	client.Name = "Петр"
	client.Phone = "+79990000000"

	err = repo.Update(ctx, &client)
	if err != nil {
		t.Fatal(err)
	}

	updateClient, err := repo.GetByID(ctx, client.ID)
	if err != nil {
		t.Fatal(err)
	}

	if updateClient.Name != "Петр" {
		t.Errorf("Ожидалось имя Петр, получили %s", updateClient.Name)
	}

	if updateClient.Phone != "+79990000000" {
		t.Errorf("Ожидался телефон 79990000000, получили %s", updateClient.Phone)
	}
}

func TestClientRepository_Delete(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := config.ConnectDB(ctx)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	repo := NewClientRepository(pool)

	client := model.Client{
		Name:  "Иван",
		Phone: "+79997776407",
		Email: nil,
	}

	err = repo.Create(ctx, &client)
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Delete(ctx, client.ID)
	if err != nil {
		t.Fatal(err)
	}

	deletedClient, err := repo.GetByID(ctx, client.ID)

	if deletedClient != nil {
		t.Fatal("Ожидалось отсутствие клиента после удаления")
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("Ожидалась ошибка pgx.ErrNoRows, получили: %v", err)
	}

	err = repo.Delete(ctx, client.ID)
	if err == nil {
		t.Fatal("Ожидалась ошибка при удалении несуществующего клиента")
	}

}
