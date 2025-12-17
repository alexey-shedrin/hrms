# HRMS System — руководство пользователя

## Система запущена! 🎉

HRMS успешно развернута и готова к работе.

## Доступ к системе

**URL:** http://localhost:8080

## Первые шаги

### 1. Вход в систему

Откройте http://localhost:8080 в браузере и увидите форму входа.

**Используйте один из тестовых аккаунтов:**

| Employee ID | Имя           | Пароль           | Должность        |
| ----------- | ------------- | ---------------- | ---------------- |
| 1           | John Smith    | ceo_password_123 | CEO              |
| 2           | Alice Johnson | hr_password_123  | Head of HR       |
| 3           | Bob Williams  | it_password_123  | Head of IT       |
| 6           | Emma Wilson   | dev_senior_123   | Senior Developer |

**Пример входа:**

- Employee ID: `1`
- Password: `ceo_password_123`
- Нажмите «Login»

### 2. Просмотр подчиненных

После входа на вкладке «Subordinates» увидите список подчиненных:

- Показана полная информация по каждому
- Есть зарплата, производительность, KPI
- Рассчитывается рейтинг эффективности

### 3. Просмотр отчета об эффективности

На вкладке «Efficiency Report»:

1. Выберите сотрудника из списка
2. Нажмите «Generate Report»
3. Получите детальный отчет с разбором показателей

**Отчет включает:**

- Основную информацию о сотруднике
- Оценку Performance (0–5)
- KPI (в %)
- Зарплату
- Итоговый рейтинг
- Разбор расчета каждой компоненты

### 4. Выход из системы

Нажмите кнопку «Logout» в правом верхнем углу.

## Иерархия сотрудников

```
┌─────────────────────────────────────┐
│      John Smith (CEO) - ID: 1       │
└─────────────────────────────────────┘
              │
      ┌───────┴───────┐
      │               │
┌─────────────────┐  ┌──────────────────┐
│  Alice Johnson  │  │   Bob Williams   │
│  Head of HR     │  │   Head of IT     │
│  ID: 2          │  │   ID: 3          │
└─────────────────┘  └──────────────────┘
      │                     │
   ┌──┴──┐         ┌───────┼────────┐
   │     │         │       │        │
ID:4  ID:5      ID:6    ID:7     ID:8
Carol David    Emma    Frank    Grace
```

## Формула расчета эффективности

$$\text{Efficiency Score} = (\text{Performance} \times 0.4) + (\text{KPI} \times 0.4) + (\text{Normalized Salary} \times 0.2)$$

**Компоненты:**

- **Performance (40%)** — производительность (0–5)
- **KPI (40%)** — индекс KPI (0–100%)
- **Salary (20%)** — нормализованная зарплата (0–100%)

**Пример для Alice Johnson:**

- Performance: 4.5 × 0.4 = 1.80
- KPI: 90% × 0.4 = 36.0
- Salary: (95000 / 200000) × 100 × 0.2 = 9.5
- **Итого: 47.3**

## Тестовые сценарии

### Сценарий 1: CEO просматривает отчеты команды

1. Войдите как John Smith (CEO)
2. На вкладке «Subordinates» увидите Alice и Bob
3. Перейдите на «Efficiency Report»
4. Выберите Alice Johnson и посмотрите ее отчет

### Сценарий 2: Менеджер смотрит свою команду

1. Войдите как Bob Williams (Head of IT)
2. В «Subordinates» будут Emma, Frank, Grace
3. Сгенерируйте отчет для Emma Wilson

### Сценарий 3: Сотрудник без подчиненных

1. Войдите как Frank Miller (Junior Developer)
2. «Subordinates» будет пусто (нет подчиненных)
3. Можно смотреть свой профиль через API

## API для разработчиков

REST API доступны для интеграции:

```bash
# Логин
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"employee_id": 1, "password": "ceo_password_123"}'

# Подчиненные
curl -X GET http://localhost:8080/api/subordinates \
  -H "Authorization: Bearer <token>"

# Отчет
curl -X GET http://localhost:8080/api/report/2 \
  -H "Authorization: Bearer <token>"
```

Полная документация API: [API_TESTING.md](API_TESTING.md)

## Структура системы

```
Frontend (HTML/CSS/JavaScript)
        ↓
HTTP Router (net/http)
        ↓
API Handlers (Auth, Employee, Report)
        ↓
Business Logic (Config, Database)
        ↓
PostgreSQL Database
```

## Компоненты системы

| Компонент    | Описание                                                |
| ------------ | ------------------------------------------------------- |
| **Frontend** | Веб-интерфейс (HTML/CSS/JS) для управления сотрудниками |
| **Backend**  | Go-приложение с REST API                                |
| **Database** | PostgreSQL с таблицей employees и индексами             |
| **Config**   | YAML с настройками БД и сервера                         |

## Файлы приложения

