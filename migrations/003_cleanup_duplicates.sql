-- Cleanup duplicates created by previous seed duplication (development only)
-- If a fresh DB, this will simply ensure the sequence is correct.

-- Delete rows beyond the intended 49 seeded employees
DELETE FROM employees WHERE id > 49;

-- Re-sync sequence to 49 so next insert gets 50
SELECT setval('employees_id_seq', GREATEST( (SELECT COALESCE(MAX(id),0) FROM employees), 49), true);
