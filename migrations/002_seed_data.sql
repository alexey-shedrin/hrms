-- Seed test data with explicit IDs
-- Plain-text passwords only for dev; use bcrypt in production

TRUNCATE employees RESTART IDENTITY CASCADE;

-- LEVEL 1: CEO
INSERT INTO employees (id, name, birth_date, position, password_hash, department, city, salary, performance, kpi)
VALUES (1, 'Иванов Иван Иванович', '1975-03-15', 'Генеральный директор', 'ceo_pass_123', 'Управление', 'Санкт-Петербург', 250000.00, 4.9, 0.98)
ON CONFLICT (id) DO NOTHING;

-- LEVEL 2: Department Directors (report to CEO id=1)
INSERT INTO employees (id, name, birth_date, position, password_hash, manager_id, department, city, salary, performance, kpi)
VALUES 
  (2, 'Петрова Мария Сергеевна', '1980-06-22', 'Директор по персоналу', 'hr_dir_pass', 1, 'HR', 'Санкт-Петербург', 180000.00, 4.7, 0.94),
  (3, 'Сидоров Петр Алексеевич', '1978-11-10', 'Директор IT', 'it_dir_pass', 1, 'IT', 'Санкт-Петербург', 200000.00, 4.8, 0.96),
  (4, 'Козлова Анна Дмитриевна', '1982-04-18', 'Директор по производству', 'prod_dir_pass', 1, 'Производство', 'Санкт-Петербург', 190000.00, 4.6, 0.93),
  (5, 'Морозов Алексей Викторович', '1979-09-05', 'Финансовый директор', 'fin_dir_pass', 1, 'Финансы', 'Санкт-Петербург', 195000.00, 4.8, 0.95),
  (6, 'Гаврилов Степан Валерьевич', '1979-01-19', 'Директор по добыче', 'mining_dir_pass', 1, 'Добыча', 'Воркута', 185000.00, 4.7, 0.94)
ON CONFLICT (id) DO NOTHING;

-- LEVEL 3: Department Heads

-- HR (reports to 2)
INSERT INTO employees (id, name, birth_date, position, password_hash, manager_id, department, city, salary, performance, kpi)
VALUES 
  (7, 'Соколова Елена Павловна', '1985-02-14', 'Начальник отдела кадров', 'hr_head_pass', 2, 'HR', 'Санкт-Петербург', 120000.00, 4.5, 0.91),
  (8, 'Лебедев Дмитрий Игоревич', '1987-07-28', 'Начальник отдела подбора', 'recruit_head_pass', 2, 'HR', 'Санкт-Петербург', 115000.00, 4.4, 0.89)
ON CONFLICT (id) DO NOTHING;

-- IT (reports to 3)
INSERT INTO employees (id, name, birth_date, position, password_hash, manager_id, department, city, salary, performance, kpi)
VALUES 
  (9, 'Новиков Сергей Андреевич', '1986-05-12', 'Начальник отдела разработки', 'dev_head_pass', 3, 'IT', 'Санкт-Петербург', 150000.00, 4.7, 0.94),
  (10, 'Павлова Ольга Николаевна', '1988-09-20', 'Начальник отдела инфраструктуры', 'infra_head_pass', 3, 'IT', 'Санкт-Петербург', 145000.00, 4.6, 0.92)
ON CONFLICT (id) DO NOTHING;

-- Production (reports to 4)
INSERT INTO employees (id, name, birth_date, position, password_hash, manager_id, department, city, salary, performance, kpi)
VALUES 
  (11, 'Волков Андрей Михайлович', '1983-03-08', 'Начальник цеха №1', 'workshop1_pass', 4, 'Производство', 'Череповец', 130000.00, 4.5, 0.90),
  (12, 'Зайцев Игорь Владимирович', '1984-12-15', 'Начальник цеха №2', 'workshop2_pass', 4, 'Производство', 'Череповец', 125000.00, 4.4, 0.88),
  (13, 'Михайлова Татьяна Олеговна', '1986-08-22', 'Начальник отдела качества', 'quality_pass', 4, 'Производство', 'Череповец', 110000.00, 4.6, 0.92)
ON CONFLICT (id) DO NOTHING;

-- Finance (reports to 5)
INSERT INTO employees (id, name, birth_date, position, password_hash, manager_id, department, city, salary, performance, kpi)
VALUES 
  (14, 'Федорова Наталья Ивановна', '1987-06-18', 'Главный бухгалтер', 'accountant_pass', 5, 'Финансы', 'Санкт-Петербург', 135000.00, 4.7, 0.93),
  (15, 'Попов Владимир Константинович', '1985-10-25', 'Начальник планово-экономического отдела', 'planning_pass', 5, 'Финансы', 'Санкт-Петербург', 125000.00, 4.5, 0.90)
