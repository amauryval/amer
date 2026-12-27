package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"modernc.org/sqlite"
)

type guard struct {
	allowed    bool
	rolledBack bool
}

func (g *guard) install(conn *sql.Conn) error {
	g.rolledBack = false
	return registerHooks(conn, func() int32 {
		if g.allowed {
			return 0
		}
		return 1
	}, func() { g.rolledBack = true })
}

func (g *guard) remove(conn *sql.Conn) error {
	return registerHooks(conn, nil, nil)
}

func (g *guard) commit(ctx context.Context, conn *sql.Conn) error {
	g.allowed = true
	defer func() { g.allowed = false }()
	_, err := conn.ExecContext(ctx, "COMMIT")
	return err
}

func registerHooks(conn *sql.Conn, commit sqlite.CommitHookFn, rollback sqlite.RollbackHookFn) error {
	err := conn.Raw(func(driverConn any) error {
		registerer, ok := driverConn.(sqlite.HookRegisterer)
		if !ok {
			return errors.New("the driver offers no commit hook")
		}
		registerer.RegisterCommitHook(commit)
		registerer.RegisterRollbackHook(rollback)
		return nil
	})
	if err != nil {
		return fmt.Errorf("register the transaction hooks: %w", err)
	}
	return nil
}

func rollback(conn *sql.Conn) {
	_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
}
