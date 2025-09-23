# Order Management Service - Database Migrations

This service uses [Flyway](https://flywaydb.org/) for database migrations.

## Migration Files

Migration files are located in the `src/main/resources/db/migration` directory. Each migration file follows the Flyway naming convention:
- `V1.0.0__create_users_table.sql` - First migration
- `V1.0.1__create_order_tables.sql` - Second migration
- `V1.0.2__add_foreign_key_constraints.sql` - Third migration
- etc.

## How Migrations Work

Flyway is configured to run automatically when the application starts. This is controlled by the following settings in `src/main/resources/application.yml`:

```yaml
spring:
  flyway:
    enabled: true
    locations: classpath:db/migration
    schemas: order_management
    baseline-version: 1
```

When the application starts, Flyway will:
1. Check the database for the `flyway_schema_history` table
2. If it doesn't exist, create it and apply all migrations
3. If it exists, apply only new migrations that haven't been run yet

## Creating New Migrations

To create a new migration:

1. Create a new file in `src/main/resources/db/migration` with the next version number:
   ```
   V1.0.3__add_new_feature.sql
   ```

2. Add your migration content:
   ```sql
   CREATE TABLE new_table (
       id SERIAL PRIMARY KEY,
       name VARCHAR(100) NOT NULL
   );
   ```

## Running Migrations Manually

You can also run migrations manually using the Flyway Maven plugin:

```bash
# Apply all migrations
mvn flyway:migrate

# Clean the database (dangerous!)
mvn flyway:clean

# Show migration info
mvn flyway:info
```

Note: The database credentials for manual migration commands should be configured in your Maven settings or passed as system properties.

## Docker Integration

When running in Docker, migrations are automatically applied when the container starts, as Flyway is enabled in the application configuration. This ensures that the database schema is always up-to-date when the service starts.