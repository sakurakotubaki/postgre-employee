-- 社員テーブル --
CREATE TABLE employee (
    employee_code VARCHAR(25) PRIMARY KEY,
    employee_id VARCHAR(25),
    company_name CHAR(25) NOT NULL,
    age INT,
    department_code CHAR(25)
);

-- 会社テーブル --
CREATE TABLE company (
    company_code VARCHAR(25) PRIMARY KEY,
    company_name CHAR(25) NOT NULL
);

-- 部門テーブル --
CREATE TABLE department (
    department_code VARCHAR(25) PRIMARY KEY,
    department_name CHAR(25) NOT NULL
);

--　ダミーデータ employee --
INSERT INTO employee (employee_code, employee_id, company_name, age, department_code) VALUES
('C0001', '000A', 'A商事', 28, 'D001'),
('C0002', '000B', 'A商事', 35, 'D002'),
('C0003', '000C', 'C商事', 25, 'D002');

-- 　ダミーデータ company --
INSERT INTO company (company_code, company_name) VALUES
('C0001', 'A商事'),
('C0002', 'B商事'),
('C0003', 'C商事');

-- 　ダミーデータ department --
INSERT INTO department (department_code, department_name) VALUES
('D001', '営業部'),
('D002', '企画部'),
('D003', '総務部');

SELECT * FROM employee;
SELECT * FROM company;
SELECT * FROM department;

-- 内部結合して元に戻す --
SELECT 
    e.employee_code,
    e.employee_id,
    e.age,
    c.company_name,
    d.department_name
FROM 
    employee e
INNER JOIN company c ON e.company_name = c.company_name
INNER JOIN department d ON e.department_code = d.department_code;