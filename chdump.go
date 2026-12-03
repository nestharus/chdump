package main

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	_ "github.com/ClickHouse/clickhouse-go/v2"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) != 1 || args[0] == "" {
		return fmt.Errorf("usage: chdump <clickhouse DSN>")
	}
	db, err := sql.Open("clickhouse", args[0])
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}

	tables, err := listTables(db)
	if err != nil {
		return err
	}
	for _, table := range tables {
		var ddl string
		query := "SHOW CREATE TABLE " + quoteIdentifier(table)
		if err := db.QueryRow(query).Scan(&ddl); err != nil {
			return fmt.Errorf("read DDL for table %q: %w", table, err)
		}
		if _, err := fmt.Fprintf(out, "%s\n;\n----------------------------------------\n", ddl); err != nil {
			return fmt.Errorf("write DDL: %w", err)
		}
	}
	return nil
}

func listTables(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SHOW TABLES")
	if err != nil {
		return nil, fmt.Errorf("list tables: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			return nil, fmt.Errorf("read table name: %w", err)
		}
		tables = append(tables, table)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tables: %w", err)
	}
	return tables, nil
}

func quoteIdentifier(name string) string {
	escaped := strings.NewReplacer("\\", "\\\\", "`", "\\`").Replace(name)
	return "`" + escaped + "`"
}
