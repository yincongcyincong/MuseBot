package migrate

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	SQLite = "sqlite3"
	MySQL  = "mysql"
)

type Table struct {
	Name   string
	SQLite string
	MySQL  string
}

type Column struct {
	Table  string
	Name   string
	SQLite string
	MySQL  string
}

type Index struct {
	Table   string
	Name    string
	Columns []string
	Unique  bool
}

type Retype struct {
	Table string
	Name  string
	From  []string
	MySQL string
}

type Relax struct {
	Table string
	Name  string
	MySQL string
}

type Schema struct {
	Tables  []Table
	Columns []Column
	Indexes []Index
	Retypes []Retype
	Relax   []Relax
}

type Result struct {
	Backup  string
	Changes []string
}

type step struct {
	desc     string
	sql      []string
	existing bool
	done     func(q querier) (bool, error)
}

type querier interface {
	QueryRow(query string, args ...any) *sql.Row
	Exec(query string, args ...any) (sql.Result, error)
}

func Upgrade(db *sql.DB, dialect, dsn string, schema Schema) (Result, error) {
	var result Result
	if dialect != SQLite && dialect != MySQL {
		return result, fmt.Errorf("unsupported database type %q", dialect)
	}
	steps, err := plan(db, dialect, schema)
	if err != nil {
		return result, err
	}
	if len(steps) == 0 {
		return result, nil
	}
	if dialect == SQLite && slices.ContainsFunc(steps, func(s step) bool { return s.existing }) {
		if path := sqliteFile(dsn); path != "" {
			backup := path + ".bak-" + time.Now().Format("20060102-150405")
			if _, err := db.Exec("VACUUM INTO ?", backup); err != nil {
				return result, fmt.Errorf("back up %s before upgrade: %w", path, err)
			}
			result.Backup = backup
		}
	}
	if dialect == SQLite {
		err = applySQLite(db, steps)
	} else {
		err = applyMySQL(db, steps)
	}
	if err != nil {
		return result, err
	}
	for _, s := range steps {
		result.Changes = append(result.Changes, s.desc)
	}
	return result, nil
}

func applySQLite(db *sql.DB, steps []step) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	for _, s := range steps {
		for _, stmt := range s.sql {
			if _, err := tx.Exec(stmt); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("%s: %w", s.desc, err)
			}
		}
	}
	return tx.Commit()
}

func applyMySQL(db *sql.DB, steps []step) error {
	for _, s := range steps {
		for _, stmt := range s.sql {
			if _, err := db.Exec(stmt); err != nil {
				if done, checkErr := s.done(db); checkErr == nil && done {
					break
				}
				return fmt.Errorf("%s: %w", s.desc, err)
			}
		}
	}
	return nil
}

func plan(db *sql.DB, dialect string, schema Schema) ([]step, error) {
	var steps []step
	created := map[string]bool{}
	for _, table := range schema.Tables {
		exists, err := tableExists(db, dialect, table.Name)
		if err != nil {
			return nil, fmt.Errorf("check table %s: %w", table.Name, err)
		}
		if exists {
			continue
		}
		created[table.Name] = true
		create := table.SQLite
		if dialect == MySQL {
			create = table.MySQL
		}
		name := table.Name
		steps = append(steps, step{
			desc: "create table " + name,
			sql:  []string{create},
			done: func(q querier) (bool, error) { return tableExists(q, dialect, name) },
		})
	}
	for _, column := range schema.Columns {
		if created[column.Table] {
			continue
		}
		exists, err := columnExists(db, dialect, column.Table, column.Name)
		if err != nil {
			return nil, fmt.Errorf("check column %s.%s: %w", column.Table, column.Name, err)
		}
		if exists {
			continue
		}
		definition := column.SQLite
		if dialect == MySQL {
			definition = column.MySQL
		}
		table, name := column.Table, column.Name
		steps = append(steps, step{
			desc:     "add column " + table + "." + name,
			sql:      []string{"ALTER TABLE " + table + " ADD COLUMN " + name + " " + definition},
			existing: true,
			done:     func(q querier) (bool, error) { return columnExists(q, dialect, table, name) },
		})
	}
	if dialect == MySQL {
		for _, retype := range schema.Retypes {
			if created[retype.Table] {
				continue
			}
			current, err := mysqlColumnType(db, retype.Table, retype.Name)
			if err != nil {
				return nil, fmt.Errorf("check column type %s.%s: %w", retype.Table, retype.Name, err)
			}
			if !slices.Contains(retype.From, current) {
				continue
			}
			r := retype
			steps = append(steps, step{
				desc:     fmt.Sprintf("change column %s.%s from %s", r.Table, r.Name, current),
				sql:      []string{"ALTER TABLE " + r.Table + " MODIFY COLUMN " + r.Name + " " + r.MySQL},
				existing: true,
				done: func(q querier) (bool, error) {
					now, err := mysqlColumnType(q, r.Table, r.Name)
					return err == nil && !slices.Contains(r.From, now), err
				},
			})
		}
	}
	for _, relax := range schema.Relax {
		if dialect != MySQL {
			continue
		}
		s, err := planRelax(db, relax)
		if err != nil {
			return nil, fmt.Errorf("check column %s.%s: %w", relax.Table, relax.Name, err)
		}
		if s != nil {
			steps = append(steps, *s)
		}
	}
	for _, index := range schema.Indexes {
		s, err := planIndex(db, dialect, index, created[index.Table])
		if err != nil {
			return nil, fmt.Errorf("check index %s: %w", index.Name, err)
		}
		if s != nil {
			steps = append(steps, *s)
		}
	}
	return steps, nil
}

