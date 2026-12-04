DROP VIEW project_summaries;
DROP TABLE project_transactions;
ALTER TABLE transactions DROP CONSTRAINT transactions_user_id_id_unique;
DROP TABLE project_items;
DROP TABLE projects;
