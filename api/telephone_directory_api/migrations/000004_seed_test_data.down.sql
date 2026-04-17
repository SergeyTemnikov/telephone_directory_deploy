-- Удаляем в обратном порядке из-за внешних ключей

-- Телефоны
DELETE FROM employee_phones 
WHERE phone_number LIKE '+7 (495) 123-45-%' 
   OR phone_number LIKE '+7 (999) 111-22-33';

-- Позиции сотрудников
DELETE FROM employee_positions 
WHERE employee_id IN (
    SELECT employee_id FROM employees WHERE email LIKE '%@company.com'
);

-- Сотрудники
DELETE FROM employees WHERE email LIKE '%@company.com';

-- Позиции
DELETE FROM positions WHERE name IN (
    'CEO', 'CTO', 'HR Manager', 'Sales Manager', 'Team Lead',
    'Senior Developer', 'Developer', 'Junior Developer', 'QA Engineer',
    'DevOps Engineer', 'UI/UX Designer', 'Business Analyst',
    'Project Manager', 'Recruiter', 'Sales Representative'
);

-- Департаменты
DELETE FROM departments WHERE name IN (
    'Backend Team', 'Frontend Team',
    'IT Department', 'HR Department', 'Sales Department',
    'Headquarters'
);
