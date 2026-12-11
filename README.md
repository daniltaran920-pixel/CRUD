# Go CRUD API (PostgreSQL + pgx)

Классический REST API сервис для управления пользователями (CRUD) на языке Go. Проект демонстрирует базовую работу с реляционной базой данных без тяжелых ORM, с использованием драйвера `pgx` и контейнеризации через Docker.

## 🛠 Стек технологий

* **Язык:** Go 1.23+
* **База данных:** PostgreSQL 16
* **Драйвер БД:** [jackc/pgx](https://github.com) (v5)
* **Инфраструктура:** Docker

## 📁 Структура проекта

## 🚀 Быстрый старт

### 1. Клонирование репозитория
```bash
git clone https://github.com
cd project-name
```

### 2. Запуск PostgreSQL в Docker
Поднимите контейнер с базой данных:
```bash
docker run --name postgres-crud \
  -e POSTGRES_USER=crud \
  -e POSTGRES_PASSWORD=crud_password \
  -e POSTGRES_DB=crud \
  -p 5433:5432 \
  -d postgres:16
```

### 3. Создание таблицы в БД
Выполните SQL-скрипт для инициализации таблицы:
```bash
docker exec -i postgres-crud psql -U crud -d crud < migrations/001_init.sql
```
*(Если папки `migrations` нет, просто выполните SQL-запрос из файла `schema.sql` или напрямую через клиент БД).*

### 4. Запуск приложения
Убедитесь, что строка подключения в коде совпадает с параметрами контейнера (`postgres://crud:crud_password@localhost:5433/crud?sslmode=disable`), и запустите сервер:
```bash
go mod tidy
go run cmd/api/main.go
```
Сервер запустится по адресу `http://localhost:8080`.

---

## 📡 Примеры API-запросов

### Создать пользователя (Create)
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "secret"}'
```

### Получить всех пользователей (Read All)
```bash
curl -X GET http://localhost:8080/users
```

### Получить пользователя по ID (Read One)
```bash
curl -X GET http://localhost:8080/users/1
```

### Обновить данные пользователя (Update)
```bash
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"email": "new@example.com"}'
```

### Удалить пользователя (Delete)
```bash
curl -X DELETE http://localhost:8080/users/1
```