ON CONFLICT (id) DO NOTHING;

-- Mining (reports to 6)
INSERT INTO employees (id, name, birth_date, position, password_hash, manager_id, department, city, salary, performance, kpi)
VALUES 
  (16, 'Емельянов Артем Сергеевич', '1984-07-03', 'Начальник горного участка', 'mine_site_head_pass', 6, 'Добыча', 'Воркута', 125000.00, 4.5, 0.90),
  (17, 'Тарасова Ирина Викторовна', '1986-12-21', 'Начальник смены добычи', 'mining_shift_head_pass', 6, 'Добыча', 'Воркута', 118000.00, 4.4, 0.89)
ON CONFLICT (id) DO NOTHING;

-- LEVEL 4: Specialists and Workers

-- HR specialists (report to 7 and 8)
INSERT INTO employees (id, name, birth_date, position, password_hash, manager_id, department, city, salary, performance, kpi)
VALUES 
  (18, 'Кузнецова Анастасия Владимировна', '1990-04-12', 'HR-специалист', 'hr_spec1_pass', 7, 'HR', 'Санкт-Петербург', 75000.00, 4.3, 0.87),
  (19, 'Романов Максим Юрьевич', '1992-11-30', 'Специалист по кадровому делопроизводству', 'hr_spec2_pass', 7, 'HR', 'Санкт-Петербург', 70000.00, 4.2, 0.85),
  (20, 'Васильева Екатерина Сергеевна', '1991-08-19', 'Рекрутер', 'recruiter1_pass', 8, 'HR', 'Санкт-Петербург', 80000.00, 4.4, 0.88),
  (21, 'Александров Денис Павлович', '1993-02-07', 'Рекрутер', 'recruiter2_pass', 8, 'HR', 'Санкт-Петербург', 78000.00, 4.3, 0.86)
ON CONFLICT (id) DO NOTHING;

-- IT specialists (report to 9 and 10)
INSERT INTO employees (id, name, birth_date, position, password_hash, manager_id, department, city, salary, performance, kpi)
VALUES 
  (22, 'Смирнов Артем Андреевич', '1990-07-14', 'Ведущий разработчик', 'dev_lead_pass', 9, 'IT', 'Санкт-Петербург', 140000.00, 4.6, 0.93),
  (23, 'Григорьев Илья Дмитриевич', '1992-03-25', 'Разработчик', 'dev1_pass', 9, 'IT', 'Санкт-Петербург', 110000.00, 4.4, 0.89),
  (24, 'Николаева Виктория Игоревна', '1994-09-08', 'Разработчик', 'dev2_pass', 9, 'IT', 'Санкт-Петербург', 105000.00, 4.3, 0.87),
  (25, 'Степанов Кирилл Сергеевич', '1995-12-20', 'Младший разработчик', 'dev3_pass', 9, 'IT', 'Санкт-Петербург', 85000.00, 4.1, 0.83),
  (26, 'Егорова Дарья Владимировна', '1991-05-16', 'Системный администратор', 'sysadmin1_pass', 10, 'IT', 'Санкт-Петербург', 95000.00, 4.4, 0.88),
  (27, 'Борисов Антон Николаевич', '1993-08-11', 'DevOps инженер', 'devops1_pass', 10, 'IT', 'Санкт-Петербург', 130000.00, 4.5, 0.91)
ON CONFLICT (id) DO NOTHING;

-- Production workers (report to 11)
INSERT INTO employees (id, name, birth_date, position, password_hash, manager_id, department, city, salary, performance, kpi)
VALUES 
  (28, 'Семенов Виктор Петрович', '1988-01-22', 'Мастер смены', 'master1_pass', 11, 'Производство', 'Череповец', 90000.00, 4.3, 0.87),
  (29, 'Тимофеев Олег Александрович', '1990-06-15', 'Оператор станков с ЧПУ', 'operator1_pass', 11, 'Производство', 'Череповец', 75000.00, 4.2, 0.85),
  (30, 'Киселев Геннадий Иванович', '1987-10-28', 'Слесарь-ремонтник', 'mechanic1_pass', 11, 'Производство', 'Череповец', 70000.00, 4.1, 0.83),
  (31, 'Белов Евгений Сергеевич', '1991-03-12', 'Токарь', 'turner1_pass', 11, 'Производство', 'Череповец', 68000.00, 4.0, 0.82),
  (32, 'Комаров Николай Владимирович', '1989-07-05', 'Сварщик', 'welder1_pass', 11, 'Производство', 'Череповец', 72000.00, 4.2, 0.84)
