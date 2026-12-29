package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// version can be overridden at build time via -ldflags "-X main.version=vX.Y.Z".
var version = "v0.1.0"

type paramList []string

func (p *paramList) String() string {
	return strings.Join(*p, ", ")
}

func (p *paramList) Set(value string) error {
	if !strings.Contains(value, "=") {
		return fmt.Errorf("invalid parameter %q: expected key=value", value)
	}
	*p = append(*p, value)
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("dburl", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		dbType        string
		format        string
		host          string
		port          string
		user          string
		password      string
		passwordStdin bool
		database      string
		params        paramList
		interactive   bool
		mask          bool
		showVersion   bool
	)

	fs.StringVar(&dbType, "type", "", "Database type: mysql, postgres, sqlite, sqlserver, mongodb, redis")
	fs.StringVar(&dbType, "t", "", "Shorthand for --type")
	fs.StringVar(&format, "format", "uri", "Output format: uri, jdbc, go-dsn")
	fs.StringVar(&format, "f", "uri", "Shorthand for --format")
	fs.StringVar(&host, "host", "", "Database host (default: localhost)")
	fs.StringVar(&host, "H", "", "Shorthand for --host")
	fs.StringVar(&port, "port", "", "Database port (default: DB-specific port)")
	fs.StringVar(&port, "P", "", "Shorthand for --port")
	fs.StringVar(&user, "user", "", "Database username")
	fs.StringVar(&user, "u", "", "Shorthand for --user")
	fs.StringVar(&password, "password", "", "Database password")
	fs.StringVar(&password, "p", "", "Shorthand for --password")
	fs.BoolVar(&passwordStdin, "password-stdin", false, "Read password from stdin")
	fs.StringVar(&database, "db", "", "Database name (or file path for sqlite / DB index for redis)")
	fs.StringVar(&database, "d", "", "Shorthand for --db")
	fs.Var(&params, "param", "Query parameter in key=value format (can be specified multiple times)")
	fs.Var(&params, "q", "Shorthand for --param")
	fs.BoolVar(&interactive, "interactive", false, "Run in interactive prompt mode")
	fs.BoolVar(&interactive, "i", false, "Shorthand for --interactive")
	fs.BoolVar(&mask, "mask", false, "Mask password as **** in output")
	fs.BoolVar(&showVersion, "version", false, "Show version")
	fs.BoolVar(&showVersion, "v", false, "Shorthand for --version")

	fs.Usage = func() {
		fmt.Fprintf(stderr, `dburl - Database Connection URL Generator (%s)

Usage:
  dburl <db-type> [flags]
  dburl sqlite <file-path> [flags]
  dburl -t <db-type> [flags]
  dburl -i
  dburl version

DB Types:
  mysql (mariadb), postgres (postgresql, pg), sqlite (sqlite3),
  sqlserver (mssql), mongodb (mongo), redis

Examples:
  # Standard URI for PostgreSQL
  dburl postgres -H db.example.com -u app -p 's3cr@t' -d mydb -q sslmode=require

  # JDBC URL for Spring Boot + MySQL (rice-management)
  dburl mysql -f jdbc -H localhost -P 3306 -d rice_management -q serverTimezone=Asia/Tokyo -q characterEncoding=utf8

  # Go DSN for go-sql-driver/mysql
  dburl mysql -f go-dsn -u rice_user -p rice_password -d rice_management -q parseTime=true

  # SQLite shorthand
  dburl sqlite ./app.db

  # Read password securely from stdin
  echo -n 'my#pass' | dburl mysql -u root --password-stdin -d app

  # Interactive mode
  dburl -i

Flags:
`, version)
		fs.PrintDefaults()
	}

	// Support subcommand-style invocation:
	//   dburl version
	//   dburl help
	//   dburl mysql -u root -d app
	//   dburl sqlite ./app.db -f jdbc
	parseArgs := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		switch strings.ToLower(args[0]) {
		case "version":
			fmt.Fprintln(stdout, version)
			return nil
		case "help":
			fs.Usage()
			return nil
		default:
			if normalized, err := NormalizeDBType(args[0]); err == nil {
				dbType = normalized
				parseArgs = args[1:]
				// Allow `dburl sqlite ./app.db [flags]` shorthand.
				if dbType == "sqlite" && len(parseArgs) > 0 && !strings.HasPrefix(parseArgs[0], "-") {
					database = parseArgs[0]
					parseArgs = parseArgs[1:]
				}
			}
		}
	}

	if err := fs.Parse(parseArgs); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if showVersion {
		fmt.Fprintln(stdout, version)
		return nil
	}

	// Also handle positional arguments remaining after flags (e.g. `dburl -f jdbc mysql` or `dburl -f jdbc sqlite ./app.db`).
	rest := fs.Args()
	if dbType == "" && len(rest) > 0 {
		if normalized, err := NormalizeDBType(rest[0]); err == nil {
			dbType = normalized
			rest = rest[1:]
		} else {
			return err
		}
	}
	if dbType == "sqlite" && database == "" && len(rest) > 0 {
		database = rest[0]
		rest = rest[1:]
	}
	if len(rest) > 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(rest, " "))
	}

	if interactive || (len(args) == 0 && isInteractiveTerminal(stdin)) {
		cfg, err := promptConfig(stdin, stderr)
		if err != nil {
			return err
		}
		cfg.Mask = mask
		result, err := Build(cfg)
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, result)
		return nil
	}

	if dbType == "" {
		fs.Usage()
		return errors.New("database type is required (e.g. `dburl mysql ...`, `-t mysql`, or `-i` for interactive mode)")
	}

	if passwordStdin {
		raw, err := io.ReadAll(stdin)
		if err != nil {
			return fmt.Errorf("failed to read password from stdin: %w", err)
		}
		password = strings.TrimRight(string(raw), "\r\n")
	}

	paramMap, err := parseParams(params)
	if err != nil {
		return err
	}

	cfg := Config{
		Type:     dbType,
		Format:   format,
		Host:     host,
		Port:     port,
		User:     user,
		Password: password,
		Database: database,
		Params:   paramMap,
		Mask:     mask,
	}

	result, err := Build(cfg)
	if err != nil {
		return err
	}

	fmt.Fprintln(stdout, result)
	return nil
}

