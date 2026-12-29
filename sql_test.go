package sidecarbackup

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSql_GetName(t *testing.T) {
	type fields struct {
		Name    string
		Source  string
		Dest    string
		Options string
		Enable  bool
	}
	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		{
			name: "test-name",
			fields: fields{
				Name: "sql-name",
			},
			want: "sql-name",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job := Sql{
				Name:    tt.fields.Name,
				Source:  tt.fields.Source,
				Dest:    tt.fields.Dest,
				Options: tt.fields.Options,
				Enable:  tt.fields.Enable,
			}
			if got := job.GetName(); got != tt.want {
				t.Errorf("Sql.GetName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSql_Enabled(t *testing.T) {
	type fields struct {
		Name    string
		Source  string
		Dest    string
		Options string
		Enable  bool
	}
	tests := []struct {
		name   string
		fields fields
		want   bool
	}{
		{
			name: "test-enabled-false",
			fields: fields{
				Enable: true,
			},
			want: true,
		},
		{
			name: "test-enabled-false",
			fields: fields{
				Enable: false,
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job := Sql{
				Name:    tt.fields.Name,
				Source:  tt.fields.Source,
				Dest:    tt.fields.Dest,
				Options: tt.fields.Options,
				Enable:  tt.fields.Enable,
			}
			if got := job.Enabled(); got != tt.want {
				t.Errorf("Sql.Enabled() = %v, want %v", got, tt.want)
			}
		})
	}
}
func TestSql_Execute(t *testing.T) {
	type fields struct {
		Name    string
		Source  string
		Dest    string
		Options string
		Enable  bool
	}
	type args struct {
		verbose bool
	}
	tests := []struct {
		name     string
		fields   fields
		args     args
		wantArgs []string
		wantErr  bool
	}{
		{
			name:     "simple paths",
			fields:   fields{Source: "/exists", Dest: "/backup"},
			wantArgs: []string{"/exists", `.backup "/backup"`},
		},
		{
			name:    "empty destination",
			fields:  fields{Source: "/exists"},
			wantErr: true,
		},
		{
			name: "paths with spaces and quotes",
			fields: fields{
				Name:    "sql-test-1",
				Source:  "/exists/source file.db",
				Dest:    `C:\Backup Files\Sam's "copy".db`,
				Options: "",
				Enable:  true,
			},
			args: args{
				verbose: true,
			},
			wantArgs: []string{"/exists/source file.db", `.backup "C:\\Backup Files\\Sam's \"copy\".db"`},
			wantErr:  false,
		},
		{
			name: "sql-test-fail-1",
			fields: fields{
				Name:    "sql-test-fail-1",
				Source:  "/dne",
				Dest:    "/exists",
				Options: "",
				Enable:  true,
			},
			args: args{
				verbose: false,
			},
			wantErr: true,
		},
	}
	existsCommand = mockExistsCommand
	defer func() { existsCommand = Exists }()
	removeCommand = mockRemoveCommand
	defer func() { removeCommand = Remove }()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotArgs []string
			execCommand = func(command string, args ...string) *exec.Cmd {
				if command != "sqlite3" {
					t.Errorf("unexpected command %q", command)
				}
				gotArgs = args
				return mockExecCommand(command, args...)
			}
			defer func() { execCommand = exec.Command }()

			job := Sql{
				Name:    tt.fields.Name,
				Source:  tt.fields.Source,
				Dest:    tt.fields.Dest,
				Options: tt.fields.Options,
				Enable:  tt.fields.Enable,
			}
			if err := job.Execute(tt.args.verbose); (err != nil) != tt.wantErr {
				t.Errorf("Sql.Execute() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !slices.Equal(gotArgs, tt.wantArgs) {
				t.Errorf("sqlite3 arguments = %q, want %q", gotArgs, tt.wantArgs)
			}
		})
	}
}

func TestSql_ExecuteSQLite(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 is not installed")
	}

	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	job := Sql{
		Source: filepath.Join(dir, "source file.db"),
		Dest:   filepath.Join(dir, "Sam's backup.db"),
	}
	if out, err := exec.Command("sqlite3", job.Source, "CREATE TABLE sample AS SELECT 42 AS n;").CombinedOutput(); err != nil {
		t.Fatalf("create database: %v: %s", err, out)
	}
	t.Run("copies data", func(t *testing.T) {
		if err := job.Execute(false); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command("sqlite3", "-readonly", job.Dest, "SELECT n FROM sample;").CombinedOutput()
		if err != nil || strings.TrimSpace(string(out)) != "42" {
			t.Errorf("query backup: got %q, %v", out, err)
		}
	})
	t.Run("reports a failed backup", func(t *testing.T) {
		job.Dest = filepath.Join(dir, "missing", "backup.db")
		if err := job.Execute(false); err == nil {
			t.Error("expected an error when the destination directory is missing")
		}
	})
}
