package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func New(dbPath string) (*DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	conn, err := sql.Open("sqlite", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return db, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS history (
			id TEXT PRIMARY KEY,
			execution_id TEXT NOT NULL,
			capability TEXT NOT NULL,
			timestamp DATETIME NOT NULL,
			affected_files TEXT NOT NULL,
			status TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS snapshots (
			id TEXT PRIMARY KEY,
			files TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS rules (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			version TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS plugins (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			version TEXT NOT NULL,
			state TEXT NOT NULL,
			loaded_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS cache (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			expires_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
	}

	for _, query := range queries {
		if _, err := db.conn.Exec(query); err != nil {
			return fmt.Errorf("failed to execute migration: %w", err)
		}
	}

	return nil
}

func (db *DB) SaveHistory(id, executionID, capability, affectedFiles, status string) error {
	query := `INSERT INTO history (id, execution_id, capability, timestamp, affected_files, status) 
			  VALUES (?, ?, ?, ?, ?, ?)`
	_, err := db.conn.Exec(query, id, executionID, capability, time.Now(), affectedFiles, status)
	return err
}

func (db *DB) GetHistory(id string) (map[string]interface{}, error) {
	query := `SELECT id, execution_id, capability, timestamp, affected_files, status FROM history WHERE id = ?`
	row := db.conn.QueryRow(query, id)

	var idVal, executionID, capability, affectedFiles, status string
	var timestamp time.Time
	err := row.Scan(&idVal, &executionID, &capability, &timestamp, &affectedFiles, &status)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"id":             idVal,
		"execution_id":   executionID,
		"capability":     capability,
		"timestamp":      timestamp,
		"affected_files": affectedFiles,
		"status":         status,
	}, nil
}

func (db *DB) ListHistory(limit int) ([]map[string]interface{}, error) {
	query := `SELECT id, execution_id, capability, timestamp, affected_files, status 
			  FROM history ORDER BY created_at DESC LIMIT ?`
	rows, err := db.conn.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var id, executionID, capability, affectedFiles, status string
		var timestamp time.Time
		if err := rows.Scan(&id, &executionID, &capability, &timestamp, &affectedFiles, &status); err != nil {
			return nil, err
		}
		results = append(results, map[string]interface{}{
			"id":             id,
			"execution_id":   executionID,
			"capability":     capability,
			"timestamp":      timestamp,
			"affected_files": affectedFiles,
			"status":         status,
		})
	}

	return results, nil
}

func (db *DB) SaveSnapshot(id, files string) error {
	query := `INSERT INTO snapshots (id, files, created_at) VALUES (?, ?, ?)`
	_, err := db.conn.Exec(query, id, files, time.Now())
	return err
}

func (db *DB) GetSnapshot(id string) (string, error) {
	query := `SELECT files FROM snapshots WHERE id = ?`
	var files string
	err := db.conn.QueryRow(query, id).Scan(&files)
	return files, err
}

func (db *DB) SaveRule(id, name, version, content string) error {
	query := `INSERT OR REPLACE INTO rules (id, name, version, content, updated_at) VALUES (?, ?, ?, ?, ?)`
	_, err := db.conn.Exec(query, id, name, version, content, time.Now())
	return err
}

func (db *DB) GetRule(id string) (map[string]interface{}, error) {
	query := `SELECT id, name, version, content FROM rules WHERE id = ?`
	row := db.conn.QueryRow(query, id)

	var idVal, name, version, content string
	err := row.Scan(&idVal, &name, &version, &content)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"id":      idVal,
		"name":    name,
		"version": version,
		"content": content,
	}, nil
}

func (db *DB) SavePlugin(id, name, version, state string) error {
	query := `INSERT OR REPLACE INTO plugins (id, name, version, state, loaded_at) VALUES (?, ?, ?, ?, ?)`
	_, err := db.conn.Exec(query, id, name, version, state, time.Now())
	return err
}

func (db *DB) GetPlugin(id string) (map[string]interface{}, error) {
	query := `SELECT id, name, version, state FROM plugins WHERE id = ?`
	row := db.conn.QueryRow(query, id)

	var idVal, name, version, state string
	err := row.Scan(&idVal, &name, &version, &state)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"id":      idVal,
		"name":    name,
		"version": version,
		"state":   state,
	}, nil
}

func (db *DB) SaveCache(key, value string, expiresAt *time.Time) error {
	query := `INSERT OR REPLACE INTO cache (key, value, expires_at, created_at) VALUES (?, ?, ?, ?)`
	_, err := db.conn.Exec(query, key, value, expiresAt, time.Now())
	return err
}

func (db *DB) GetCache(key string) (string, error) {
	query := `SELECT value FROM cache WHERE key = ? AND (expires_at IS NULL OR expires_at > ?)`
	var value string
	err := db.conn.QueryRow(query, key, time.Now()).Scan(&value)
	return value, err
}

func (db *DB) DeleteCache(key string) error {
	query := `DELETE FROM cache WHERE key = ?`
	_, err := db.conn.Exec(query, key)
	return err
}

func (db *DB) ClearExpiredCache() error {
	query := `DELETE FROM cache WHERE expires_at IS NOT NULL AND expires_at <= ?`
	_, err := db.conn.Exec(query, time.Now())
	return err
}
