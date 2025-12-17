# PostgreSQL — инструкция по установке на Windows

## Скачать PostgreSQL

1. Перейдите на https://www.postgresql.org/download/windows/
2. Нажмите «Download the installer»
3. Скачайте актуальную версию (например, PostgreSQL 16)

## Установка

### Шаг 1: Запуск установщика

- Запустите скачанный `.exe`
- Следуйте мастеру установки
- **Важно:** запомните пароль пользователя `postgres`

### Шаг 2: Компоненты

Отметьте:

- ✓ PostgreSQL Server
- ✓ pgAdmin 4 (по желанию, удобный GUI)
- ✓ Stack Builder (опционально)
- ✓ Command Line Tools

### Шаг 3: Путь установки

По умолчанию: `C:\Program Files\PostgreSQL\16`

### Шаг 4: Порт

Оставьте стандартный 5432

### Шаг 5: Суперпользователь

Пользователь `postgres` — задайте и сохраните пароль.

### Шаг 6: Завершение

Закончите мастер. Stack Builder можно пропустить.

## Проверка установки

В PowerShell выполните:

```powershell
psql --version
```

Ожидается вывод вида `psql (PostgreSQL) X.X`.

## Добавить PostgreSQL в PATH (если нужно)

Если `psql` не найден:

1. Откройте «Переменные среды» (Win+X → System → Advanced system settings → Environment Variables)
2. Добавьте системную переменную:
   - Имя: `PostgreSQL_BIN`
   - Значение: `C:\Program Files\PostgreSQL\16\bin`
3. В переменной `Path` добавьте строку `C:\Program Files\PostgreSQL\16\bin`, сохраните и перезапустите PowerShell.

## Создание БД HRMS

После установки и настройки PATH:

```powershell
cd C:\Users\YourUsername\Projects\Stankin\HRMS
./setup_db.ps1
```

Или вручную:

```powershell
# Создать базу
psql -U postgres -h localhost -c "CREATE DATABASE hrms_db;"

# Создать пользователя
psql -U postgres -h localhost -c "CREATE USER hrms_user WITH PASSWORD 'hrms_password';"

# Выдать права
psql -U postgres -h localhost -c "GRANT ALL PRIVILEGES ON DATABASE hrms_db TO hrms_user;"

# Выполнить миграции
psql -U hrms_user -h localhost -d hrms_db -f migrations\001_create_employees_table.sql
psql -U hrms_user -h localhost -d hrms_db -f migrations\002_seed_data.sql
```

## Частые проблемы

### "psql is not recognized"

- PostgreSQL не в PATH. Добавьте `...\PostgreSQL\16\bin` в переменную PATH.

### "FATAL: password authentication failed for user 'postgres'"

- Неверный пароль `postgres`. Сбросьте пароль или переустановите.

### Connection refused на порту 5432

- Сервис PostgreSQL не запущен. Запустите:

```powershell
Start-Service postgresql-x64-16
```

### Database already exists

- База уже создана. Повторный запуск скрипта пропустит создание.

## Полезные команды

```powershell
# Запустить сервис PostgreSQL
Start-Service postgresql-x64-16

# Остановить сервис
Stop-Service postgresql-x64-16

# Подключиться как postgres
psql -U postgres -h localhost

# Подключиться к HRMS
psql -U hrms_user -h localhost -d hrms_db

# Список баз
psql -U postgres -h localhost -c "\l"

# Список пользователей
psql -U postgres -h localhost -c "\du"

# Бэкап
pg_dump -U hrms_user -h localhost hrms_db > backup.sql

# Восстановление
psql -U hrms_user -h localhost -d hrms_db < backup.sql
```

## pgAdmin (опционально)

Если ставили pgAdmin 4:

1. Запустите pgAdmin (обычно `localhost:5050`)
2. Создайте соединение `localhost:5432`
3. Используйте пользователя `postgres`

## Следующие шаги

После настройки PostgreSQL запустите приложение HRMS:

```powershell
cd C:\Users\YourUsername\Projects\Stankin\HRMS
go run main.go
```

Откройте http://localhost:8080 в браузере.# PostgreSQL Installation Guide for Windows

## Download PostgreSQL

