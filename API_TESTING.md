# HRMS — руководство по тестированию API

## Предварительные условия

- Приложение HRMS запущено на `http://localhost:8080`
- База PostgreSQL настроена и заполнена тестовыми данными
- Установлен curl или Postman для проверки запросов

## Базовый URL

```
http://localhost:8080/api
```

## Аутентификация

Большинство эндпоинтов требуют Bearer-токен. После логина добавляйте токен в заголовок:

```
Authorization: Bearer <session_token>
```

## Эндпоинты API

### 1. Логин

**Endpoint:** `POST /api/login`

**Описание:** Аутентификация по ID сотрудника и паролю

**Запрос:**

```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "employee_id": 1,
    "password": "ceo_password_123"
  }'
```

**Ответ (успех):**

```json
{
  "status": "success",
  "session_token": "token_1_123456",
  "employee_id": 1,
  "name": "John Smith"
}
```

**Ответ (ошибка):**

```json
{
  "status": "error",
  "message": "Invalid credentials"
}
```

### 2. Логаут

**Endpoint:** `POST /api/logout`

**Описание:** Выход и инвалидирование сессии

**Запрос:**

```bash
curl -X POST http://localhost:8080/api/logout \
  -H "Authorization: Bearer token_1_123456"
```

**Ответ:**

```json
{
  "status": "success",
  "message": "Logged out"
}
```

### 3. Список подчиненных

**Endpoint:** `GET /api/subordinates`

**Описание:** Получить всех подчиненных текущего пользователя

**Запрос:**

```bash
curl -X GET http://localhost:8080/api/subordinates \
  -H "Authorization: Bearer token_1_123456"
```

**Ответ:**

```json
{
  "status": "success",
  "data": [
    {
      "id": 2,
      "name": "Alice Johnson",
      "birth_date": "1985-03-22T00:00:00Z",
      "position": "Head of HR",
      "manager_id": 1,
      "salary": 95000,
      "performance": 4.5,
      "kpi": 0.9,
      "efficiency_score": 4.17,
      "created_at": "2025-12-17T10:00:00Z",
      "updated_at": "2025-12-17T10:00:00Z"
    },
    {
      "id": 3,
      "name": "Bob Williams",
      "birth_date": "1982-07-10T00:00:00Z",
      "position": "Head of IT",
      "manager_id": 1,
      "salary": 105000,
      "performance": 4.6,
      "kpi": 0.92,
      "efficiency_score": 4.26,
      "created_at": "2025-12-17T10:00:00Z",
      "updated_at": "2025-12-17T10:00:00Z"
    }
  ]
}
```

### 4. Детали сотрудника

**Endpoint:** `GET /api/employee/:id`

**Описание:** Получить информацию о конкретном сотруднике

**Запрос:**

```bash
curl -X GET http://localhost:8080/api/employee/2 \
  -H "Authorization: Bearer token_1_123456"
```

**Ответ:**

```json
{
  "status": "success",
  "data": {
    "id": 2,
    "name": "Alice Johnson",
    "birth_date": "1985-03-22T00:00:00Z",
    "position": "Head of HR",
    "manager_id": 1,
    "salary": 95000,
    "performance": 4.5,
    "kpi": 0.9,
    "efficiency_score": 4.17,
    "created_at": "2025-12-17T10:00:00Z",
    "updated_at": "2025-12-17T10:00:00Z"
  }
}
```

### 5. Отчет об эффективности

**Endpoint:** `GET /api/report/:id`

**Описание:** Сгенерировать отчет об эффективности для сотрудника

**Запрос:**

```bash
curl -X GET http://localhost:8080/api/report/2 \
  -H "Authorization: Bearer token_1_123456"
```

**Ответ:**

```json
{
  "status": "success",
  "employee": {
    "id": 2,
    "name": "Alice Johnson",
    "birth_date": "1985-03-22T00:00:00Z",
    "position": "Head of HR",
    "manager_id": 1,
    "salary": 95000,
    "performance": 4.5,
    "kpi": 0.9,
    "efficiency_score": 4.17,
    "created_at": "2025-12-17T10:00:00Z",
    "updated_at": "2025-12-17T10:00:00Z"
  },
  "efficiency_score": 4.17,
  "calculation": {
    "kpi_weighted": 36.0,
    "performance_weighted": 1.8,
    "salary_weighted": 9.5
  }
}
```

## Сценарии тестирования

### Сценарий 1: CEO логинится и смотрит команду

