

DROP TRIGGER IF EXISTS trg_branches_set_updated_at ON inventory.branches;
DROP TABLE IF EXISTS inventory.branches;
DROP FUNCTION IF EXISTS inventory.fn_set_updated_at();
DROP SCHEMA IF EXISTS inventory;