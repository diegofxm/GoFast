# GoFast

Dynamic and powerful Go backend framework, built with a database-agnostic core.

GoFast includes:
- **Dynamic REST API** generation from JSON configuration
- **MySQL database** with smart migrations and foreign key support  
- **Built-in authentication** with JWT tokens and superuser management
- **Interactive API documentation** with Swagger UI
- **Single binary deployment** - no dependencies required

## Overview

### Use as standalone app
Download the prebuilt executable and run `./gofast serve` in your project directory.

### Use as a Go framework
GoFast is distributed as a regular Go library package which allows you to build custom business logic while maintaining a single portable executable.

## Quick Start

**Install Go 1.21+** (if you haven't already)

**Build from source:**
```bash
go build -o gofast.exe cmd/gofast/main.go
```

**Create configuration** (`collections.json`):
```json
{
  "database": {
    "host": "localhost", "port": 3306, "name": "gofast_db",
    "user": "root", "password": ""
  },
  "auth": {
    "superuser": {"email": "admin@gofast.dev", "password": "admin123"},
    "jwt_secret": "your-secret-key"
  },
  "collections": [
    {
      "name": "users",
      "fields": [
        {"name": "id", "type": "uuid", "primary": true},
        {"name": "email", "type": "string", "required": true, "unique": true},
        {"name": "name", "type": "string"}
      ]
    }
  ]
}
```

**Start the server:**
```bash
./gofast serve
```

Visit http://localhost:3000/docs/ for interactive API documentation.

## Commands

```bash
./gofast serve      # Start API server
./gofast migrate    # Run database migrations  
./gofast validate   # Validate configuration
```

## Field Types & Relations

**Supported types:** `uuid`, `string`, `text`, `int`, `bigint`, `float`, `decimal`, `bool`, `timestamp`, `date`, `json`

**Relations:** Use `"relation": "table.field"` to create foreign key relationships.

## Contributing

GoFast is free and open source project licensed under the MIT License. 

Contributions, bug reports, and feature requests are welcome through GitHub issues and pull requests.

## License

MIT
