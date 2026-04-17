-- 🔹 Новые подотделы для тестирования глубокой иерархии

-- Внутри IT Department → добавляем QA Team
INSERT INTO departments (name, parent_department_id)
SELECT 'QA Team', d.department_id
FROM departments d 
WHERE d.name = 'IT Department' AND d.parent_department_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM departments WHERE name = 'QA Team');

-- Внутри Sales Department → добавляем Enterprise Sales
INSERT INTO departments (name, parent_department_id)
SELECT 'Enterprise Sales', d.department_id
FROM departments d 
WHERE d.name = 'Sales Department' AND d.parent_department_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM departments WHERE name = 'Enterprise Sales');

-- Внутри Backend Team → добавляем Infrastructure (для DevOps)
INSERT INTO departments (name, parent_department_id)
SELECT 'Infrastructure', d.department_id
FROM departments d 
WHERE d.name = 'Backend Team'
  AND NOT EXISTS (SELECT 1 FROM departments WHERE name = 'Infrastructure');

-- 🔹 Новые позиции для расширенного тестирования
INSERT INTO positions (name)
SELECT 'DevOps Engineer' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'DevOps Engineer');
INSERT INTO positions (name)
SELECT 'QA Lead' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'QA Lead');
INSERT INTO positions (name)
SELECT 'Enterprise Account Manager' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'Enterprise Account Manager');
INSERT INTO positions (name)
SELECT 'Solutions Architect' WHERE NOT EXISTS (SELECT 1 FROM positions WHERE name = 'Solutions Architect');

-- 🔹 Сотрудники с кросс-департаментным подчинением

-- 1. Сотрудник с НЕСКОЛЬКИМИ должностями (основная цель теста)
-- Михаил Орлов: работает в Infrastructure, но имеет 3 позиции: DevOps + Senior Dev + Solutions Architect
INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'dmitry.sidorov@company.com'),  -- Подчиняется Дмитрию из Backend
       'Михаил Орлов', 'mikhail.orlov@company.com', 'г. Москва, Рублёвское шоссе 50', 'DevOps & Solutions Architect'
FROM departments d 
WHERE d.name = 'Infrastructure'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'mikhail.orlov@company.com');

-- Назначаем Михаилу НЕСКОЛЬКО позиций (ключевой тест!)
INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'mikhail.orlov@company.com' AND p.name = 'DevOps Engineer'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'mikhail.orlov@company.com' AND p.name = 'Senior Developer'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'mikhail.orlov@company.com' AND p.name = 'Solutions Architect'
ON CONFLICT (employee_id, position_id) DO NOTHING;

-- Телефоны для Михаила
INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-50'
FROM employees e WHERE e.email = 'mikhail.orlov@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;
INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (999) 555-66-77'
FROM employees e WHERE e.email = 'mikhail.orlov@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;


-- 2. КРОСС-ДЕПАРТАМЕНТНОЕ ПОДЧИНЕНИЕ: сотрудник QA Team подчиняется сотруднику из Backend Team
-- Екатерина Волкова (QA) подчиняется Анне Козловой (Backend Senior Dev)
INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'anna.kozlova@company.com'),  -- Подчиняется Анне из Backend!
       'Екатерина Волкова', 'ekaterina.volkova@company.com', 'г. Москва, Профсоюзная 90', 'QA Automation Lead'
FROM departments d 
WHERE d.name = 'QA Team'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'ekaterina.volkova@company.com');

-- Позиции для Екатерины
INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'ekaterina.volkova@company.com' AND p.name = 'QA Lead'
ON CONFLICT (employee_id, position_id) DO NOTHING;

INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'ekaterina.volkova@company.com' AND p.name = 'Senior Developer'
ON CONFLICT (employee_id, position_id) DO NOTHING;

-- Телефоны для Екатерины
INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-60'
FROM employees e WHERE e.email = 'ekaterina.volkova@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;


-- 3. Enterprise Sales: сотрудник подчиняется менеджеру из другого отдела
-- Алексей Морозов (Enterprise) подчиняется Андрею Волкову (Sales Manager из родительского отдела)
INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'andrey.volkov@company.com'),  -- Подчиняется Андрею из Sales
       'Алексей Морозов', 'alexey.morozov@company.com', 'г. Москва, Кутузовский проспект 36', 'Enterprise Account Manager'
FROM departments d 
WHERE d.name = 'Enterprise Sales'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'alexey.morozov@company.com');

-- Позиция для Алексея
INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'alexey.morozov@company.com' AND p.name = 'Enterprise Account Manager'
ON CONFLICT (employee_id, position_id) DO NOTHING;

-- Телефоны для Алексея
INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-70'
FROM employees e WHERE e.email = 'alexey.morozov@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;


-- 4. Ещё один сотрудник в Infrastructure для тестирования цепочки подчинения
-- Подчиняется Михаилу (который сам подчиняется Дмитрию)
INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
SELECT d.department_id,
       (SELECT employee_id FROM employees WHERE email = 'mikhail.orlov@company.com'),  -- Подчиняется Михаилу
       'Виктор Соколов', 'viktor.sokolov@company.com', 'г. Москва, Мичуринский проспект 15', 'Junior DevOps'
FROM departments d 
WHERE d.name = 'Infrastructure'
  AND NOT EXISTS (SELECT 1 FROM employees WHERE email = 'viktor.sokolov@company.com');

-- Позиция для Виктора
INSERT INTO employee_positions (employee_id, position_id)
SELECT e.employee_id, p.position_id
FROM employees e, positions p
WHERE e.email = 'viktor.sokolov@company.com' AND p.name = 'Junior Developer'
ON CONFLICT (employee_id, position_id) DO NOTHING;

-- Телефоны для Виктора
INSERT INTO employee_phones (employee_id, phone_number)
SELECT e.employee_id, '+7 (495) 123-45-71'
FROM employees e WHERE e.email = 'viktor.sokolov@company.com'
ON CONFLICT (employee_id, phone_number) DO NOTHING;
