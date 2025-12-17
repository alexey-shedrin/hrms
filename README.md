# HRMS System — руководство по установке и запуску

## Предварительные требования

- Go 1.21 или выше
- PostgreSQL 12 или выше
- Git

## Структура проекта

```
HRMS/
├── config/              # Управление конфигурацией
│   └── config.go        # Загрузка настроек из YAML
├── models/              # Модели данных
│   └── employee.go      # Структуры сотрудника и ответов
├── handlers/            # HTTP-обработчики
│   ├── auth.go          # Логин/логаут
│   ├── employee.go      # Получение списка сотрудников
│   └── report.go        # Генерация отчетов
├── database/            # Работа с БД
│   ├── db.go            # Подключение и инициализация БД
│   └── queries.go       # SQL-запросы и бизнес-логика
├── migrations/          # Миграции БД
│   ├── 001_create_employees_table.sql
│   └── 002_seed_data.sql
├── public/              # Статические файлы фронтенда
│   ├── index.html       # Главная HTML-страница
│   ├── style.css        # Стили
│   └── script.js        # Логика фронтенда
├── main.go              # Точка входа приложения
├── config.yaml          # Конфигурационный файл
├── go.mod               # Описание модуля Go
└── go.sum               # Фиксация зависимостей Go
```

## Быстрый старт (Windows)

### Вариант 1: Автоматическая настройка (рекомендуется)

```powershell
# Запустить PowerShell-скрипт
./setup_db.ps1

# Или batch-скрипт
setup_db.bat
```

### Вариант 2: Ручная настройка

#### 1. Создать базу данных PostgreSQL

```bash
# Создать базу
psql -U postgres -c "CREATE DATABASE hrms_db;"

# Создать пользователя
psql -U postgres -c "CREATE USER hrms_user WITH PASSWORD 'hrms_password';"

# Выдать права
psql -U postgres -c "GRANT ALL PRIVILEGES ON DATABASE hrms_db TO hrms_user;"
```

#### 2. Выполнить миграции

```bash
# Создание таблицы
psql -U hrms_user -h localhost -d hrms_db -f migrations\001_create_employees_table.sql

# Наполнение тестовыми данными
psql -U hrms_user -h localhost -d hrms_db -f migrations\002_seed_data.sql
```

#### 3. Настроить приложение

Отредактируйте `config.yaml` под ваши параметры БД:

```yaml
database:
  host: localhost
  port: 5432
  user: hrms_user
  password: hrms_password
  dbname: hrms_db
  sslmode: disable

server:
  port: 8080
  host: 0.0.0.0
```

#### 4. Установить зависимости Go

```bash
go mod tidy
```

## Запуск приложения

### Через `go run`

```bash
go run main.go
```

### Через собранный бинарник

```bash
# Сборка
go build -o hrms.exe

# Запуск
./hrms.exe
```

Сервер поднимется на `http://localhost:8080`.

Откройте http://localhost:8080 в браузере, чтобы попасть в HRMS.

## API эндпоинты

### Аутентификация

- **POST** `/api/login` — вход по ID сотрудника и паролю
- **POST** `/api/logout` — выход текущего пользователя

### Сотрудники

- **GET** `/api/subordinates` — список подчиненных (требуется авторизация)
- **GET** `/api/employee/:id` — детали сотрудника (требуется авторизация)

### Отчеты

- **GET** `/api/report/:id` — отчет об эффективности сотрудника (требуется авторизация)

## Тестовые аккаунты

Можно использовать эти данные для проверки системы:

| Employee ID | Имя            | Пароль            | Должность        |
| ----------- | -------------- | ----------------- | ---------------- |
| 1           | John Smith     | ceo_password_123  | CEO              |
| 2           | Alice Johnson  | hr_password_123   | Head of HR       |
| 3           | Bob Williams   | it_password_123   | Head of IT       |
| 4           | Carol Davis    | hr_specialist_123 | HR Specialist    |
| 5           | David Brown    | recruiter_123     | Recruiter        |
| 6           | Emma Wilson    | dev_senior_123    | Senior Developer |
| 7           | Frank Miller   | dev_junior_123    | Junior Developer |
| 8           | Grace Lee      | devops_123        | DevOps Engineer  |
| 9           | Henry Martinez | consultant_123    | Consultant       |
| 10          | Iris Taylor    | analyst_123       | Analyst          |

## Фронтенд

Веб-интерфейс доступен по адресу `http://localhost:8080`.

### Возможности

