package main

import (
	"context"

	"anteiku/internal/database"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// App struct
type App struct {
	ctx context.Context
	db  *pgxpool.Pool
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	godotenv.Load()

	db, err := database.NewPool(ctx)
	if err != nil {
		panic(err)
	}

	a.db = db
}

func (a *App) shutdown(ctx context.Context) {
	if a.db != nil {
		a.db.Close()
	}
}
