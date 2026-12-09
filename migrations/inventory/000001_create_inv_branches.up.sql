
CREATE SCHEMA IF NOT EXISTS inventory;

CREATE OR REPLACE FUNCTION inventory.fn_set_updated_at()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$;

CREATE TABLE inventory.branches (
    id UUID PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    neighborhood VARCHAR(100) NOT NULL,
    street VARCHAR(100) NOT NULL,
    exterior_number VARCHAR(15) NOT NULL,
    interior_number VARCHAR(15),
    zip_code VARCHAR(5) NOT NULL,
    state VARCHAR(100) NOT NULL,
    municipality VARCHAR(100) NOT NULL,
    locality VARCHAR(100) NOT NULL,
    phone_number VARCHAR(15) NOT NULL,
    email VARCHAR(100) NOT NULL,
    status BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_branch_name_cannot_be_empty 
        CHECK (BTRIM(name) <> ''),
    CONSTRAINT chk_branch_neighborhood_cannot_be_empty
        CHECK (BTRIM(neighborhood) <> ''),
    CONSTRAINT chk_branch_street_cannot_be_empty
        CHECK (BTRIM(street) <> ''),
    CONSTRAINT chk_branch_exterior_number_cannot_be_empty
        CHECK (BTRIM(exterior_number) <> ''),
    CONSTRAINT chk_branch_interior_number_valid
        CHECK (interior_number IS NULL OR BTRIM(interior_number) <> ''),
    CONSTRAINT chk_branch_zip_code
        CHECK (zip_code ~ '^[0-9]{5}$'),
    CONSTRAINT chk_branch_state_cannot_be_empty
        CHECK (BTRIM(state) <> ''),
    CONSTRAINT chk_branch_municipality_cannot_be_empty
        CHECK (BTRIM(municipality) <> ''),
    CONSTRAINT chk_branch_locality_cannot_be_empty
        CHECK (BTRIM(locality) <> ''),
    CONSTRAINT chk_branch_phone_number
        CHECK (phone_number ~ '^[0-9]{10}$'),
    CONSTRAINT chk_branch_email
        CHECK (BTRIM(email) <> '' AND email ~ '^[^@\s]+@[^@\s]+\.[^@\s]+$')

);

CREATE INDEX idx_branches_name 
    ON inventory.branches (status, name);

CREATE TRIGGER trg_branches_set_updated_at
    BEFORE UPDATE ON inventory.branches
    FOR EACH ROW
    EXECUTE FUNCTION inventory.fn_set_updated_at();
