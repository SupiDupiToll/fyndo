// Package store kapselt den Zugriff auf die Postgres-Datenbank (Neon).
package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

// Open erzeugt einen kleinen Verbindungspool. Die App laeuft auf einem VPS und
// haelt damit (anders als der Cloudflare-Worker) echte TCP-Verbindungen.
func Open(ctx context.Context, databaseURL string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("DATABASE_URL ungueltig: %w", err)
	}
	cfg.MaxConns = 8
	cfg.MinConns = 1
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.HealthCheckPeriod = time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("verbindungspool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("datenbank nicht erreichbar: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

// newID erzeugt eine zufaellige, cuid-aehnliche ID ("c" + 24 Hex-Zeichen).
// Die genaue Form ist irrelevant, sie muss nur eindeutig und TEXT sein.
func newID() string {
	var raw [12]byte
	if _, err := rand.Read(raw[:]); err != nil {
		// crypto/rand schlaegt praktisch nie fehl; im Zweifel lieber panic als
		// eine doppelte ID in die Datenbank zu schreiben.
		panic("zufallsquelle nicht verfuegbar: " + err.Error())
	}
	return "c" + hex.EncodeToString(raw[:])
}
