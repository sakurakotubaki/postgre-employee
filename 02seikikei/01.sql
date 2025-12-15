-- 社員テーブル --
CREATE TABLE employee (
    employee_code VARCHAR(25) PRIMARY KEY,
    employee_id VARCHAR(25),
    company_name CHAR(25) NOT NULL,
    age INT,
    department_code CHAR(25),
    department_name CHAR(25)
);

-- 会社テーブル --
CREATE TABLE company (
    company_code VARCHAR(25) PRIMARY KEY,
    company_name CHAR(25) NOT NULL,
);

--　ダミーデータ employee --
INSERT INTO employee (employee_code, employee_id, company_name, age, department_code, department_name) VALUES
('C0001', '000A', 'A商事', 28, 'D001', '営業部'),
('C0002', '000B', 'A商事', 35, 'D002', '企画部'),
('C0003', '000C', 'C商事', 25, 'D002', '企画部');

-- 　ダミーデータ company --
INSERT INTO company (company_code, company_name) VALUES
('C0001', 'A商事'),
('C0002', 'B商事'),
('C0003', 'C商事');

SELECT * FROM employee;
SELECT * FROM company;