1. Visit the official PostgreSQL website: https://www.postgresql.org/download/windows/
2. Click on "Download the installer"
3. Download the latest version (currently PostgreSQL 16)

## Installation Steps

### Step 1: Run the Installer

- Double-click the downloaded `.exe` file
- Follow the installation wizard
- **Important:** Remember the password you set for the `postgres` user

### Step 2: Select Components

Ensure the following components are selected:

- ✓ PostgreSQL Server
- ✓ pgAdmin 4 (optional, but useful for database management)
- ✓ Stack Builder (optional)
- ✓ Command Line Tools

### Step 3: Choose Installation Directory

Default: `C:\Program Files\PostgreSQL\16`

### Step 4: Set Port

Default port: `5432` (keep this as is)

### Step 5: Create Superuser

The default superuser is `postgres`

- Enter a password and confirm it
- **Save this password!** You'll need it.

### Step 6: Complete Installation

- Finish the wizard
- Optionally run Stack Builder for additional tools

## Verify Installation

Open PowerShell and run:

```powershell
psql --version
```

You should see: `psql (PostgreSQL) X.X`

## Add PostgreSQL to PATH (if not done automatically)

If `psql` is not recognized:

1. Open Environment Variables:

   - Press `Win + X`
   - Select "System"
   - Click "Advanced system settings"
   - Click "Environment Variables"

2. Add PostgreSQL to PATH:

   - Click "New" under System variables
   - Variable name: `PostgreSQL_BIN`
   - Variable value: `C:\Program Files\PostgreSQL\16\bin`
   - Click OK

3. Add to PATH:
   - Find the `Path` variable in System variables
   - Click "Edit"
   - Click "New"
   - Add: `C:\Program Files\PostgreSQL\16\bin`
   - Click OK and restart PowerShell

## Create HRMS Database

After PostgreSQL is installed and PATH is configured:

```powershell
cd C:\Users\YourUsername\Projects\Stankin\HRMS
.\setup_db.ps1
```

Or manually:

```powershell
# Create database
psql -U postgres -h localhost -c "CREATE DATABASE hrms_db;"

# Create user
psql -U postgres -h localhost -c "CREATE USER hrms_user WITH PASSWORD 'hrms_password';"

# Grant privileges
psql -U postgres -h localhost -c "GRANT ALL PRIVILEGES ON DATABASE hrms_db TO hrms_user;"

# Run migrations
psql -U hrms_user -h localhost -d hrms_db -f migrations\001_create_employees_table.sql
psql -U hrms_user -h localhost -d hrms_db -f migrations\002_seed_data.sql
```

## Troubleshooting

### "psql is not recognized"

- PostgreSQL is not in your PATH
- Solution: Add PostgreSQL\bin to your system PATH (see above)

### "FATAL: password authentication failed for user 'postgres'"

- Wrong password for postgres user
- Solution: You can change the password later or reinstall PostgreSQL

### Connection refused on port 5432

- PostgreSQL service is not running
- Solution: Start the PostgreSQL service:
  ```powershell
  Start-Service postgresql-x64-16
  ```

### Database already exists error

- The database was already created
- Solution: Run the setup script again (it will skip existing database)

## Useful Commands

```powershell
# Start PostgreSQL service
Start-Service postgresql-x64-16

# Stop PostgreSQL service
Stop-Service postgresql-x64-16

# Connect to database as postgres user
psql -U postgres -h localhost

# Connect to HRMS database
psql -U hrms_user -h localhost -d hrms_db

# List all databases
psql -U postgres -h localhost -c "\l"

# List all users
psql -U postgres -h localhost -c "\du"

# Backup database
pg_dump -U hrms_user -h localhost hrms_db > backup.sql

# Restore database
psql -U hrms_user -h localhost -d hrms_db < backup.sql
```

## pgAdmin (Optional GUI)

If you installed pgAdmin 4, you can use it for database management:

1. Launch pgAdmin 4 (usually starts on `localhost:5050`)
2. Create a connection to `localhost:5432`
3. Use the postgres user to manage databases

## Next Steps

After PostgreSQL is set up, you can run the HRMS application:

```powershell
cd C:\Users\YourUsername\Projects\Stankin\HRMS
go run main.go
```

Then open http://localhost:8080 in your browser.
