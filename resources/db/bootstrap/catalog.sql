CREATE SCHEMA IF NOT EXISTS catalog;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'user_catalog') THEN
        CREATE ROLE user_catalog LOGIN PASSWORD 'catalog-user-password';
    END IF;
END
$$;

REVOKE ALL ON SCHEMA catalog FROM PUBLIC;
GRANT USAGE ON SCHEMA catalog TO user_catalog;
GRANT SELECT ON ALL TABLES IN SCHEMA catalog TO user_catalog;
ALTER DEFAULT PRIVILEGES FOR ROLE bbs_root IN SCHEMA catalog
    GRANT SELECT ON TABLES TO user_catalog;
