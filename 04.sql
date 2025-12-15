-- 1. 会社テーブル (参照される側なので先に作成)
CREATE TABLE company (
    company_code VARCHAR(25) PRIMARY KEY,
    company_name VARCHAR(25) NOT NULL
);

-- 2. 部門テーブル (参照される側なので先に作成)
CREATE TABLE department (
    department_code VARCHAR(25) PRIMARY KEY,
    department_name VARCHAR(25) NOT NULL
);

-- 3. 社員テーブル
CREATE TABLE employee (
    employee_code VARCHAR(25) PRIMARY KEY,
    employee_id VARCHAR(25),
    age INT,
    
    -- 変更点: 名前ではなくコードで管理
    company_code VARCHAR(25) NOT NULL,
    department_code VARCHAR(25),

    -- 変更点: 外部キー制約を追加
    FOREIGN KEY (company_code) REFERENCES company(company_code),
    FOREIGN KEY (department_code) REFERENCES department(department_code)
);

-- データ登録 (会社と部門を先に登録する必要があります)
INSERT INTO company (company_code, company_name) VALUES
('C0001', 'A商事'),
('C0002', 'B商事'),
('C0003', 'C商事');

INSERT INTO department (department_code, department_name) VALUES
('D001', '営業部'),
('D002', '企画部'),
('D003', '総務部');

-- 社員データの登録 (company_name ではなく company_code を指定)
INSERT INTO employee (employee_code, employee_id, age, company_code, department_code) VALUES
('E0001', '000A', 28, 'C0001', 'D001'), -- A商事のコード C0001 を指定
('E0002', '000B', 35, 'C0001', 'D002'),
('E0003', '000C', 25, 'C0003', 'D002');

-- アプリケーションで使う結合クエリ
SELECT 
    e.employee_code,
    e.employee_id,
    c.company_name, -- 結合して名前を取得
    d.department_name
FROM 
    employee e
    JOIN company c ON e.company_code = c.company_code
    JOIN department d ON e.department_code = d.department_code;