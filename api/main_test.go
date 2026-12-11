package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"crud/internal/domain"
	"crud/internal/handler"
	"crud/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestRouter(t *testing.T) (*http.ServeMux, *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	dsn := "postgres://crud_user:crud_password@localhost:5435/crud?sslmode=disable"
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("не удалось подключиться к БД: %v", err)
	}

	_, err = pool.Exec(ctx, "TRUNCATE TABLE users RESTART IDENTITY")
	if err != nil {
		t.Fatalf("не удалось очистить таблицу users: %v", err)
	}

	userRepo := repository.NewUserRepo(pool)
	userHandler := handler.NewUserHandler(userRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /users", userHandler.Create)
	mux.HandleFunc("GET /users", userHandler.Read)
	mux.HandleFunc("PUT /users/{id}", userHandler.Update)
	mux.HandleFunc("DELETE /users/{id}", userHandler.Delete)

	return mux, pool
}

func TestUserCRUD(t *testing.T) {
	mux, pool := setupTestRouter(t)
	defer pool.Close()

	var createdUserID int64

	t.Run("Create User", func(t *testing.T) {
		body := `{"email": "test@example.com", "name": "Ivan", "password": "secret"}`
		req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("ожидался статус 201, получен %d: %s", rec.Code, rec.Body.String())
		}

		var created domain.User
		if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
			t.Fatalf("ошибка декодирования ответа: %v", err)
		}

		if created.Id == 0 || created.Email != "test@example.com" {
			t.Errorf("некорректные данные созданного пользователя: %+v", created)
		}
		createdUserID = created.Id
	})

	t.Run("Read Users", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users", nil)
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("ожидался статус 200, получен %d", rec.Code)
		}

		var users []domain.User
		if err := json.NewDecoder(rec.Body).Decode(&users); err != nil {
			t.Fatalf("ошибка декодирования списка: %v", err)
		}

		if len(users) != 1 || users[0].Id != createdUserID {
			t.Errorf("ожидался 1 пользователь с ID=%d, получено: %+v", createdUserID, users)
		}
	})

	t.Run("Update User", func(t *testing.T) {
		body := `{"email": "new@example.com", "name": "Petr", "password": "newpassword"}`
		url := fmt.Sprintf("/users/%d", createdUserID)
		req := httptest.NewRequest(http.MethodPut, url, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("ожидался статус 204, получен %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("Delete User", func(t *testing.T) {
		url := fmt.Sprintf("/users/%d", createdUserID)
		req := httptest.NewRequest(http.MethodDelete, url, nil)
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("ожидался статус 204, получен %d: %s", rec.Code, rec.Body.String())
		}

		recNotFound := httptest.NewRecorder()
		mux.ServeHTTP(recNotFound, req)
		if recNotFound.Code != http.StatusNotFound {
			t.Errorf("ожидался статус 404 при повторном удалении, получен %d", recNotFound.Code)
		}
	})
}
