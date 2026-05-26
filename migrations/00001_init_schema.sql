-- Таблица подразделений
CREATE TABLE IF NOT EXISTS departments (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    parent_id BIGINT REFERENCES departments(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Индекс для быстрого поиска по родительскому подразделению
CREATE INDEX IF NOT EXISTS idx_departments_parent_id ON departments(parent_id);

-- Уникальный индекс на имя подразделения в рамках одного родителя
CREATE UNIQUE INDEX IF NOT EXISTS idx_departments_name_parent ON departments(name, COALESCE(parent_id, -1));

-- Таблица сотрудников
CREATE TABLE IF NOT EXISTS employees (
    id BIGSERIAL PRIMARY KEY,
    department_id BIGINT NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    full_name VARCHAR(200) NOT NULL,
    position VARCHAR(200) NOT NULL,
    hired_at DATE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Индекс для быстрого поиска сотрудников по подразделению
CREATE INDEX IF NOT EXISTS idx_employees_department_id ON employees(department_id);

DROP INDEX IF EXISTS idx_employees_department_id;
DROP INDEX IF EXISTS idx_departments_name_parent;
DROP INDEX IF EXISTS idx_departments_parent_id;
DROP TABLE IF EXISTS employees;
DROP TABLE IF EXISTS departments;