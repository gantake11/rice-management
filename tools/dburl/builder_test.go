package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestBuild(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		want    string
		wantErr bool
	}{
		{
			name: "mysql default uri",
			cfg: Config{
				Type:     "mysql",
				User:     "rice_user",
				Password: "rice_password",
				Database: "rice_management",
			},
			want: "mysql://rice_user:rice_password@localhost:3306/rice_management",
		},
		{
			name: "postgres uri with special chars in password and params",
			cfg: Config{
				Type:     "postgres",
				Host:     "db.example.com",
				Port:     "5433",
				User:     "app_user",
				Password: "p@ss:w/rd#1",
				Database: "mydb",
				Params: map[string]string{
					"sslmode":  "require",
					"timezone": "Asia/Tokyo",
				},
			},
			want: "postgresql://app_user:p%40ss%3Aw%2Frd%231@db.example.com:5433/mydb?sslmode=require&timezone=Asia%2FTokyo",
		},
		{
			name: "mysql jdbc without credentials",
			cfg: Config{
				Type:     "mysql",
				Format:   "jdbc",
				Host:     "localhost",
				Port:     "3306",
				Database: "rice_management",
				Params: map[string]string{
					"serverTimezone":    "Asia/Tokyo",
					"characterEncoding": "utf8",
				},
			},
			want: "jdbc:mysql://localhost:3306/rice_management?characterEncoding=utf8&serverTimezone=Asia%2FTokyo",
		},
		{
			name: "mysql jdbc with credentials and mask",
			cfg: Config{
				Type:     "mysql",
				Format:   "jdbc",
				User:     "rice_user",
				Password: "secret",
				Database: "rice_management",
				Mask:     true,
			},
			want: "jdbc:mysql://localhost:3306/rice_management?password=%2A%2A%2A%2A&user=rice_user",
		},
		{
			name: "mysql go-dsn",
			cfg: Config{
				Type:     "mysql",
				Format:   "go-dsn",
				User:     "rice_user",
				Password: "rice_password",
				Database: "rice_management",
				Params: map[string]string{
					"parseTime": "true",
					"loc":       "Asia/Tokyo",
				},
			},
			want: "rice_user:rice_password@tcp(localhost:3306)/rice_management?loc=Asia%2FTokyo&parseTime=true",
		},
		{
			name: "sqlite uri relative path",
			cfg: Config{
				Type:     "sqlite",
				Database: "data/app.db",
			},
			want: "sqlite:///data/app.db",
		},
		{
			name: "sqlite uri memory",
			cfg: Config{
				Type:     "sqlite",
				Database: ":memory:",
			},
			want: "sqlite://:memory:",
		},
		{
			name: "sqlite jdbc",
			cfg: Config{
				Type:     "sqlite",
				Format:   "jdbc",
				Database: "/var/lib/app.db",
			},
			want: "jdbc:sqlite:/var/lib/app.db",
		},
		{
			name: "sqlserver jdbc",
			cfg: Config{
				Type:     "sqlserver",
				Format:   "jdbc",
				Host:     "mssql.local",
				User:     "sa",
				Password: "StrongPassword!",
				Database: "SalesDB",
				Params: map[string]string{
					"encrypt": "true",
				},
			},
			want: "jdbc:sqlserver://mssql.local:1433;databaseName=SalesDB;user=sa;password=StrongPassword!;encrypt=true",
		},
		{
			name: "redis password only",
			cfg: Config{
				Type:     "redis",
				Password: "redis-secret",
				Database: "0",
			},
			want: "redis://:redis-secret@localhost:6379/0",
		},
		{
			name: "mongodb uri",
			cfg: Config{
				Type:     "mongo",
				Host:     "mongo.local",
				User:     "admin",
				Password: "secret",
				Database: "appdb",
				Params: map[string]string{
					"authSource": "admin",
				},
			},
			want: "mongodb://admin:secret@mongo.local:27017/appdb?authSource=admin",
		},
		{
			name: "ipv6 host",
			cfg: Config{
				Type:     "postgres",
				Host:     "::1",
				Database: "testdb",
			},
			want: "postgresql://[::1]:5432/testdb",
		},
		{
			name: "unsupported db type",
			cfg: Config{
				Type: "unknown",
			},
			wantErr: true,
		},
		{
			name: "unsupported format",
			cfg: Config{
				Type:   "mysql",
				Format: "xml",
			},
			wantErr: true,
		},
		{
			name: "sqlite missing database",
			cfg: Config{
				Type: "sqlite",
			},
			wantErr: true,
		},
		{
			name: "redis jdbc unsupported",
			cfg: Config{
				Type:   "redis",
				Format: "jdbc",
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Build(tc.cfg)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result: %q)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("Build() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRunCLI(t *testing.T) {
	t.Run("flags with password stdin", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		stdin := strings.NewReader("my#pass\n")
		args := []string{
			"-t", "mysql",
			"-u", "rice_user",
			"--password-stdin",
			"-d", "rice_management",
			"-q", "charset=utf8mb4",
		}
		if err := run(args, stdin, &stdout, &stderr); err != nil {
			t.Fatalf("run() error = %v, stderr = %s", err, stderr.String())
		}
		want := "mysql://rice_user:my%23pass@localhost:3306/rice_management?charset=utf8mb4\n"
		if stdout.String() != want {
			t.Errorf("stdout = %q, want %q", stdout.String(), want)
		}
	})

	t.Run("interactive mode", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		input := strings.Join([]string{
			"mysql",
			"jdbc",
			"localhost",
			"3306",
			"",
			"",
			"rice_management",
			"serverTimezone=Asia/Tokyo",
		}, "\n") + "\n"

		if err := run([]string{"-i"}, strings.NewReader(input), &stdout, &stderr); err != nil {
			t.Fatalf("run(-i) error = %v", err)
		}
		want := "jdbc:mysql://localhost:3306/rice_management?serverTimezone=Asia%2FTokyo\n"
		if stdout.String() != want {
			t.Errorf("stdout = %q, want %q", stdout.String(), want)
		}
	})

	t.Run("subcommand mysql", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		args := []string{
			"mysql",
			"-f", "jdbc",
			"-d", "rice_management",
			"-q", "serverTimezone=Asia/Tokyo",
		}
		if err := run(args, strings.NewReader(""), &stdout, &stderr); err != nil {
			t.Fatalf("run() error = %v, stderr = %s", err, stderr.String())
		}
		want := "jdbc:mysql://localhost:3306/rice_management?serverTimezone=Asia%2FTokyo\n"
		if stdout.String() != want {
			t.Errorf("stdout = %q, want %q", stdout.String(), want)
		}
	})

	t.Run("subcommand sqlite positional path", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		args := []string{"sqlite", "./data/app.db", "-f", "jdbc"}
		if err := run(args, strings.NewReader(""), &stdout, &stderr); err != nil {
			t.Fatalf("run() error = %v, stderr = %s", err, stderr.String())
		}
		want := "jdbc:sqlite:./data/app.db\n"
		if stdout.String() != want {
			t.Errorf("stdout = %q, want %q", stdout.String(), want)
		}
	})

	t.Run("version subcommand and flag", func(t *testing.T) {
		for _, args := range [][]string{{"version"}, {"--version"}, {"-v"}} {
			var stdout, stderr bytes.Buffer
			if err := run(args, strings.NewReader(""), &stdout, &stderr); err != nil {
				t.Fatalf("run(%v) error = %v", args, err)
			}
			if strings.TrimSpace(stdout.String()) != version {
				t.Errorf("run(%v) stdout = %q, want %q", args, stdout.String(), version)
			}
		}
	})
}
