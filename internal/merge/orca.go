package merge

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/ui"
)

// Orca merges settings into Orca's profile database and updates content_hash.
func Orca(ctx context.Context, u *ui.UI) error {
	db := filepath.Join(u.Env.Home, "Library", "Application Support", "orca", "profiles", "local-default", "profile-state.db")
	if _, err := os.Stat(db); errors.Is(err, fs.ErrNotExist) {
		u.Status(ui.Skipped, "orca settings: "+db+" not found")
		return nil
	}

	if u.Env.TermProgram == "Orca" {
		u.Status(ui.Skipped, "orca settings: run from a terminal outside Orca")
		return nil
	}
	// pgrep exits 1 when no process matches; anything else means Orca may be running.
	err := u.Env.Runner.Run(ctx, env.Cmd{Name: "pgrep", Args: []string{"-x", "Orca"}})
	if err == nil {
		u.Status(ui.Skipped, "orca settings: quit Orca and rerun")
		return nil
	}
	if code, ok := env.ExitCode(err); !ok || code != 1 {
		return fmt.Errorf("orca settings: check whether Orca is running: %w", err)
	}

	errNoPayload := errors.New("orca settings merge produced no payload (settings.jsonc missing, or no settings row)")
	repo, err := os.ReadFile(filepath.Join(u.Dir, orcaSettingsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return errNoPayload
	}
	if err != nil {
		return err
	}

	patch, err := parseJSONC(repo)
	if err != nil {
		return err
	}

	conn, err := openDB(db)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var current sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT payload FROM profile_state_documents WHERE domain='settings'`).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && current.String == "") {
		return errNoPayload
	}
	if err != nil {
		return err
	}
	target, err := parseJSONC([]byte(current.String))
	if err != nil {
		return err
	}
	// RFC 7396 merge patch: nested objects merge, null deletes a key.
	payload, err := marshal(mergePatch(target, patch), "")
	if err != nil {
		return err
	}

	sum := sha256.Sum256(payload)
	if _, err := tx.ExecContext(ctx, `UPDATE profile_state_documents SET payload = ?, content_hash = ? WHERE domain='settings'`, string(payload), hex.EncodeToString(sum[:])); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	u.Status(ui.Merged, "orca settings → "+db)
	return nil
}
