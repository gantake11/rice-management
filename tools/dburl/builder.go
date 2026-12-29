package main

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strings"
)

// Config holds the parameters used to build a database connection URL.
type Config struct {
	Type     string
	Format   string // uri, jdbc, go-dsn
	Host     string
	Port     string
	User     string
	Password string
	Database string
	Params   map[string]string
	Mask     bool
}

// SupportedDBTypes lists canonical DB types.
var SupportedDBTypes = []string{
	"mysql",
	"postgres",
	"sqlite",
	"sqlserver",
	"mongodb",
	"redis",
}

// SupportedFormats lists supported output formats.
var SupportedFormats = []string{
	"uri",
	"jdbc",
	"go-dsn",
}

// NormalizeDBType normalizes aliases to canonical DB type names.
func NormalizeDBType(t string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "mysql", "mariadb":
		return "mysql", nil
	case "postgres", "postgresql", "pg":
		return "postgres", nil
	case "sqlite", "sqlite3":
		return "sqlite", nil
	case "sqlserver", "mssql":
		return "sqlserver", nil
	case "mongodb", "mongo":
		return "mongodb", nil
	case "redis":
		return "redis", nil
	default:
		return "", fmt.Errorf("unsupported database type %q (supported: %s)", t, strings.Join(SupportedDBTypes, ", "))
	}
}

// DefaultPort returns the default TCP port for a canonical DB type.
func DefaultPort(dbType string) string {
	switch dbType {
	case "mysql":
		return "3306"
	case "postgres":
		return "5432"
	case "sqlserver":
		return "1433"
	case "mongodb":
		return "27017"
	case "redis":
		return "6379"
	default:
		return ""
	}
}

// Build constructs a database connection URL / DSN from Config.
func Build(cfg Config) (string, error) {
	dbType, err := NormalizeDBType(cfg.Type)
	if err != nil {
		return "", err
	}

	format := strings.ToLower(strings.TrimSpace(cfg.Format))
	if format == "" {
		format = "uri"
	}

	password := cfg.Password
	if cfg.Mask && password != "" {
		password = "****"
	}

	host := strings.TrimSpace(cfg.Host)
	if host == "" && dbType != "sqlite" {
		host = "localhost"
	}

	port := strings.TrimSpace(cfg.Port)
	if port == "" && dbType != "sqlite" {
		port = DefaultPort(dbType)
	}

	switch format {
	case "uri":
		return buildURI(dbType, host, port, cfg.User, password, cfg.Database, cfg.Params)
	case "jdbc":
		return buildJDBC(dbType, host, port, cfg.User, password, cfg.Database, cfg.Params)
	case "go-dsn":
		return buildGoDSN(dbType, host, port, cfg.User, password, cfg.Database, cfg.Params)
	default:
		return "", fmt.Errorf("unsupported format %q (supported: %s)", cfg.Format, strings.Join(SupportedFormats, ", "))
	}
}

func buildURI(dbType, host, port, user, password, db string, params map[string]string) (string, error) {
	if dbType == "sqlite" {
		if db == "" {
			return "", errors.New("database file path (-d) is required for sqlite")
		}
		var b strings.Builder
		b.WriteString("sqlite://")
		if db == ":memory:" {
			b.WriteString(":memory:")
		} else {
			if !strings.HasPrefix(db, "/") {
				b.WriteString("/")
			}
			b.WriteString(db)
		}
		if q := encodeParams(params); q != "" {
			b.WriteString("?")
			b.WriteString(q)
		}
		return b.String(), nil
	}

	scheme := dbType
	if dbType == "postgres" {
		scheme = "postgresql"
	}

	u := &url.URL{
		Scheme: scheme,
		Host:   joinHostPort(host, port),
	}

	if user != "" {
		if password != "" {
			u.User = url.UserPassword(user, password)
		} else {
			u.User = url.User(user)
		}
	} else if password != "" {
		// Redis often uses password without username: redis://:password@host:port/0
		u.User = url.UserPassword("", password)
	}

	if db != "" {
		if strings.HasPrefix(db, "/") {
			u.Path = db
		} else {
			u.Path = "/" + db
		}
	}

	u.RawQuery = encodeParams(params)
	return u.String(), nil
}

