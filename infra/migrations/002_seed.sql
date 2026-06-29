INSERT INTO companies (name)
VALUES ('Demo Company');

INSERT INTO users (email, name)
VALUES ('owner@demo.com', 'Demo Owner');

INSERT INTO company_users (company_id, user_id, role)
SELECT c.id, u.id, 'owner'
FROM companies c
CROSS JOIN users u
WHERE c.name = 'Demo Company'
AND u.email = 'owner@demo.com';

INSERT INTO employees (company_id, employee_number, name, email, basic_salary)
SELECT id, 'EMP001', 'Budi Santoso', 'budi@demo.com', 5000000
FROM companies
WHERE name = 'Demo Company';

INSERT INTO employees (company_id, employee_number, name, email, basic_salary)
SELECT id, 'EMP002', 'Siti Aminah', 'siti@demo.com', 6500000
FROM companies
WHERE name = 'Demo Company';