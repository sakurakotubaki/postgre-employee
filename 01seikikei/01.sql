-- 社員テーブル --
CREATE TABLE employee (
    employee_code VARCHAR(25) PRIMARY KEY,
    company_name CHAR(25) NOT NULL,
    employee_id VARCHAR(25),
    employee_name CHAR(25) NOT NULL,
    age INT,
    department_code CHAR(25),
    department_name CHAR(25)
);

--　ダミーデータ --
INSERT INTO employee (employee_code, company_name, employee_id, employee_name, age, department_code, department_name) VALUES
('C0001', 'A商事', '000A', '山田太郎', 28, 'D001', '営業部'),
('C0002', 'A商事', '000B', '鈴木一郎', 35, 'D002', '企画部'),
('C0003', 'B商事', '000C', '佐藤花子', 30, 'D001', '営業部'),
('C0004', 'B商事', '000D', '高橋次郎', 40, 'D003', '総務部'),
('C0005', 'C商事', '000E', '田中三郎', 25, 'D002', '企画部');

SELECT * FROM employee;