package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mohan9182/envelo/internal/authservice"
	"github.com/mohan9182/envelo/internal/config"
	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/deliveryservice"
	"github.com/mohan9182/envelo/internal/evaluatorservice"
	"github.com/mohan9182/envelo/internal/imap"
	"github.com/mohan9182/envelo/internal/logging"
	"github.com/mohan9182/envelo/internal/mailboxservice"
	"github.com/mohan9182/envelo/internal/notifierservice"
	"github.com/mohan9182/envelo/internal/parserservice"
	"github.com/mohan9182/envelo/internal/pollerservice"
	sqliterepo "github.com/mohan9182/envelo/internal/repo/sqlite"
	"github.com/mohan9182/envelo/internal/secrets"
	"github.com/mohan9182/envelo/internal/server"
	"github.com/mohan9182/envelo/internal/settingsservice"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "envelo:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	slog.SetDefault(logging.New(cfg.LogFormat, cfg.LogLevel))
	slog.Info("envelo starting",
		"version", server.Version,
		"addr", cfg.Addr,
		"dataDir", cfg.DataDir,
		"retentionDays", cfg.RetentionDays,
		"logLevel", cfg.LogLevel.String(),
		"logFormat", cfg.LogFormat,
	)

	dbs, err := db.Open(cfg.SQLitePath)
	if err != nil {
		return err
	}
	defer dbs.Close()

	cipher, err := secrets.New(cfg.SecretKey)
	if err != nil {
		return err
	}

	authRepo := sqliterepo.NewAuthRepo(dbs)
	mailboxRepo := sqliterepo.NewMailboxRepo(dbs)
	folderRepo := sqliterepo.NewFolderStateRepo(dbs)
	messageRepo := sqliterepo.NewMessageRepo(dbs)
	parserRepo := sqliterepo.NewParserRepo(dbs)
	notifierRepo := sqliterepo.NewNotifierRepo(dbs)
	matchRepo := sqliterepo.NewMatchRepo(dbs)
	settingsRepo := sqliterepo.NewSettingsRepo(dbs)
	idempotencyRepo := sqliterepo.NewIdempotencyRepo(dbs)

	opener := imap.NewGIMAPOpener()

	auth := authservice.New(authRepo, cfg.SessionTTL)
	mailboxes := mailboxservice.New(mailboxRepo, cipher, opener)
	parsers := parserservice.New(parserRepo, mailboxRepo, notifierRepo)
	evaluator := evaluatorservice.New(parserRepo, matchRepo)
	delivery := deliveryservice.New(matchRepo, notifierRepo, cipher)
	notifiers := notifierservice.New(notifierRepo, cipher, delivery)
	settings := settingsservice.New(settingsservice.Deps{
		Settings:    settingsRepo,
		Messages:    messageRepo,
		Idempotency: idempotencyRepo,
		Retention:   cfg.RetentionDays,
		Version:     server.Version,
	})
	poller := pollerservice.New(pollerservice.Deps{
		Mailboxes: mailboxRepo,
		Folders:   folderRepo,
		Messages:  messageRepo,
		Connector: mailboxes,
		Evaluator: evaluator.HandleMessage,
	})

	handler := server.New(server.Deps{
		Cfg:         cfg,
		DB:          dbs,
		Auth:        auth,
		Mailboxes:   mailboxes,
		Parsers:     parsers,
		Notifiers:   notifiers,
		Poller:      poller,
		Evaluator:   evaluator,
		Delivery:    delivery,
		Settings:    settings,
		Messages:    messageRepo,
		Folders:     folderRepo,
		Matches:     matchRepo,
		Idempotency: idempotencyRepo,
	}).Handler()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go poller.Run(ctx, 30*time.Second)
	go delivery.Run(ctx, 15*time.Second)
	go settings.Run(ctx, 24*time.Hour)
	go auth.Run(ctx, 24*time.Hour)

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("envelo listening", "addr", cfg.Addr, "version", server.Version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
		slog.Info("shutting down")
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