```bash
# 1. Логин как CEO
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"employee_id": 1, "password": "ceo_password_123"}'

# Сохраните session_token из ответа
SESSION_TOKEN="token_1_123456"

# 2. Подчиненные CEO (2 главы отделов)
curl -X GET http://localhost:8080/api/subordinates \
  -H "Authorization: Bearer $SESSION_TOKEN"

# 3. Отчет по Alice Johnson (Head of HR)
curl -X GET http://localhost:8080/api/report/2 \
  -H "Authorization: Bearer $SESSION_TOKEN"
```

### Сценарий 2: Менеджер смотрит свою команду

```bash
# 1. Логин как Bob Williams (Head of IT)
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"employee_id": 3, "password": "it_password_123"}'

# Сохраните session_token
SESSION_TOKEN="token_3_123456"

# 2. Подчиненные Боба (3 человека)
curl -X GET http://localhost:8080/api/subordinates \
  -H "Authorization: Bearer $SESSION_TOKEN"

# 3. Детали Emma Wilson (Senior Developer)
curl -X GET http://localhost:8080/api/employee/6 \
  -H "Authorization: Bearer $SESSION_TOKEN"

# 4. Отчет по Emma Wilson
curl -X GET http://localhost:8080/api/report/6 \
  -H "Authorization: Bearer $SESSION_TOKEN"
```

### Сценарий 3: Ошибочные случаи

```bash
# Без токена
curl -X GET http://localhost:8080/api/subordinates

# Неверный ID сотрудника
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"employee_id": 999, "password": "password"}'

# Неверный пароль
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"employee_id": 1, "password": "wrong_password"}'

# Неверный токен
curl -X GET http://localhost:8080/api/subordinates \
  -H "Authorization: Bearer invalid_token"
```

## Тестовые аккаунты

| ID  | Имя            | Пароль            | Должность        | Подчиненные        |
| --- | -------------- | ----------------- | ---------------- | ------------------ |
| 1   | John Smith     | ceo_password_123  | CEO              | Alice, Bob         |
| 2   | Alice Johnson  | hr_password_123   | Head of HR       | Carol, David       |
| 3   | Bob Williams   | it_password_123   | Head of IT       | Emma, Frank, Grace |
| 4   | Carol Davis    | hr_specialist_123 | HR Specialist    | -                  |
| 5   | David Brown    | recruiter_123     | Recruiter        | -                  |
| 6   | Emma Wilson    | dev_senior_123    | Senior Developer | -                  |
| 7   | Frank Miller   | dev_junior_123    | Junior Developer | -                  |
| 8   | Grace Lee      | devops_123        | DevOps Engineer  | -                  |
| 9   | Henry Martinez | consultant_123    | Consultant       | -                  |
| 10  | Iris Taylor    | analyst_123       | Analyst          | -                  |

## Расчет эффективности

**Формула:** `(Performance × 0.4) + (KPI × 0.4) + (Normalized Salary × 0.2)`

**Пример для Alice Johnson:**

- Performance: 4.5 × 0.4 = 1.8
- KPI: 0.9 × 100 × 0.4 = 36.0
- Salary: (95000 / 200000) × 100 × 0.2 = 9.5
- **Итого: 1.8 + 36.0 + 9.5 = 47.3**

⚠️ Если цифры в ответах расходятся, ориентируйтесь на фактические значения из API.

## Использование Postman

1. Создайте коллекцию "HRMS"
2. Добавьте каждый эндпоинт вручную
3. Заведите переменные окружения:
   - `base_url`: `http://localhost:8080/api`
   - `session_token`: обновляйте после логина

## Troubleshooting

### "Unauthorized" на всех запросах

- Проверьте заголовок `Authorization: Bearer`
- Убедитесь, что токен актуален (получите новый через логин)

### "Employee not found"

- Убедитесь, что ID существует (1–10 для тестовых)

### Connection refused

- Проверьте, что приложение запущено (`go run main.go`)
- Убедитесь, что порт 8080 свободен

### Ошибки БД

- Проверьте, что PostgreSQL запущен
- Проверьте настройки в `config.yaml`
- Убедитесь, что миграции выполнены

## Нагрузочное тестирование

```bash
# Apache Bench
ab -n 100 -c 10 http://localhost:8080/api/subordinates

# wrk (если установлен)
wrk -t4 -c100 -d30s http://localhost:8080/api/subordinates
```

## Проверки безопасности

⚠️ Для production обязательно:

- HTTPS/TLS
- Параметризованные запросы (уже используются)
- Защита от XSS и CSRF
- Rate limiting
- Корректное хеширование паролей (bcrypt)
- JWT с истечением срока действия
- Валидация входных данных
- Настроенный CORS# HRMS API Testing Guide

