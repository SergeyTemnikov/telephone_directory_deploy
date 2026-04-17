CREATE TABLE IF NOT EXISTS users (
	user_id SERIAL PRIMARY KEY,
	email VARCHAR(50) UNIQUE NOT NULL,
	password_hash TEXT NOT NULL,
	end_date_of_access DATE NOT NULL,
	active_status BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS roles (
    role_id SERIAL PRIMARY KEY,
    name VARCHAR(30) UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id INT NOT NULL,
    role_id INT NOT NULL,
    PRIMARY KEY (user_id, role_id),
    FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE,
    FOREIGN KEY (role_id) REFERENCES roles (role_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS departments (
    department_id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    parent_department_id INT,
    FOREIGN KEY (parent_department_id) REFERENCES departments (department_id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS positions (
    position_id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS employees (
    employee_id SERIAL PRIMARY KEY,
    department_id INT,
    manager_id INT,
    full_name VARCHAR(100) NOT NULL,
    email VARCHAR(50) NOT NULL,
    address VARCHAR(100) NOT NULL,
    comment VARCHAR(150),
    FOREIGN KEY (department_id) REFERENCES departments (department_id) ON DELETE SET NULL,
    FOREIGN KEY (manager_id) REFERENCES employees (employee_id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS employee_positions (
    employee_position_id SERIAL PRIMARY KEY,
    employee_id INT NOT NULL,
    position_id INT NOT NULL,
    UNIQUE(employee_id, position_id),
    FOREIGN KEY (employee_id) REFERENCES employees (employee_id) ON DELETE CASCADE,
    FOREIGN KEY (position_id) REFERENCES positions (position_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS employee_phones (
    employee_phone_id SERIAL PRIMARY KEY,
    employee_id INT NOT NULL,
    phone_number VARCHAR(20) NOT NULL,
    UNIQUE(employee_id, phone_number),
    FOREIGN KEY (employee_id) REFERENCES employees (employee_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_employees_department ON employees(department_id);
CREATE INDEX IF NOT EXISTS idx_employees_email ON employees(email);