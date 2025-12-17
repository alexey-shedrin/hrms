-- Create employees table
CREATE TABLE IF NOT EXISTS employees (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    birth_date DATE,
    position VARCHAR(100) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    manager_id INTEGER REFERENCES employees(id) ON DELETE SET NULL,
    department VARCHAR(100),
    city VARCHAR(100),
    salary DECIMAL(12,2) DEFAULT 0.00,
    performance DECIMAL(3,2) DEFAULT 0.00,
    kpi DECIMAL(3,2) DEFAULT 0.00,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create index on manager_id for faster queries
CREATE INDEX IF NOT EXISTS idx_manager_id ON employees(manager_id);
CREATE INDEX IF NOT EXISTS idx_name ON employees(name);
CREATE INDEX IF NOT EXISTS idx_department ON employees(department);
CREATE INDEX IF NOT EXISTS idx_city ON employees(city);