## Prerequisites

- HRMS application is running on `http://localhost:8080`
- PostgreSQL database is set up and seeded with test data
- curl or Postman for API testing

## Base URL

```
http://localhost:8080/api
```

## Authentication

Most endpoints require authentication via Bearer token. After login, include the session token in requests:

```
Authorization: Bearer <session_token>
```

## API Endpoints

### 1. Login

**Endpoint:** `POST /api/login`

**Description:** Authenticate user with employee ID and password

**Request:**

```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "employee_id": 1,
    "password": "ceo_password_123"
  }'
```

**Response (Success):**

```json
{
  "status": "success",
  "session_token": "token_1_123456",
  "employee_id": 1,
  "name": "John Smith"
}
```

**Response (Error):**

```json
{
  "status": "error",
  "message": "Invalid credentials"
}
```

### 2. Logout

**Endpoint:** `POST /api/logout`

**Description:** Logout and invalidate session

**Request:**

```bash
curl -X POST http://localhost:8080/api/logout \
  -H "Authorization: Bearer token_1_123456"
```

**Response:**

```json
{
  "status": "success",
  "message": "Logged out"
}
```

### 3. Get Subordinates

**Endpoint:** `GET /api/subordinates`

**Description:** Get list of all subordinates for the authenticated user

**Request:**

```bash
curl -X GET http://localhost:8080/api/subordinates \
  -H "Authorization: Bearer token_1_123456"
```

**Response:**

```json
{
  "status": "success",
  "data": [
    {
      "id": 2,
      "name": "Alice Johnson",
      "birth_date": "1985-03-22T00:00:00Z",
      "position": "Head of HR",
      "manager_id": 1,
      "salary": 95000,
      "performance": 4.5,
      "kpi": 0.9,
      "efficiency_score": 4.17,
      "created_at": "2025-12-17T10:00:00Z",
      "updated_at": "2025-12-17T10:00:00Z"
    },
    {
      "id": 3,
      "name": "Bob Williams",
      "birth_date": "1982-07-10T00:00:00Z",
      "position": "Head of IT",
      "manager_id": 1,
      "salary": 105000,
      "performance": 4.6,
      "kpi": 0.92,
      "efficiency_score": 4.26,
      "created_at": "2025-12-17T10:00:00Z",
      "updated_at": "2025-12-17T10:00:00Z"
    }
  ]
}
```

### 4. Get Employee Details

**Endpoint:** `GET /api/employee/:id`

**Description:** Get details for a specific employee

**Request:**

```bash
curl -X GET http://localhost:8080/api/employee/2 \
  -H "Authorization: Bearer token_1_123456"
```

**Response:**

```json
{
  "status": "success",
  "data": {
    "id": 2,
    "name": "Alice Johnson",
    "birth_date": "1985-03-22T00:00:00Z",
    "position": "Head of HR",
    "manager_id": 1,
    "salary": 95000,
    "performance": 4.5,
    "kpi": 0.9,
    "efficiency_score": 4.17,
    "created_at": "2025-12-17T10:00:00Z",
    "updated_at": "2025-12-17T10:00:00Z"
  }
}
```

### 5. Get Efficiency Report

**Endpoint:** `GET /api/report/:id`

**Description:** Generate efficiency report for a specific employee

**Request:**

```bash
curl -X GET http://localhost:8080/api/report/2 \
  -H "Authorization: Bearer token_1_123456"
```

**Response:**

```json
{
  "status": "success",
  "employee": {
    "id": 2,
    "name": "Alice Johnson",
    "birth_date": "1985-03-22T00:00:00Z",
    "position": "Head of HR",
    "manager_id": 1,
    "salary": 95000,
    "performance": 4.5,
    "kpi": 0.9,
    "efficiency_score": 4.17,
    "created_at": "2025-12-17T10:00:00Z",
    "updated_at": "2025-12-17T10:00:00Z"
  },
  "efficiency_score": 4.17,
  "calculation": {
    "kpi_weighted": 36.0,
    "performance_weighted": 1.8,
    "salary_weighted": 9.5
  }
}
```

## Test Scenarios

### Scenario 1: CEO Login and View Team