- `main.go` — точка входа
- `config/config.go` — загрузка конфигурации
- `models/employee.go` — структуры данных
- `handlers/auth.go` — аутентификация
- `handlers/employee.go` — API для сотрудников
- `handlers/report.go` — генерация отчетов
- `database/db.go` — подключение к БД
- `database/queries.go` — SQL-запросы
- `public/index.html` — главная страница
- `public/style.css` — стили
- `public/script.js` — логика фронтенда

## Решение проблем

### «Не могу войти»

- Проверьте Employee ID (1–10)
- Проверьте пароль из таблицы выше
- Убедитесь, что БД запущена

### «Список подчиненных пуст»

- У сотрудника нет подчиненных
- Войдите под CEO, Alice или Bob

### «Страница не грузится»

- Проверьте, что приложение запущено (`go run main.go`)
- Используйте правильный URL: http://localhost:8080
- Убедитесь, что порт 8080 свободен

### «Ошибка БД при входе»

- Проверьте, что PostgreSQL запущен
- Проверьте `config.yaml`
- Убедитесь, что база создана и миграции выполнены

## Дополнительно

### Просмотр данных в БД

```bash
# Подключиться к БД
psql -U postgres -d hrms

# Все сотрудники
SELECT id, name, position, manager_id FROM employees;

# Иерархия
SELECT id, name, position, manager_id FROM employees ORDER BY manager_id, name;

# Статистика
SELECT
  COUNT(*) as total_employees,
  AVG(salary) as avg_salary,
  AVG(performance) as avg_performance,
  AVG(kpi) as avg_kpi
FROM employees;
```

### Остановка приложения

Нажмите `Ctrl+C` в терминале с запущенным сервером.

### Перезапуск приложения

```bash
# Остановите текущее (Ctrl+C)
# Затем запустите снова
go run main.go
```

## Что дальше?

- [ ] Удаление и редактирование сотрудников
- [ ] Фильтр и поиск по сотрудникам
- [ ] Экспорт отчетов (PDF, Excel)
- [ ] История изменений
- [ ] Уведомления по email
- [ ] Панель администратора
- [ ] Двухфакторная аутентификация

---

**Создано:** 17 декабря 2025  
**Версия:** 1.0  
**Статус:** ✅ Готово к использованию# HRMS System - User Guide

## Система запущена! 🎉

HRMS система успешно развернута и готова к использованию.

## Доступ к системе

**URL:** http://localhost:8080

## Первые шаги

### 1. Вход в систему

Откройте http://localhost:8080 в браузере и вы увидите форму входа.

**Используйте один из тестовых аккаунтов:**

| Employee ID | Имя           | Пароль           | Должность        |
| ----------- | ------------- | ---------------- | ---------------- |
| 1           | John Smith    | ceo_password_123 | CEO              |
| 2           | Alice Johnson | hr_password_123  | Head of HR       |
| 3           | Bob Williams  | it_password_123  | Head of IT       |
| 6           | Emma Wilson   | dev_senior_123   | Senior Developer |

**Пример входа:**

- Employee ID: `1`
- Password: `ceo_password_123`
- Нажмите "Login"

### 2. Просмотр подчиненных

После входа вы увидите список своих подчиненных на вкладке "Subordinates":

- Отображается полная информация о каждом подчиненном
- Включает зарплату, производительность, KPI
- Показывает рассчитанный рейтинг эффективности

### 3. Просмотр отчета об эффективности

Нажмите на вкладку "Efficiency Report":

1. Выберите сотрудника из выпадающего списка
2. Нажмите "Generate Report"
3. Получите детальный отчет с разбором показателей

**Отчет включает:**

- Основную информацию о сотруднике
- Показатель производительности (0-5)
- KPI индекс (в процентах)
- Зарплату
- Общий рейтинг эффективности
- Разбор расчета каждой компоненты

### 4. Выход из системы

Нажмите кнопку "Logout" в правом верхнем углу.

## Иерархия сотрудников

```
┌─────────────────────────────────────┐
│      John Smith (CEO) - ID: 1       │
└─────────────────────────────────────┘
              │
      ┌───────┴───────┐
      │               │
┌─────────────────┐  ┌──────────────────┐
│  Alice Johnson  │  │   Bob Williams   │
│  Head of HR     │  │   Head of IT     │
│  ID: 2          │  │   ID: 3          │
└─────────────────┘  └──────────────────┘
      │                     │
   ┌──┴──┐         ┌───────┼────────┐
   │     │         │       │        │
ID:4  ID:5      ID:6    ID:7     ID:8
Carol David    Emma    Frank    Grace
```

## Формула расчета эффективности

$$\text{Efficiency Score} = (\text{Performance} \times 0.4) + (\text{KPI} \times 0.4) + (\text{Normalized Salary} \times 0.2)$$

**Компоненты:**

