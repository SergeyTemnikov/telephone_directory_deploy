-- 🔹 Департаменты (используем WHERE NOT EXISTS)

-- Корневой департамент
INSERT INTO departments (name, parent_department_id)
SELECT 'Headquarters', NULL
WHERE NOT EXISTS (SELECT 1 FROM departments WHERE name = 'Headquarters');

-- Основные отделы
INSERT INTO departments (name, parent_department_id)
SELECT 'IT Department', d.department_id
FROM departments d 
WHERE d.name = 'Headquarters' AND d.parent_department_id IS NULL
  AND NOT EXISTS (SELECT 1 FROM departments WHERE name = 'IT Department');

INSERT INTO departments (name, parent_department_id)
SELECT 'HR Department', d.department_id
FROM departments d 
WHERE d.name = 'Headquarters' AND d.parent_department_id IS NULL
  AND NOT EXISTS (SELECT 1 FROM departments WHERE name = 'HR Department');

INSERT INTO departments (name, parent_department_id)
SELECT 'Sales Department', d.department_id
FROM departments d 
WHERE d.name = 'Headquarters' AND d.parent_department_id IS NULL
  AND NOT EXISTS (SELECT 1 FROM departments WHERE name = 'Sales Department');

-- Подотделы IT
INSERT INTO departments (name, parent_department_id)
SELECT 'Backend Team', d.department_id
FROM departments d 
WHERE d.name = 'IT Department' AND d.parent_department_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM departments WHERE name = 'Backend Team');

INSERT INTO departments (name, parent_department_id)
SELECT 'Frontend Team', d.department_id
FROM departments d 
WHERE d.name = 'IT Department' AND d.parent_department_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM departments WHERE name = 'Frontend Team');

-- 🔹 Позиции / Должности
INSERT INTO positions (name)
SELECT 'CEO' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'CEO');
INSERT INTO positions (name)
SELECT 'CTO' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'CTO');
INSERT INTO positions (name)
SELECT 'HR Manager' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'HR Manager');
INSERT INTO positions (name)
SELECT 'Sales Manager' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'Sales Manager');
INSERT INTO positions (name)
SELECT 'Team Lead' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'Team Lead');
INSERT INTO positions (name)
SELECT 'Senior Developer' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'Senior Developer');
INSERT INTO positions (name)
SELECT 'Developer' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'Developer');
INSERT INTO positions (name)
SELECT 'Junior Developer' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'Junior Developer');
INSERT INTO positions (name)
SELECT 'QA Engineer' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'QA Engineer');
INSERT INTO positions (name)
SELECT 'DevOps Engineer' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'DevOps Engineer');
INSERT INTO positions (name)
SELECT 'UI/UX Designer' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'UI/UX Designer');
INSERT INTO positions (name)
SELECT 'Business Analyst' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'Business Analyst');
INSERT INTO positions (name)
SELECT 'Project Manager' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'Project Manager');
INSERT INTO positions (name)
SELECT 'Recruiter' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'Recruiter');
INSERT INTO positions (name)
SELECT 'Sales Representative' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'Sales Representative');

-- 🔹 Сотрудники (используем email для проверки)

-- Руководство
INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id, NULL, 'Александр Петров', 'alexander.petrov@company.com', 'г. Москва, Тверская 1', 'Генеральный директор'
FROM departments d 
WHERE d.name = 'Headquarters' AND d.parent_department_id IS NULL
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'alexander.petrov@company.com');

INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'alexander.petrov@company.com'),
       'Мария Иванова', 'maria.ivanova@company.com', 'г. Москва, Арбат 15', 'Технический директор'
FROM departments d 
WHERE d.name = 'IT Department' AND d.parent_department_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'maria.ivanova@company.com');

-- IT Department - Backend Team
INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'maria.ivanova@company.com'),
       'Дмитрий Сидоров', 'dmitry.sidorov@company.com', 'г. Москва, Ленинский 42', 'Team Lead Backend'
FROM departments d 
WHERE d.name = 'Backend Team'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'dmitry.sidorov@company.com');

INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'dmitry.sidorov@company.com'),
       'Анна Козлова', 'anna.kozlova@company.com', 'г. Москва, Проспект Мира 88', 'Senior Backend Developer'
FROM departments d 
WHERE d.name = 'Backend Team'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'anna.kozlova@company.com');

INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'dmitry.sidorov@company.com'),
       'Иван Новиков', 'ivan.novikov@company.com', 'г. Москва, Кутузовский 25', 'Backend Developer'
FROM departments d 
WHERE d.name = 'Backend Team'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'ivan.novikov@company.com');

INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'dmitry.sidorov@company.com'),
       'Елена Соколова', 'elena.sokolova@company.com', 'г. Москва, Садовая 10', 'Junior Backend Developer'
FROM departments d 
WHERE d.name = 'Backend Team'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'elena.sokolova@company.com');

