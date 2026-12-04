// Commande partitions : serveur web léger pour consulter des partitions
// ChordPro (paroles + accords). Prévu pour tourner sur un Raspberry Pi,
// derrière un reverse proxy HTTPS.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"partitions/internal/catalog"
	"partitions/internal/web"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "adresse d'écoute HTTP")
	songs := flag.String("songs", "./songs", "dossier contenant les partitions .cho")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(*addr, *songs, log); err != nil {
		log.Error("arrêt sur erreur", "erreur", err)
		os.Exit(1)
	}
}

func run(addr, songsDir string, log *slog.Logger) error {
	cat, err := catalog.Load(songsDir, log)
	if err != nil {
		return err
	}
	log.Info("partitions chargées", "dossier", songsDir, "chansons", cat.Len())

	handler, err := web.New(cat, log)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Arrêt propre sur SIGINT / SIGTERM (systemd).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errc := make(chan error, 1)
	go func() {
		log.Info("serveur démarré", "adresse", "http://"+addr)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		log.Info("arrêt demandé")
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
