# GoFast Dynamic API v0.1.3

🚀 **Professional Headless CMS & API Framework** - Built for modern applications

GoFast is a powerful, single-binary backend solution that generates dynamic REST APIs from simple JSON migrations. Perfect for headless CMS, e-commerce backends, and rapid API development.

## ✨ Key Features

- 🎯 **Dynamic REST API** - Auto-generated from JSON migrations
- 📁 **Digital Asset Library** - Complete file management with thumbnails
- 🔐 **Built-in Authentication** - JWT tokens with role-based access
- 🗄️ **Multi-Database Support** - SQLite, MySQL, PostgreSQL
- 📚 **Interactive Documentation** - Auto-generated Swagger UI
- 📦 **Single Binary Deployment** - Zero dependencies
- 🏗️ **Professional Architecture** - Clean storage structure

## Quick Start

**Build from source:**
```bash
go build -o gofast cmd/gofast/main.go
# On Windows: go build -o gofast.exe cmd/gofast/main.go
```

**Getting started (3 steps):**
```bash
./gofast setup    # Interactive configuration
./gofast migrate  # Create database tables
./gofast serve    # Start the server
```

**All available commands:**
```bash
./gofast setup                    # Interactive setup
./gofast serve                    # Start API server
./gofast migrate                  # Run database migrations  
./gofast validate                 # Validate configuration
./gofast add:migration <name>     # Create new migration
```

GoFast creates a clean, professional structure:
```
gofast.exe         # Your binary
.env               # Configuration
storage/           # All data here (created automatically)
├── data.db        # SQLite database
├── migrations/    # Collection definitions
└── library/       # Digital assets (created when first file uploaded)
    ├── files/     # Original files
    └── thumbs/    # Auto-generated thumbnails
```

**Note:** Directories like `library/`, `logs/`, and `cache/` are created on-demand when needed.

🌐 **Access your API:**
- **API Docs:** http://localhost:3000/docs/
- **Health Check:** http://localhost:3000/health
- **Login:** http://localhost:3000/auth/login

## 📋 Creating Collections

**Generate migrations automatically:**
```bash
./gofast add:migration products    # Creates: storage/migrations/0001_add_products_table.json
./gofast add:migration categories  # Creates: storage/migrations/0002_add_categories_table.json
./gofast add:migration orders      # Creates: storage/migrations/0003_add_orders_table.json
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
- `0001_add_categories_table.json` (no dependencies)
- `0002_add_products_table.json` (depends on categories)
- `0003_add_orders_table.json` (depends on products)

**All migration files are stored in:** `storage/migrations/`

## 📁 Digital Asset Library

GoFast includes a complete file management system:

**Upload files:**
```bash
curl -X POST http://localhost:3000/api/library/upload \
  -F "file=@image.jpg" \
  -F "title=Product Image" \
  -F "description=Main product photo"
```

**Library endpoints:**
- `POST /api/library/upload` - Upload files
- `GET /api/library/assets` - List all assets
- `GET /api/library/assets?type=image` - Filter by type
- `GET /api/library/assets?q=search` - Search assets
- `GET /files/:id` - Serve original file
- `GET /files/:id/thumb` - Serve thumbnail

**Features:**
- ✅ **Auto thumbnails** for images
- ✅ **File validation** (type, size, security)
- ✅ **Metadata extraction** (dimensions, etc.)
- ✅ **Search & filtering**
- ✅ **Relation linking** to collections

## Field Types & Relations

**Supported types:** `uuid`, `string`, `text`, `int`, `bigint`, `float`, `decimal`, `bool`, `timestamp`, `date`, `json`

**Relations:** Use `"relation": "table.column"` format (e.g., `"categories.id"`) to create foreign key relationships.

**Field attributes:**
- `"primary": true` - Primary key
- `"required": true` - NOT NULL constraint  
- `"unique": true` - UNIQUE constraint

## 🗄️ Database Support

- **SQLite** - Default, zero-config, perfect for development and small deployments
- **MySQL** - Production ready with full feature support
- **PostgreSQL** - Enterprise-grade with advanced features

## 🚀 Production Deployment

**Single binary deployment:**
```bash
# Build
go build -o gofast cmd/gofast/main.go

# Deploy (copy these 3 items)
gofast          # Your binary (gofast.exe on Windows)
.env            # Configuration  
storage/        # All your data
```

**Environment variables (.env):**
```bash
DB_DRIVER=sqlite
DB_NAME=storage/data.db
JWT_SECRET=your-secret-key
SERVER_PORT=3000
```

## 🎯 Use Cases

- **Headless CMS** - Content management for websites/apps
- **E-commerce Backend** - Products, orders, inventory
- **API Prototyping** - Rapid development and testing
- **Digital Asset Management** - File storage with metadata
- **Multi-tenant Applications** - Dynamic schema per tenant

## 📚 API Examples

**Create a product:**
```bash
curl -X POST http://localhost:3000/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{"name": "iPhone 15", "price": 999.99, "sku": "IP15-128"}'
```

**Upload product image:**
```bash
curl -X POST http://localhost:3000/api/library/upload \
  -F "file=@iphone15.jpg" \
  -F "related_to=products:uuid-here"
```

**Get products with images:**
```bash
curl http://localhost:3000/api/v1/products
curl http://localhost:3000/api/library/assets?related_to=products:uuid
```

## 🤝 Contributing

GoFast is free and open source under the MIT License.

Contributions, bug reports, and feature requests are welcome!

## 📄 License

MIT License - see LICENSE file for details.