1. **Вход** — ввод ID сотрудника и пароля
2. **Просмотр подчиненных** — список прямых подчиненных с их оценками
3. **Отчеты об эффективности** — детальные отчеты по любому подчиненному

### Формула расчета эффективности

Формула: `(Performance × 0.4) + (KPI × 0.4) + (Normalized Salary × 0.2)`

- **Performance**: вес 40% (шкала 0–5)
- **KPI**: вес 40% (шкала 0–100%)
- **Salary**: вес 20% (нормализовано к 0–100%)

## Заметки по разработке

### Добавление зависимостей

```bash
go get github.com/lib/pq              # Драйвер PostgreSQL
go get gopkg.in/yaml.v2               # Парсинг YAML
go get golang.org/x/crypto/bcrypt     # Хеширование паролей
```

### Тестирование API через curl

```bash
# Логин
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"employee_id": 1, "password": "ceo_password_123"}'

# Подчиненные (TOKEN заменить на реальный токен)
curl -X GET http://localhost:8080/api/subordinates \
  -H "Authorization: Bearer TOKEN"

# Отчет (TOKEN заменить на реальный токен)
curl -X GET http://localhost:8080/api/report/2 \
  -H "Authorization: Bearer TOKEN"
```

## Решение проблем

### Ошибка подключения к БД

- Убедитесь, что PostgreSQL запущен
- Проверьте учетные данные в `config.yaml`
- Убедитесь, что база существует: `psql -l`

### Порт уже занят

- Измените порт в `config.yaml` или используйте другой
- Либо завершите процесс, слушающий 8080: `lsof -ti:8080 | xargs kill -9`

### Проблемы с CORS в браузере

- В dev-режиме CORS открыт для всех; в продакшене настройте корректно

## Планы по улучшению

- [ ] Подключить bcrypt для хеширования паролей
- [ ] Добавить JWT-аутентификацию
- [ ] Настроить пул соединений с БД
- [ ] Добавить логирование
- [ ] Добавить email-уведомления
- [ ] Добавить аудит действий
- [ ] Реализовать ролевую модель доступа
- [ ] Добавить пагинацию списков
- [ ] Экспорт отчетов в PDF
- [ ] Валидировать входные данные
- [ ] Реализовать soft delete
- [ ] Добавить rate limiting для API

## Замечания по безопасности

⚠️ **Это dev-версия. Для продакшена обязательно:**

- Использовать надежное хеширование паролей (bcrypt)
- Применить JWT для управления сессией
- Включить HTTPS
- Корректно настроить CORS
- Добавить валидацию и санитизацию входных данных
- Ввести rate limiting
- Настроить логирование и мониторинг
- Хранить чувствительные настройки в переменных окружения
- Настроить резервные копии БД
- Обработать ошибки корректно
- Добавить security headers

## Лицензия

MIT# HRMS System - Setup and Running Guide

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- Git

## Project Structure

```
HRMS/
├── config/              # Configuration management
│   └── config.go        # Config loading from YAML
├── models/              # Data models
│   └── employee.go      # Employee struct and responses
├── handlers/            # HTTP request handlers
│   ├── auth.go          # Login/logout handlers
│   ├── employee.go      # Employee listing handlers
│   └── report.go        # Report generation handlers
├── database/            # Database operations
│   ├── db.go            # DB connection and initialization
│   └── queries.go       # SQL queries and business logic
├── migrations/          # Database migrations
│   ├── 001_create_employees_table.sql
│   └── 002_seed_data.sql
├── public/              # Frontend static files
│   ├── index.html       # Main HTML page
│   ├── style.css        # Stylesheets
│   └── script.js        # Frontend JavaScript
├── main.go              # Application entry point
├── config.yaml          # Configuration file
├── go.mod               # Go module definition
└── go.sum               # Go dependencies lock file
```

## Quick Start (Windows)

### Option 1: Automated Setup (Recommended)

```powershell
# Run the PowerShell setup script
.\setup_db.ps1

# Or batch script
setup_db.bat
```

### Option 2: Manual Setup

#### 1. Initialize PostgreSQL Database

```bash
# Create database
psql -U postgres -c "CREATE DATABASE hrms_db;"

# Create user
psql -U postgres -c "CREATE USER hrms_user WITH PASSWORD 'hrms_password';"

# Grant privileges
psql -U postgres -c "GRANT ALL PRIVILEGES ON DATABASE hrms_db TO hrms_user;"
```

#### 2. Run Migrations

```bash
# Run the table creation migration
psql -U hrms_user -h localhost -d hrms_db -f migrations\001_create_employees_table.sql

# Run the seed data migration
psql -U hrms_user -h localhost -d hrms_db -f migrations\002_seed_data.sql
```

