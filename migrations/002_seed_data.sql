-- Seed test data
-- Assuming password hashes are stored as plain text for testing
-- In production, these should be bcrypt hashes

-- CEO (no manager)
INSERT INTO employees (name, birth_date, position, password_hash, salary, performance, kpi)
VALUES ('John Smith', '1980-05-15', 'CEO', 'ceo_password_123', 150000.00, 4.8, 0.95)
ON CONFLICT DO NOTHING;

-- Department Managers (report to CEO)
INSERT INTO employees (name, birth_date, position, password_hash, manager_id, salary, performance, kpi)
VALUES 
  ('Alice Johnson', '1985-03-22', 'Head of HR', 'hr_password_123', 1, 95000.00, 4.5, 0.90),
  ('Bob Williams', '1982-07-10', 'Head of IT', 'it_password_123', 1, 105000.00, 4.6, 0.92)
ON CONFLICT DO NOTHING;

-- HR Team (report to Alice Johnson - ID 2)
INSERT INTO employees (name, birth_date, position, password_hash, manager_id, salary, performance, kpi)
VALUES 
  ('Carol Davis', '1990-01-15', 'HR Specialist', 'hr_specialist_123', 2, 55000.00, 4.2, 0.88),
  ('David Brown', '1988-11-20', 'Recruiter', 'recruiter_123', 2, 50000.00, 4.0, 0.85)
ON CONFLICT DO NOTHING;

-- IT Team (report to Bob Williams - ID 3)
INSERT INTO employees (name, birth_date, position, password_hash, manager_id, salary, performance, kpi)
VALUES 
  ('Emma Wilson', '1992-06-08', 'Senior Developer', 'dev_senior_123', 3, 85000.00, 4.7, 0.93),
  ('Frank Miller', '1995-09-12', 'Junior Developer', 'dev_junior_123', 3, 60000.00, 4.1, 0.82),
  ('Grace Lee', '1991-04-25', 'DevOps Engineer', 'devops_123', 3, 90000.00, 4.4, 0.91)
ON CONFLICT DO NOTHING;

-- Additional employees without manager
INSERT INTO employees (name, birth_date, position, password_hash, salary, performance, kpi)
VALUES 
  ('Henry Martinez', '1986-12-03', 'Consultant', 'consultant_123', 75000.00, 4.3, 0.89),
  ('Iris Taylor', '1993-08-14', 'Analyst', 'analyst_123', 65000.00, 4.2, 0.87)
ON CONFLICT DO NOTHING;