- **Performance (40%)**: Оценка производительности (0-5 баллов)
- **KPI (40%)**: Индекс выполнения KPI (0-100%)
- **Salary (20%)**: Нормализованная зарплата (0-100%)

**Пример расчета для Alice Johnson:**

- Performance: 4.5 × 0.4 = 1.80
- KPI: 90% × 0.4 = 36.0
- Salary: (95000 / 200000) × 100 × 0.2 = 9.5
- **Total: 47.3**

## Тестовые сценарии

### Сценарий 1: CEO просматривает отчеты команды

1. Войдите как John Smith (CEO)
2. На вкладке "Subordinates" увидите Alice и Bob
3. Перейдите на "Efficiency Report"
4. Выберите Alice Johnson и посмотрите её отчет

### Сценарий 2: Менеджер смотрит свою команду

1. Войдите как Bob Williams (Head of IT)
2. На "Subordinates" будут Emma, Frank, Grace
3. Сгенерируйте отчет для Emma Wilson

### Сценарий 3: Сотрудник без подчиненных

1. Войдите как Frank Miller (Junior Developer)
2. На "Subordinates" будет пусто (у него нет подчиненных)
3. Может только просматривать свой профиль через API

## API Endpoints для разработчиков

Для интеграции с другими системами доступны REST API endpoints:

```bash
# Логин
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"employee_id": 1, "password": "ceo_password_123"}'

# Получить подчиненных
curl -X GET http://localhost:8080/api/subordinates \
  -H "Authorization: Bearer <token>"

# Получить отчет
curl -X GET http://localhost:8080/api/report/2 \
  -H "Authorization: Bearer <token>"
```

Полная документация API в файле [API_TESTING.md](API_TESTING.md)

## Структура системы

```
Frontend Layer (HTML/CSS/JavaScript)
        ↓
HTTP Router (net/http)
        ↓
API Handlers (Auth, Employee, Report)
        ↓
Business Logic (Config, Database)
        ↓
PostgreSQL Database
```

## Компоненты системы

| Компонент    | Описание                                                |
| ------------ | ------------------------------------------------------- |
| **Frontend** | Веб-интерфейс (HTML/CSS/JS) для управления сотрудниками |
| **Backend**  | Go приложение с REST API                                |
| **Database** | PostgreSQL с таблицей employees и индексами             |
| **Config**   | YAML файл для настроек БД и сервера                     |

## Файлы приложения

- `main.go` - Точка входа приложения
- `config/config.go` - Загрузка конфигурации
- `models/employee.go` - Структуры данных
- `handlers/auth.go` - Обработчики аутентификации
- `handlers/employee.go` - API для сотрудников
- `handlers/report.go` - Генерация отчетов
- `database/db.go` - Подключение к БД
- `database/queries.go` - SQL запросы
- `public/index.html` - Главная страница
- `public/style.css` - Стили
- `public/script.js` - JavaScript логика

## Решение проблем

### "Не могу войти в систему"

- Проверьте Employee ID (1-10)
- Проверьте пароль из таблицы выше
- Убедитесь, что БД запущена

### "Список подчиненных пуст"

- У сотрудника нет прямых подчиненных
- Выберите сотрудника с подчиненными (CEO, Alice, Bob)

### "Страница не загружается"

- Проверьте что приложение запущено (`go run main.go`)
- Убедитесь что используете правильный URL: http://localhost:8080
- Проверьте что порт 8080 не занят

### "Ошибка БД при входе"

- Проверьте что PostgreSQL запущена
- Проверьте конфигурацию в `config.yaml`
- Убедитесь что БД создана и миграции запущены

## Дополнительно

### Просмотр данных в БД

```bash
# Подключиться к БД
psql -U postgres -d hrms

# Посмотреть всех сотрудников
SELECT id, name, position, manager_id FROM employees;

# Посмотреть иерархию (кто чей начальник)
SELECT id, name, position, manager_id FROM employees ORDER BY manager_id, name;

# Получить статистику
SELECT
  COUNT(*) as total_employees,
  AVG(salary) as avg_salary,
  AVG(performance) as avg_performance,
  AVG(kpi) as avg_kpi
FROM employees;
```

### Остановка приложения

Нажмите `Ctrl+C` в терминале где запущено приложение.

### Перезапуск приложения

```bash
# Остановить текущее приложение (Ctrl+C)
# Затем запустить снова
go run main.go
```

## Что дальше?

Возможные расширения системы:

- [ ] Добавить удаление и редактирование сотрудников
- [ ] Реализовать фильтр и поиск по сотрудникам
- [ ] Добавить экспорт отчетов (PDF, Excel)
- [ ] Реализовать историю изменений
- [ ] Добавить аналитику и графики
- [ ] Реализовать уведомления по email
- [ ] Добавить панель администратора
- [ ] Реализовать двухфакторную аутентификацию

---

**Создано:** 17 декабря 2025  
**Версия:** 1.0  
**Статус:** ✅ Готово к использованию
