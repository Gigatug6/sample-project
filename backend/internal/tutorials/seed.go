package tutorials

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Seed upserts all tutorials found in fsys into the database inside a single
// transaction. It is idempotent, so every replica can run it at startup.
// Tutorials removed from the files are deleted from the database.
func Seed(ctx context.Context, pool *pgxpool.Pool, fsys fs.FS, root string) error {
	items, err := Load(fsys, root)
	if err != nil {
		return err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	// Serialise concurrent seeders (several Swarm replicas starting together).
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(727274)`); err != nil {
		return fmt.Errorf("locking: %w", err)
	}

	slugs := make([]string, 0, len(items))
	for _, t := range items {
		slugs = append(slugs, t.Slug)
		if err := upsert(ctx, tx, t); err != nil {
			return fmt.Errorf("seeding %q: %w", t.Slug, err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM tutorials WHERE slug <> ALL($1)`, slugs); err != nil {
		return fmt.Errorf("pruning removed tutorials: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}
	slog.Info("tutorials seeded", "count", len(items))
	return nil
}

func upsert(ctx context.Context, tx pgx.Tx, t Tutorial) error {
	vars := t.Variables
	if vars == nil {
		vars = []Variable{} // store [] rather than null
	}
	varsJSON, err := json.Marshal(vars)
	if err != nil {
		return err
	}

	var id int
	err = tx.QueryRow(ctx, `
		INSERT INTO tutorials (slug, title, summary, category, position, variables, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb, now())
		ON CONFLICT (slug) DO UPDATE
		SET title = EXCLUDED.title, summary = EXCLUDED.summary, category = EXCLUDED.category,
		    position = EXCLUDED.position, variables = EXCLUDED.variables, updated_at = now()
		RETURNING id`,
		t.Slug, t.Title, t.Summary, t.Category, t.Position, string(varsJSON)).Scan(&id)
	if err != nil {
		return err
	}

	for _, s := range t.Steps {
		if _, err := tx.Exec(ctx, `
			INSERT INTO tutorial_steps (tutorial_id, position, title, body_md)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (tutorial_id, position) DO UPDATE
			SET title = EXCLUDED.title, body_md = EXCLUDED.body_md`,
			id, s.Position, s.Title, s.BodyMD); err != nil {
			return err
		}
	}
	// Remove steps that no longer exist in the files.
	_, err = tx.Exec(ctx, `DELETE FROM tutorial_steps WHERE tutorial_id = $1 AND position > $2`, id, len(t.Steps))
	return err
}
