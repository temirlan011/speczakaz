package service

import (
	"context"
	"speczakaz/internal/model"
	"testing"
)

type MockClientRepository struct {
	CreateCalled  bool
	GetByIDCalled bool
	GetAllCalled  bool
	UpdateCalled  bool
	DeleteCalled  bool
}

func (m *MockClientRepository) Create(
	ctx context.Context,
	client *model.Client,
) error {
	m.CreateCalled = true
	return nil
}

func (m *MockClientRepository) GetByID(ctx context.Context, id int64) (*model.Client, error) {
	m.GetByIDCalled = true
	return nil, nil
}

func (m *MockClientRepository) GetAll(ctx context.Context) ([]model.Client, error) {
	m.GetAllCalled = true
	return nil, nil
}

func (m *MockClientRepository) Update(ctx context.Context, client *model.Client) error {
	m.UpdateCalled = true
	return nil
}

func (m *MockClientRepository) Delete(ctx context.Context, id int64) error {
	m.DeleteCalled = true
	return nil
}

func TestClientService_Create(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	client := &model.Client{
		Name:  "Иван",
		Phone: "+799977764-07",
	}

	err := service.Create(context.Background(), client)

	if err != nil {
		t.Fatal(err)
	}

	if !mockRepo.CreateCalled {
		t.Fatal("Repository Create не был вызван")
	}

}

func TestClientService_Create_NilClient(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)
	var client *model.Client = nil

	err := service.Create(context.Background(), client)

	if err == nil {
		t.Fatal("Ожидалась ошибка при передаче nil")

	}

	if mockRepo.CreateCalled {
		t.Fatal("Repository не должен был вызываться")
	}
}

func TestClientService_Create_EmptyName(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	client := &model.Client{
		Name:  "",
		Phone: "+89997776407",
	}

	err := service.Create(context.Background(), client)

	if err == nil {
		t.Fatal("Ожидалась ошибка при пустом имени")
	}
	if mockRepo.CreateCalled {
		t.Fatal("Repository не должен был вызываться")
	}

}

func TestClientService_Create_EmptyPhone(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	client := &model.Client{
		Name:  "Иван",
		Phone: "",
	}

	err := service.Create(context.Background(), client)

	if err == nil {
		t.Fatal("Ожидалась ошибка при пустом телефона")
	}
	if mockRepo.CreateCalled {
		t.Fatal("Repository не должен был вызываться")
	}

}

func TestClientService_GetByID(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	_, err := service.GetByID(context.Background(), 1)

	if err != nil {
		t.Fatal(err)
	}

	if !mockRepo.GetByIDCalled {
		t.Fatal("Repository GetById не был вызван")
	}
}

func TestClientService_GetByID_ZeroID(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	_, err := service.GetByID(context.Background(), 0)

	if err == nil {
		t.Fatal("Ожидалась ошибка при некорректном ID")

	}

	if mockRepo.GetByIDCalled {
		t.Fatal("Repository GetById не был вывзан")
	}
}

func TestClientService_GetByID_NegativeID(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	_, err := service.GetByID(context.Background(), -1)

	if err == nil {
		t.Fatal("Ожидалась ошибка при некорректном ID")

	}

	if mockRepo.GetByIDCalled {
		t.Fatal("Repository GetById не был вывзан")
	}
}

func TestClientService_GetAll(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	_, err := service.GetAll(context.Background())

	if err != nil {
		t.Fatal(err)
	}

	if !mockRepo.GetAllCalled {
		t.Fatal("Repository GetById не был вызван")
	}
}

func TestClientService_Update(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	client := &model.Client{
		ID:    1,
		Name:  "Ivan",
		Phone: "+79996407",
	}

	err := service.Update(context.Background(), client)

	if err != nil {
		t.Fatal(err)
	}

	if !mockRepo.UpdateCalled {
		t.Fatal("Repository Update не был вызван")
	}
}

func TestClientService_Update_NilClient(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	var client *model.Client = nil

	err := service.Update(context.Background(), client)

	if err == nil {
		t.Fatal("Ожидалась ошибка")
	}

	if mockRepo.UpdateCalled {
		t.Fatal("Repository Update не был вызван")
	}
}

func TestClientService_Update_ZeroID(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	client := &model.Client{
		ID:    0,
		Name:  "Ivan",
		Phone: "+79996407",
	}

	err := service.Update(context.Background(), client)

	if err == nil {
		t.Fatal("Ожидалась ошибка: Id = 0")
	}

	if mockRepo.UpdateCalled {
		t.Fatal("Repository Update не был вызван")
	}
}

func TestClientService_Update_EmptyName(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	client := &model.Client{
		ID:    1,
		Name:  "",
		Phone: "+79996407",
	}

	err := service.Update(context.Background(), client)

	if err == nil {
		t.Fatal("Ожидалась ошибка: name пустой")
	}

	if mockRepo.UpdateCalled {
		t.Fatal("Repository Update не был вызван")
	}
}

func TestClientService_Update_EmptyPhone(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	client := &model.Client{
		ID:    1,
		Name:  "Ivan",
		Phone: "",
	}

	err := service.Update(context.Background(), client)

	if err == nil {
		t.Fatal("Ожидалась ошибка: phone пустой")
	}

	if mockRepo.UpdateCalled {
		t.Fatal("Repository Update не был вызван")
	}
}

func TestClientService_Delete(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	err := service.Delete(context.Background(), 1)

	if err != nil {
		t.Fatal(err)
	}

	if !mockRepo.DeleteCalled {
		t.Fatal("Repository GetById не был вызван")
	}
}

func TestClientService_Delete_ZeroID(t *testing.T) {
	mockRepo := &MockClientRepository{}
	service := NewClientService(mockRepo)

	err := service.Delete(context.Background(), 0)

	if err == nil {
		t.Fatal("Ожидалась ошибка при ID = 0")
	}

	if mockRepo.DeleteCalled {
		t.Fatal("Repository GetById не был вызван")
	}
}