func buildJDBC(dbType, host, port, user, password, db string, params map[string]string) (string, error) {
	switch dbType {
	case "mysql", "postgres":
		driver := dbType
		if dbType == "postgres" {
			driver = "postgresql"
		}
		allParams := copyParams(params)
		if user != "" {
			allParams["user"] = user
		}
		if password != "" {
			allParams["password"] = password
		}
		var b strings.Builder
		b.WriteString("jdbc:")
		b.WriteString(driver)
		b.WriteString("://")
		b.WriteString(joinHostPort(host, port))
		if db != "" {
			b.WriteString("/")
			b.WriteString(url.PathEscape(db))
		}
		if q := encodeParams(allParams); q != "" {
			b.WriteString("?")
			b.WriteString(q)
		}
		return b.String(), nil

	case "sqlite":
		if db == "" {
			return "", errors.New("database file path (-d) is required for sqlite")
		}
		var b strings.Builder
		b.WriteString("jdbc:sqlite:")
		b.WriteString(db)
		if q := encodeParams(params); q != "" {
			b.WriteString("?")
			b.WriteString(q)
		}
		return b.String(), nil

	case "sqlserver":
		var parts []string
		parts = append(parts, fmt.Sprintf("jdbc:sqlserver://%s", joinHostPort(host, port)))
		if db != "" {
			parts = append(parts, fmt.Sprintf("databaseName=%s", db))
		}
		if user != "" {
			parts = append(parts, fmt.Sprintf("user=%s", user))
		}
		if password != "" {
			parts = append(parts, fmt.Sprintf("password=%s", password))
		}
		for _, k := range sortedKeys(params) {
			parts = append(parts, fmt.Sprintf("%s=%s", k, params[k]))
		}
		return strings.Join(parts, ";"), nil

	default:
		return "", fmt.Errorf("jdbc format is not supported for %q", dbType)
	}
}

func buildGoDSN(dbType, host, port, user, password, db string, params map[string]string) (string, error) {
	switch dbType {
	case "mysql":
		// go-sql-driver/mysql format: [username[:password]@][protocol[(address)]]/dbname[?param1=value1&...]
		var b strings.Builder
		if user != "" {
			b.WriteString(user)
			if password != "" {
				b.WriteString(":")
				b.WriteString(password)
			}
			b.WriteString("@")
		}
		b.WriteString("tcp(")
		b.WriteString(joinHostPort(host, port))
		b.WriteString(")/")
		b.WriteString(db)
		if q := encodeParams(params); q != "" {
			b.WriteString("?")
			b.WriteString(q)
		}
		return b.String(), nil

	case "postgres":
		// lib/pq & pgx key=value DSN or URI; URI is universally supported by pgx & lib/pq.
		return buildURI(dbType, host, port, user, password, db, params)

	case "sqlite":
		if db == "" {
			return "", errors.New("database file path (-d) is required for sqlite")
		}
		if q := encodeParams(params); q != "" {
			return db + "?" + q, nil
		}
		return db, nil

	case "sqlserver", "mongodb", "redis":
		return buildURI(dbType, host, port, user, password, db, params)

	default:
		return "", fmt.Errorf("go-dsn format is not supported for %q", dbType)
	}
}

func joinHostPort(host, port string) string {
	if port == "" {
		return host
	}
	return net.JoinHostPort(host, port)
}

func copyParams(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func encodeParams(params map[string]string) string {
	if len(params) == 0 {
		return ""
	}
	keys := sortedKeys(params)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(params[k]))
	}
	return strings.Join(parts, "&")
}
