package database

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"github.com/diegofxm/gofast/internal/config"
	_ "modernc.org/sqlite" // Pure Go SQLite driver (no CGO required)
)

// DatabaseDriver interface for all database drivers
type DatabaseDriver interface {
	GetDialector(config config.DatabaseConfig) gorm.Dialector
	GetSQLType(fieldType string) string
	RequiresServer() bool
	GetDriverName() string
}


// MySQLDriver implementation
type MySQLDriver struct{}

func (d *MySQLDriver) GetDialector(config config.DatabaseConfig) gorm.Dialector {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.User, config.Password, config.Host, config.Port, config.Name)
	return mysql.Open(dsn)
}

func (d *MySQLDriver) GetSQLType(fieldType string) string {
	switch fieldType {
	case "uuid": return "CHAR(36)"
	case "string": return "VARCHAR(255)"
	case "text": return "TEXT"
	case "int": return "INT"
	case "bigint": return "BIGINT"
	case "float": return "FLOAT"
	case "decimal": return "DECIMAL(10,2)"
	case "bool": return "BOOLEAN"
	case "timestamp": return "TIMESTAMP"
	case "date": return "DATE"
	case "json": return "JSON"
	default: return "VARCHAR(255)"
	}
}

func (d *MySQLDriver) RequiresServer() bool { return true }
func (d *MySQLDriver) GetDriverName() string { return "mysql" }

// PostgreSQLDriver implementation
type PostgreSQLDriver struct{}

func (d *PostgreSQLDriver) GetDialector(config config.DatabaseConfig) gorm.Dialector {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=UTC",
		config.Host, config.User, config.Password, config.Name, config.Port)
	return postgres.Open(dsn)
}

func (d *PostgreSQLDriver) GetSQLType(fieldType string) string {
	switch fieldType {
	case "uuid": return "UUID"
	case "string": return "VARCHAR(255)"
	case "text": return "TEXT"
	case "int": return "INTEGER"
	case "bigint": return "BIGINT"
	case "float": return "REAL"
	case "decimal": return "DECIMAL(10,2)"
	case "bool": return "BOOLEAN"
	case "timestamp": return "TIMESTAMP"
	case "date": return "DATE"
	case "json": return "JSONB"
	default: return "VARCHAR(255)"
	}
}

func (d *PostgreSQLDriver) RequiresServer() bool { return true }
func (d *PostgreSQLDriver) GetDriverName() string { return "postgres" }

// SQLiteDriver implementation
type SQLiteDriver struct{}

func (d *SQLiteDriver) GetDialector(config config.DatabaseConfig) gorm.Dialector {
	// Use modernc.org/sqlite driver directly (no CGO required)
	return sqlite.Dialector{
		DriverName: "sqlite",
		DSN:        config.Name,
	}
}

func (d *SQLiteDriver) GetSQLType(fieldType string) string {
	switch fieldType {
	case "uuid": return "TEXT"
	case "string": return "TEXT"
	case "text": return "TEXT"
	case "int": return "INTEGER"
	case "bigint": return "INTEGER"
	case "float": return "REAL"
	case "decimal": return "REAL"
	case "bool": return "INTEGER"
	case "timestamp": return "DATETIME"
	case "date": return "DATE"
	case "json": return "TEXT"
	default: return "TEXT"
	}
}

func (d *SQLiteDriver) RequiresServer() bool { return false }
func (d *SQLiteDriver) GetDriverName() string { return "sqlite" }

// GetDriver returns the appropriate database driver
func GetDriver(cfg config.DatabaseConfig) (DatabaseDriver, error) {
	switch cfg.Driver {
	case "sqlite":
		return &SQLiteDriver{}, nil
	case "mysql":
		return &MySQLDriver{}, nil
	case "postgres":
		return &PostgreSQLDriver{}, nil
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.Driver)
	}
}
