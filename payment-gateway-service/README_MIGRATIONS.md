# Payment Gateway Service - Database Migrations

This service uses [Goose](https://github.com/pressly/goose) for database migrations.

## Migration Files

Migration files are located in the `db/migration` directory. Each migration file follows the Goose naming convention:
- `00001_payment_gateway.sql` - First migration
- `00002_another_migration.sql` - Second migration
- etc.

## Running Migrations

### Using the Migration Script

You can run migrations using the provided scripts:

**On Unix/Linux/Mac:**
```bash
./migrate.sh
```

**On Windows:**
```cmd
migrate.bat
```

### Manual Migration Commands

You can also run migrations manually:

```bash
# Apply all migrations
go run cmd/migrate/main.go up

# Rollback all migrations
go run cmd/migrate/main.go down

# Apply a specific number of migrations
go run cmd/migrate/main.go up 1

# Rollback a specific number of migrations
go run cmd/migrate/main.go down 1
```

## Creating New Migrations

To create a new migration:

1. Create a new file in `db/migration` with the next sequential number:
   ```bash
   touch db/migration/00002_add_new_table.sql
   ```

2. Add your migration content using the Goose format:
   ```sql
   -- +goose Up
   -- +goose StatementBegin
   CREATE TABLE new_table (
       id SERIAL PRIMARY KEY,
       name VARCHAR(100) NOT NULL
   );
   -- +goose StatementEnd

   -- +goose Down
   -- +goose StatementBegin
   DROP TABLE IF EXISTS new_table;
   -- +goose StatementEnd
   ```

## Docker Integration

When running in Docker, migrations are automatically applied when the container starts, before the application is launched. This is handled in the Dockerfile:

```dockerfile
CMD ./migrate up && ./payment-gateway-service
```

This ensures that the database schema is always up-to-date when the service starts.