#### 3. Configure the Application

Edit `config.yaml` to match your database settings:

```yaml
database:
  host: localhost
  port: 5432
  user: hrms_user
  password: hrms_password
  dbname: hrms_db
  sslmode: disable

server:
  port: 8080
  host: 0.0.0.0
```

#### 4. Install Go Dependencies

```bash
go mod tidy
```

## Running the Application

### With `go run`

```bash
go run main.go
```

### With compiled binary

```bash
# Build
go build -o hrms.exe

# Run
.\hrms.exe
```

The server will start on `http://localhost:8080`

Open http://localhost:8080 in your browser to access the HRMS system.

## API Endpoints

### Authentication

- **POST** `/api/login` - Login with employee ID and password
- **POST** `/api/logout` - Logout current user

### Employees

- **GET** `/api/subordinates` - Get list of subordinates (requires auth)
- **GET** `/api/employee/:id` - Get employee details (requires auth)

### Reports

- **GET** `/api/report/:id` - Get efficiency report for employee (requires auth)

## Test Accounts

You can use these accounts to test the system:

| Employee ID | Name           | Password          | Position         |
| ----------- | -------------- | ----------------- | ---------------- |
| 1           | John Smith     | ceo_password_123  | CEO              |
| 2           | Alice Johnson  | hr_password_123   | Head of HR       |
| 3           | Bob Williams   | it_password_123   | Head of IT       |
| 4           | Carol Davis    | hr_specialist_123 | HR Specialist    |
| 5           | David Brown    | recruiter_123     | Recruiter        |
| 6           | Emma Wilson    | dev_senior_123    | Senior Developer |
| 7           | Frank Miller   | dev_junior_123    | Junior Developer |
| 8           | Grace Lee      | devops_123        | DevOps Engineer  |
| 9           | Henry Martinez | consultant_123    | Consultant       |
| 10          | Iris Taylor    | analyst_123       | Analyst          |

## Frontend

Access the web interface at `http://localhost:8080`

### Features

1. **Login** - Enter employee ID and password
2. **View Subordinates** - See list of direct reports with efficiency scores
3. **Efficiency Reports** - Generate detailed efficiency reports for any subordinate

### Efficiency Score Calculation

Formula: `(Performance × 0.4) + (KPI × 0.4) + (Normalized Salary × 0.2)`

- **Performance**: Weighted 40% (0-5 scale)
- **KPI**: Weighted 40% (0-100% scale)
- **Salary**: Weighted 20% (normalized to 0-100%)

## Development Notes

### Adding Dependencies

```bash
go get github.com/lib/pq              # PostgreSQL driver
go get gopkg.in/yaml.v2               # YAML config parsing
go get golang.org/x/crypto/bcrypt     # Password hashing
```

### Testing the API with curl

```bash
# Login
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"employee_id": 1, "password": "ceo_password_123"}'

# Get subordinates (replace TOKEN with actual session token)
curl -X GET http://localhost:8080/api/subordinates \
  -H "Authorization: Bearer TOKEN"

# Get report (replace TOKEN with actual session token)
curl -X GET http://localhost:8080/api/report/2 \
  -H "Authorization: Bearer TOKEN"
```

## Troubleshooting

### Database Connection Error

- Ensure PostgreSQL is running
- Check database credentials in `config.yaml`
- Verify database exists: `psql -l`

### Port Already in Use

- Change port in `config.yaml` or run on a different port
- Or kill the process using port 8080: `lsof -ti:8080 | xargs kill -9`

### CORS Issues in Browser

- The application has CORS enabled for all origins (development)
- In production, configure CORS properly

## Future Enhancements

- [ ] Implement bcrypt password hashing
- [ ] Add JWT token authentication
- [ ] Implement database connection pooling
- [ ] Add logging
- [ ] Add email notifications
- [ ] Add audit trail
- [ ] Implement role-based access control
- [ ] Add pagination to employee lists
- [ ] Export reports to PDF
- [ ] Add data validation
- [ ] Implement soft deletes
- [ ] Add API rate limiting

## Security Notes

⚠️ **This is a development version. For production use:**

- Implement proper password hashing (bcrypt)
- Use JWT tokens for session management
- Enable HTTPS
- Configure CORS properly
- Add input validation and sanitization
- Implement rate limiting
- Add logging and monitoring
- Use environment variables for sensitive config
- Add database backups
- Implement proper error handling
- Add security headers

## License

MIT