ON CONFLICT (id) DO NOTHING;

-- Production workers (report to 12)
INSERT INTO employees (id, name, birth_date, position, password_hash, manager_id, department, city, salary, performance, kpi)
VALUES 
  (33, 'Медведев Сергей Юрьевич', '1986-04-18', 'Мастер смены', 'master2_pass', 12, 'Производство', 'Череповец', 88000.00, 4.3, 0.86),
  (34, 'Орлов Дмитрий Алексеевич', '1992-09-23', 'Оператор станков с ЧПУ', 'operator2_pass', 12, 'Производство', 'Череповец', 73000.00, 4.1, 0.84),
  (35, 'Виноградов Иван Павлович', '1988-12-07', 'Слесарь-ремонтник', 'mechanic2_pass', 12, 'Производство', 'Череповец', 69000.00, 4.0, 0.82),
  (36, 'Голубев Андрей Викторович', '1990-05-14', 'Токарь', 'turner2_pass', 12, 'Производство', 'Череповец', 67000.00, 4.0, 0.81)
ON CONFLICT (id) DO NOTHING;

-- Quality (report to 13)
INSERT INTO employees (id, name, birth_date, position, password_hash, manager_id, department, city, salary, performance, kpi)
VALUES 
  (37, 'Макарова Юлия Андреевна', '1991-11-09', 'Инженер по качеству', 'quality_eng1_pass', 13, 'Производство', 'Череповец', 85000.00, 4.4, 0.89),
  (38, 'Денисов Павел Игоревич', '1993-02-16', 'Контролер ОТК', 'controller1_pass', 13, 'Производство', 'Череповец', 65000.00, 4.2, 0.85)
ON CONFLICT (id) DO NOTHING;

-- Mining workers (report to 16 and 17)
INSERT INTO employees (id, name, birth_date, position, password_hash, manager_id, department, city, salary, performance, kpi)
VALUES 
  (39, 'Логинов Михаил Андреевич', '1990-02-14', 'Бригадир проходчиков', 'mining_lead1_pass', 16, 'Добыча', 'Воркута', 95000.00, 4.3, 0.87),
  (40, 'Афанасьев Николай Петрович', '1991-09-27', 'Проходчик', 'miner1_pass', 16, 'Добыча', 'Воркута', 78000.00, 4.1, 0.84),
  (41, 'Горшкова Мария Алексеевна', '1992-04-05', 'Инженер по безопасности', 'safety_eng_pass', 16, 'Добыча', 'Воркута', 90000.00, 4.4, 0.88),
  (42, 'Кузьмин Роман Олегович', '1989-11-18', 'Машинист экскаватора', 'excavator1_pass', 17, 'Добыча', 'Воркута', 82000.00, 4.2, 0.85),
  (43, 'Шестакова Ольга Дмитриевна', '1993-03-29', 'Диспетчер смены', 'dispatcher_pass', 17, 'Добыча', 'Воркута', 76000.00, 4.0, 0.83),
  (44, 'Савельев Игорь Николаевич', '1994-07-12', 'Машинист буровой установки', 'driller1_pass', 17, 'Добыча', 'Воркута', 81000.00, 4.1, 0.84),
  (45, 'Дорохова Анна Сергеевна', '1995-10-16', 'Лаборант по пробам', 'lab_tech_pass', 17, 'Добыча', 'Воркута', 70000.00, 4.0, 0.82)
ON CONFLICT (id) DO NOTHING;

-- Finance specialists (report to 14 and 15)
INSERT INTO employees (id, name, birth_date, position, password_hash, manager_id, department, city, salary, performance, kpi)
VALUES 
  (46, 'Ковалева Светлана Петровна', '1989-08-30', 'Бухгалтер', 'accountant1_pass', 14, 'Финансы', 'Санкт-Петербург', 80000.00, 4.3, 0.87),
  (47, 'Жуков Алексей Дмитриевич', '1991-04-22', 'Бухгалтер', 'accountant2_pass', 14, 'Финансы', 'Санкт-Петербург', 78000.00, 4.2, 0.86),
  (48, 'Чернова Марина Владимировна', '1990-10-11', 'Экономист', 'economist1_pass', 15, 'Финансы', 'Санкт-Петербург', 85000.00, 4.4, 0.88),
  (49, 'Иванов Роман Сергеевич', '1992-06-27', 'Аналитик', 'analyst1_pass', 15, 'Финансы', 'Санкт-Петербург', 82000.00, 4.3, 0.87)
ON CONFLICT (id) DO NOTHING;

-- Sync sequence with highest id
SELECT setval('employees_id_seq', 49, true);
