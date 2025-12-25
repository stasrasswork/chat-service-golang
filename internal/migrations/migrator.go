package migrations

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"chat_service/pkg/logger"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Migrator struct {
	pool   *pgxpool.Pool
	dir    string
	logger *logger.Logger
}

func New(pool *pgxpool.Pool, dir string) *Migrator {
	return &Migrator{
		pool:   pool,
		dir:    dir,
		logger: nil,
	}
}

func NewWithLogger(pool *pgxpool.Pool, dir string, lg *logger.Logger) *Migrator {
	return &Migrator{
		pool:   pool,
		dir:    dir,
		logger: lg,
	}
}

func (m *Migrator) Up(ctx context.Context) error {
	if m.pool == nil {
		return fmt.Errorf("migrator pool is nil")
	}
	if m.dir == "" {
		return fmt.Errorf("migrations dir is empty")
	}

	lg := m.getLogger(ctx)
	lg.Info(ctx, "starting migrations", "dir", m.dir)

	if err := m.ensureMigrationsTable(ctx); err != nil {
		return err
	}

	entries, err := os.ReadDir(m.dir)
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	var appliedCount int
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		version := strings.TrimSuffix(entry.Name(), ".sql")
		applied, err := m.isApplied(ctx, version)
		if err != nil {
			return err
		}
		if applied {
			lg.Debug(ctx, "migration already applied", "version", version)
			continue
		}

		lg.Info(ctx, "applying migration", "version", version)
		path := filepath.Join(m.dir, entry.Name())
		if err := m.applyFile(ctx, version, path); err != nil {
			lg.Error(ctx, "failed to apply migration", "version", version, "error", err)
			return err
		}
		appliedCount++
		lg.Info(ctx, "migration applied successfully", "version", version)
	}

	lg.Info(ctx, "migrations completed", "applied", appliedCount)
	return nil
}

func (m *Migrator) ensureMigrationsTable(ctx context.Context) error {
	const query = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version TEXT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
);`
	if _, err := m.pool.Exec(ctx, query); err != nil {
		return fmt.Errorf("ensure schema_migrations: %w", err)
	}
	return nil
}

func (m *Migrator) isApplied(ctx context.Context, version string) (bool, error) {
	const query = `SELECT 1 FROM schema_migrations WHERE version=$1`
	var exists int
	err := m.pool.QueryRow(ctx, query, version).Scan(&exists)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return false, fmt.Errorf("check migration %s: %w", version, err)
}

func (m *Migrator) applyFile(ctx context.Context, version, path string) error {
	sqlBytes, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", version, err)
	}

	tx, err := m.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx for %s: %w", version, err)
	}

	if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("apply migration %s: %w", version, err)
	}

	if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES ($1)`, version); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("mark migration %s: %w", version, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration %s: %w", version, err)
	}

	return nil
}

func (m *Migrator) getLogger(ctx context.Context) *logger.Logger {
	if m.logger != nil {
		return m.logger
	}
	return logger.GetLoggerFromContext(ctx)
}