func planRelax(db *sql.DB, relax Relax) (*step, error) {
	required, err := mysqlRequiredWithoutDefault(db, relax.Table, relax.Name)
	if err != nil || !required {
		return nil, err
	}
	table, name := relax.Table, relax.Name
	return &step{
		desc:     "allow missing values in " + table + "." + name,
		sql:      []string{"ALTER TABLE " + table + " MODIFY COLUMN " + name + " " + relax.MySQL},
		existing: true,
		done: func(q querier) (bool, error) {
			required, err := mysqlRequiredWithoutDefault(q, table, name)
			return !required, err
		},
	}, nil
}

func mysqlRequiredWithoutDefault(q querier, table, column string) (bool, error) {
	return count(q, `SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?
		AND IS_NULLABLE = 'NO' AND COLUMN_DEFAULT IS NULL`, table, column)
}

func planIndex(db *sql.DB, dialect string, index Index, fresh bool) (*step, error) {
	owner := ""
	if !fresh {
		var err error
		if owner, err = indexOwner(db, dialect, index.Table, index.Name); err != nil {
			return nil, err
		}
	}
	if owner == index.Table {
		return nil, nil
	}
	unique := ""
	if index.Unique {
		unique = "UNIQUE "
	}
	create := fmt.Sprintf("CREATE %sINDEX %s ON %s (%s)", unique, index.Name, index.Table, strings.Join(index.Columns, ", "))
	s := &step{
		desc: "create index " + index.Name + " on " + index.Table,
		sql:  []string{create},
		done: func(q querier) (bool, error) {
			owner, err := indexOwner(q, dialect, index.Table, index.Name)
			return owner == index.Table, err
		},
	}
	if owner != "" {
		s.desc = "move index " + index.Name + " from " + owner + " to " + index.Table
		s.sql = append([]string{"DROP INDEX " + index.Name}, s.sql...)
		s.existing = true
	}
	return s, nil
}

func ColumnExists(db *sql.DB, dialect, table, column string) (bool, error) {
	return columnExists(db, dialect, table, column)
}

func tableExists(q querier, dialect, table string) (bool, error) {
	query := "SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?"
	if dialect == MySQL {
		query = "SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?"
	}
	return count(q, query, table)
}

func columnExists(q querier, dialect, table, column string) (bool, error) {
	query := "SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?"
	if dialect == MySQL {
		query = "SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?"
	}
	return count(q, query, table, column)
}

func indexOwner(q querier, dialect, table, index string) (string, error) {
	var owner string
	var err error
	if dialect == MySQL {
		err = q.QueryRow("SELECT TABLE_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND INDEX_NAME = ? LIMIT 1", table, index).Scan(&owner)
	} else {
		err = q.QueryRow("SELECT tbl_name FROM sqlite_master WHERE type = 'index' AND name = ?", index).Scan(&owner)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return owner, err
}

func mysqlColumnType(q querier, table, column string) (string, error) {
	var dataType string
	err := q.QueryRow("SELECT DATA_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?", table, column).Scan(&dataType)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return strings.ToLower(dataType), err
}

func count(q querier, query string, args ...any) (bool, error) {
	var n int
	err := q.QueryRow(query, args...).Scan(&n)
	return n > 0, err
}

func sqliteFile(dsn string) string {
	path := strings.TrimPrefix(dsn, "file:")
	path, query, _ := strings.Cut(path, "?")
	if path == "" || path == ":memory:" || strings.Contains(query, "mode=memory") {
		return ""
	}
	return path
}