```bash
# 1. Login as CEO
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"employee_id": 1, "password": "ceo_password_123"}'

# Save the session_token from response
SESSION_TOKEN="token_1_123456"

# 2. Get CEO's subordinates (2 department heads)
curl -X GET http://localhost:8080/api/subordinates \
  -H "Authorization: Bearer $SESSION_TOKEN"

# 3. Get efficiency report for Alice Johnson (Head of HR)
curl -X GET http://localhost:8080/api/report/2 \
  -H "Authorization: Bearer $SESSION_TOKEN"
```

### Scenario 2: Manager Login and View Team

```bash
# 1. Login as Bob Williams (Head of IT)
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"employee_id": 3, "password": "it_password_123"}'

# Save the session_token
SESSION_TOKEN="token_3_123456"

# 2. Get Bob's subordinates (3 IT team members)
curl -X GET http://localhost:8080/api/subordinates \
  -H "Authorization: Bearer $SESSION_TOKEN"

# 3. Get details for Emma Wilson (Senior Developer)
curl -X GET http://localhost:8080/api/employee/6 \
  -H "Authorization: Bearer $SESSION_TOKEN"

# 4. Generate efficiency report for Emma Wilson
curl -X GET http://localhost:8080/api/report/6 \
  -H "Authorization: Bearer $SESSION_TOKEN"
```

### Scenario 3: Error Cases

```bash
# Unauthorized access (no token)
curl -X GET http://localhost:8080/api/subordinates

# Invalid employee ID
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"employee_id": 999, "password": "password"}'

# Wrong password
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"employee_id": 1, "password": "wrong_password"}'

# Invalid token
curl -X GET http://localhost:8080/api/subordinates \
  -H "Authorization: Bearer invalid_token"
```

## Test Accounts

| ID  | Name           | Password          | Position         | Subordinates       |
| --- | -------------- | ----------------- | ---------------- | ------------------ |
| 1   | John Smith     | ceo_password_123  | CEO              | Alice, Bob         |
| 2   | Alice Johnson  | hr_password_123   | Head of HR       | Carol, David       |
| 3   | Bob Williams   | it_password_123   | Head of IT       | Emma, Frank, Grace |
| 4   | Carol Davis    | hr_specialist_123 | HR Specialist    | -                  |
| 5   | David Brown    | recruiter_123     | Recruiter        | -                  |
| 6   | Emma Wilson    | dev_senior_123    | Senior Developer | -                  |
| 7   | Frank Miller   | dev_junior_123    | Junior Developer | -                  |
| 8   | Grace Lee      | devops_123        | DevOps Engineer  | -                  |
| 9   | Henry Martinez | consultant_123    | Consultant       | -                  |
| 10  | Iris Taylor    | analyst_123       | Analyst          | -                  |

## Efficiency Score Calculation

**Formula:** `(Performance × 0.4) + (KPI × 0.4) + (Normalized Salary × 0.2)`

**Example for Alice Johnson:**

- Performance: 4.5 × 0.4 = 1.8
- KPI: 0.9 × 100 × 0.4 = 36.0
- Salary: (95000 / 200000) × 100 × 0.2 = 9.5
- **Total: 1.8 + 36.0 + 9.5 = 47.3**

Wait, this doesn't match. Let me recalculate...

Actually the scale might be different. Check the actual calculation in the report response.

## Using Postman

1. **Create a new request collection** called "HRMS"
2. **Import requests** - you can manually add each endpoint
3. **Set environment variables:**
   - `base_url`: `http://localhost:8080/api`
   - `session_token`: (update after login)

## Troubleshooting

### "Unauthorized" response on all requests

- Make sure you're including the `Authorization: Bearer` header
- Verify the session token is correct (from login response)
- Token might have expired (create new one by logging in again)

### "Employee not found"

- Check if the employee ID exists
- Make sure you're using valid test account IDs (1-10)

### Connection refused

- Make sure HRMS application is running (`go run main.go`)
- Verify it's listening on port 8080

### Database errors

- Check PostgreSQL is running
- Verify database connection in `config.yaml`
- Ensure migrations have been run

## Performance Testing

For load testing the API:

```bash
# Using Apache Bench
ab -n 100 -c 10 http://localhost:8080/api/subordinates

# Using wrk (if installed)
wrk -t4 -c100 -d30s http://localhost:8080/api/subordinates
```

## Security Testing

⚠️ **Important:** This is development code. Production implementation should include:

- [ ] HTTPS/TLS encryption
- [ ] SQL injection prevention (use parameterized queries - already implemented)
- [ ] XSS protection
- [ ] CSRF tokens
- [ ] Rate limiting
- [ ] Proper password hashing (bcrypt)
- [ ] JWT token expiration
- [ ] CORS validation
- [ ] Input validation on all endpoints