-- Frontend Team
INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'maria.ivanova@company.com'),
       'Павел Морозов', 'pavel.morozov@company.com', 'г. Москва, Новинский 33', 'Team Lead Frontend'
FROM departments d 
WHERE d.name = 'Frontend Team'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'pavel.morozov@company.com');

INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'pavel.morozov@company.com'),
       'Ольга Васильева', 'olga.vasilieva@company.com', 'г. Москва, Цветной 7', 'Senior Frontend Developer'
FROM departments d 
WHERE d.name = 'Frontend Team'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'olga.vasilieva@company.com');

INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'pavel.morozov@company.com'),
       'Сергей Попов', 'sergey.popov@company.com', 'г. Москва, Большая Дмитровка 12', 'UI/UX Designer'
FROM departments d 
WHERE d.name = 'Frontend Team'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'sergey.popov@company.com');

-- HR Department
INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'alexander.petrov@company.com'),
       'Татьяна Лебедева', 'tatyana.lebedeva@company.com', 'г. Москва, Остоженка 21', 'HR Manager'
FROM departments d 
WHERE d.name = 'HR Department'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'tatyana.lebedeva@company.com');

INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'tatyana.lebedeva@company.com'),
       'Наталья Григорьева', 'natalia.grigorieva@company.com', 'г. Москва, Патриаршие 5', 'Recruiter'
FROM departments d 
WHERE d.name = 'HR Department'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'natalia.grigorieva@company.com');

-- Sales Department
INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'alexander.petrov@company.com'),
       'Андрей Волков', 'andrey.volkov@company.com', 'г. Москва, Тверской бульвар 18', 'Sales Manager'
FROM departments d 
WHERE d.name = 'Sales Department'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'andrey.volkov@company.com');

INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'andrey.volkov@company.com'),
       'Юлия Романова', 'yulia.romanova@company.com', 'г. Москва, Арбат 45', 'Sales Representative'
FROM departments d 
WHERE d.name = 'Sales Department'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'yulia.romanova@company.com');

-- 🔹 Назначение позиций (employee_positions имеет UNIQUE(employee_id, position_id))
-- Используем ON CONFLICT, т.к. это составной PRIMARY KEY

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'alexander.petrov@company.com' AND p.name = 'CEO'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'maria.ivanova@company.com' AND p.name = 'CTO'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'dmitry.sidorov@company.com' AND p.name = 'Team Lead'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'dmitry.sidorov@company.com' AND p.name = 'Senior Developer'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'anna.kozlova@company.com' AND p.name = 'Senior Developer'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'ivan.novikov@company.com' AND p.name = 'Developer'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'elena.sokolova@company.com' AND p.name = 'Junior Developer'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'pavel.morozov@company.com' AND p.name = 'Team Lead'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'olga.vasilieva@company.com' AND p.name = 'Senior Developer'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'sergey.popov@company.com' AND p.name = 'UI/UX Designer'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'tatyana.lebedeva@company.com' AND p.name = 'HR Manager'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'natalia.grigorieva@company.com' AND p.name = 'Recruiter'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'andrey.volkov@company.com' AND p.name = 'Sales Manager'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'yulia.romanova@company.com' AND p.name = 'Sales Representative'
ON CONFLICT (employee_id, position_id) DO NOTHING;

-- 🔹 Телефоны (employee_phones имеет UNIQUE(employee_id, phone_number))
-- Используем ON CONFLICT, т.к. это составное уникальное ограничение

-- Руководство
INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-01'
FROM employees e WHERE e.email = 'alexander.petrov@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;

INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-02'
FROM employees e WHERE e.email = 'maria.ivanova@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;

-- Backend Team
INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-10'
FROM employees e WHERE e.email = 'dmitry.sidorov@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;

INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (999) 111-22-33'
FROM employees e WHERE e.email = 'dmitry.sidorov@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;

INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-11'
FROM employees e WHERE e.email = 'anna.kozlova@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;

INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-12'
FROM employees e WHERE e.email = 'ivan.novikov@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;

INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-13'
FROM employees e WHERE e.email = 'elena.sokolova@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;

-- Frontend Team
INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-20'
FROM employees e WHERE e.email = 'pavel.morozov@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;

INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-21'
FROM employees e WHERE e.email = 'olga.vasilieva@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;

INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-22'
FROM employees e WHERE e.email = 'sergey.popov@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;

-- HR Department
INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-30'
FROM employees e WHERE e.email = 'tatyana.lebedeva@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;

INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-31'
FROM employees e WHERE e.email = 'natalia.grigorieva@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;

-- Sales Department
INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-40'
FROM employees e WHERE e.email = 'andrey.volkov@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;

INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-41'
FROM employees e WHERE e.email = 'yulia.romanova@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;
