#!/bin/bash
set -e

echo "=========================================="
echo "Initializing LiveEvent Platform Database"
echo "=========================================="

# Wait for PostgreSQL to be ready
until pg_isready -U "$POSTGRES_USER" -d "$POSTGRES_DB"; do
  echo "Waiting for PostgreSQL to be ready..."
  sleep 2
done

echo "PostgreSQL is ready!"

# Function to run migration files
run_migrations() {
    local migration_dir="/migrations"

    if [ ! -d "$migration_dir" ]; then
        echo "Warning: Migration directory not found at $migration_dir"
        return 0
    fi

    echo ""
    echo "Running database migrations..."
    echo "----------------------------------------"

    # Get all .up.sql files sorted by version
    for migration_file in $(find "$migration_dir" -name "*.up.sql" | sort); do
        local filename=$(basename "$migration_file")
        echo "Applying migration: $filename"

        # Run the migration
        psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -f "$migration_file"

        if [ $? -eq 0 ]; then
            echo "✓ Successfully applied: $filename"
        else
            echo "✗ Failed to apply: $filename"
            exit 1
        fi
    done

    echo "----------------------------------------"
    echo "All migrations completed successfully!"
}

# Create extensions
echo ""
echo "Creating PostgreSQL extensions..."
echo "----------------------------------------"
psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" <<-EOSQL
    -- UUID extension for generating UUIDs
    CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

    -- PostGIS for geospatial queries (venue locations)
    CREATE EXTENSION IF NOT EXISTS "postgis";

    -- pg_trgm for fuzzy text search
    CREATE EXTENSION IF NOT EXISTS "pg_trgm";

    -- btree_gin for multi-column GIN indexes
    CREATE EXTENSION IF NOT EXISTS "btree_gin";

    SELECT 'Extensions created successfully!' as status;
EOSQL

echo "✓ Extensions created"

# Run migrations
run_migrations

# Create additional database users if needed
echo ""
echo "Setting up database users..."
echo "----------------------------------------"
psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" <<-EOSQL
    -- Create read-only user for reporting/analytics
    DO \$\$
    BEGIN
        IF NOT EXISTS (SELECT FROM pg_user WHERE usename = 'liveevent_readonly') THEN
            CREATE USER liveevent_readonly WITH PASSWORD 'readonly123';
            GRANT CONNECT ON DATABASE $POSTGRES_DB TO liveevent_readonly;
            GRANT USAGE ON SCHEMA public TO liveevent_readonly;
            GRANT SELECT ON ALL TABLES IN SCHEMA public TO liveevent_readonly;
            ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO liveevent_readonly;
        END IF;
    END
    \$\$;

    -- Create application user (if different from POSTGRES_USER)
    DO \$\$
    BEGIN
        IF NOT EXISTS (SELECT FROM pg_user WHERE usename = 'liveevent_app') THEN
            CREATE USER liveevent_app WITH PASSWORD 'app123';
            GRANT CONNECT ON DATABASE $POSTGRES_DB TO liveevent_app;
            GRANT USAGE ON SCHEMA public TO liveevent_app;
            GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO liveevent_app;
            GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO liveevent_app;
            ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO liveevent_app;
            ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO liveevent_app;
        END IF;
    END
    \$\$;

    SELECT 'Database users configured!' as status;
EOSQL

echo "✓ Database users configured"

# Verify database setup
echo ""
echo "Verifying database setup..."
echo "----------------------------------------"
psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" <<-EOSQL
    -- List all tables
    SELECT 'Tables:' as info;
    SELECT schemaname, tablename
    FROM pg_tables
    WHERE schemaname = 'public'
    ORDER BY tablename;

    -- List all indexes
    SELECT 'Indexes:' as info;
    SELECT schemaname, tablename, indexname
    FROM pg_indexes
    WHERE schemaname = 'public'
    ORDER BY tablename, indexname;

    -- List all functions
    SELECT 'Functions:' as info;
    SELECT routine_schema, routine_name, routine_type
    FROM information_schema.routines
    WHERE routine_schema = 'public'
    ORDER BY routine_name;

    -- List all triggers
    SELECT 'Triggers:' as info;
    SELECT trigger_schema, trigger_name, event_object_table
    FROM information_schema.triggers
    WHERE trigger_schema = 'public'
    ORDER BY event_object_table, trigger_name;
EOSQL

echo ""
echo "=========================================="
echo "Database initialization completed!"
echo "=========================================="
echo ""
echo "Summary:"
echo "  - Extensions: uuid-ossp, postgis, pg_trgm, btree_gin"
echo "  - Users: liveevent_app, liveevent_readonly"
echo "  - Migrations: All applied successfully"
echo ""
echo "Database is ready for use!"
echo "=========================================="
