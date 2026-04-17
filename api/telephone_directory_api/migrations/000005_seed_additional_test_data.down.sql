-- 🔹 Удаление дополнительных тестовых данных (в обратном порядке)

-- Телефоны новых сотрудников
DELETE FROM employee_phones 
WHERE phone_number IN (
    '+7 (495) 123-45-50', '+7 (999) 555-66-77',  -- Михаил
    '+7 (495) 123-45-60',                          -- Екатерина
    '+7 (495) 123-45-70',                          -- Алексей
    '+7 (495) 123-45-71'                           -- Виктор
);

-- Позиции новых сотрудников
DELETE FROM employee_positions 
WHERE employee_id IN (
    SELECT employee_id FROM employees 
    WHERE email IN (
        'mikhail.orlov@company.com',
        'ekaterina.volkova@company.com',
        'alexey.morozov@company.com',
        'viktor.sokolov@company.com'
    )
);

-- Новые сотрудники
DELETE FROM employees 
WHERE email IN (
    'mikhail.orlov@company.com',
    'ekaterina.volkova@company.com',
    'alexey.morozov@company.com',
    'viktor.sokolov@company.com'
);

-- Новые позиции
DELETE FROM positions WHERE name IN (
    'DevOps Engineer', 'QA Lead', 
    'Enterprise Account Manager', 'Solutions Architect'
);

-- Новые департаменты
DELETE FROM departments WHERE name IN (
    'QA Team', 'Enterprise Sales', 'Infrastructure'
);
