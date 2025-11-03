# GoFast

Dynamic and powerful Go backend framework with database-agnostic migrations.

GoFast includes:
- **Dynamic REST API** generation from numbered migration files
- **MySQL & PostgreSQL** support with smart migrations and foreign key support  
- **Built-in authentication** with JWT tokens and superuser management
- **Interactive API documentation** with Swagger UI
- **Single binary deployment** - no dependencies required

## Quick Start

**Build from source:**
```bash
go build -o gofast.exe cmd/gofast/main.go
```

**Start the server (interactive setup):**
```bash
./gofast serve
```

GoFast will guide you through database and authentication setup, then create:
```
data/
├── config.json                    # System configuration
└── migrations/
    └── 0001_products_table.json   # Example user collection
```

Visit http://localhost:3000/docs/ for interactive API documentation.

## Creating Migrations

**⚠️ IMPORTANT:** Always use numbered migration files to avoid conflicts.

**Create new migration:**
```bash
# Next available number (e.g., if 0001 exists, create 0002)
data/migrations/0002_products_table.json
```

**Migration file format:**
```json
{
  "name": "products",
  "fields": [
    {"name": "id", "type": "uuid", "primary": true},
    {"name": "name", "type": "string", "required": true},
    {"name": "price", "type": "decimal"},
    {"name": "category_id", "type": "uuid", "relation": "categories.id"}
  ]
}
```

**Migration order matters:**
- `0001_categories_table.json` (no dependencies)
- `0002_products_table.json` (depends on categories)
- `0003_orders_table.json` (depends on products)

## Commands

```bash
./gofast serve      # Start API server
./gofast migrate    # Run database migrations  
./gofast validate   # Validate configuration
```

## Field Types & Relations

**Supported types:** `uuid`, `string`, `text`, `int`, `bigint`, `float`, `decimal`, `bool`, `timestamp`, `date`, `json`

**Relations:** Use `"relation": "table.column"` format (e.g., `"categories.id"`) to create foreign key relationships.

**Field attributes:**
- `"primary": true` - Primary key
- `"required": true` - NOT NULL constraint  
- `"unique": true` - UNIQUE constraint

## Database Support

- **MySQL** - Production ready
- **PostgreSQL** - Full support with automatic fallbacks

## Contributing

GoFast is free and open source project licensed under the MIT License. 

Contributions, bug reports, and feature requests are welcome through GitHub issues and pull requests.

## License

MIT