func parseParams(raw []string) (map[string]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	m := make(map[string]string, len(raw))
	for _, item := range raw {
		k, v, ok := strings.Cut(item, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("invalid parameter %q: expected key=value", item)
		}
		m[strings.TrimSpace(k)] = v
	}
	return m, nil
}

func isInteractiveTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func promptConfig(in io.Reader, out io.Writer) (Config, error) {
	scanner := bufio.NewScanner(in)
	ask := func(label, defaultVal string) (string, error) {
		if defaultVal != "" {
			fmt.Fprintf(out, "%s [%s]: ", label, defaultVal)
		} else {
			fmt.Fprintf(out, "%s: ", label)
		}
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return "", err
			}
			return defaultVal, nil
		}
		val := strings.TrimSpace(scanner.Text())
		if val == "" {
			return defaultVal, nil
		}
		return val, nil
	}

	rawType, err := ask("DB Type (mysql/postgres/sqlite/sqlserver/mongodb/redis)", "mysql")
	if err != nil {
		return Config{}, err
	}
	dbType, err := NormalizeDBType(rawType)
	if err != nil {
		return Config{}, err
	}

	format, err := ask("Format (uri/jdbc/go-dsn)", "uri")
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Type:   dbType,
		Format: format,
	}

	if dbType == "sqlite" {
		cfg.Database, err = ask("SQLite file path (e.g. ./app.db or :memory:)", "./app.db")
		if err != nil {
			return Config{}, err
		}
	} else {
		cfg.Host, err = ask("Host", "localhost")
		if err != nil {
			return Config{}, err
		}
		cfg.Port, err = ask("Port", DefaultPort(dbType))
		if err != nil {
			return Config{}, err
		}
		cfg.User, err = ask("User (optional)", "")
		if err != nil {
			return Config{}, err
		}
		cfg.Password, err = ask("Password (optional)", "")
		if err != nil {
			return Config{}, err
		}
		dbLabel := "Database name (optional)"
		if dbType == "redis" {
			dbLabel = "DB index (optional, e.g. 0)"
		}
		cfg.Database, err = ask(dbLabel, "")
		if err != nil {
			return Config{}, err
		}
	}

	rawParams, err := ask("Query params (comma-separated key=value, optional)", "")
	if err != nil {
		return Config{}, err
	}
	if rawParams != "" {
		var items []string
		for _, part := range strings.Split(rawParams, ",") {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" {
				items = append(items, trimmed)
			}
		}
		cfg.Params, err = parseParams(items)
		if err != nil {
			return Config{}, err
		}
	}

	return cfg, nil
}
