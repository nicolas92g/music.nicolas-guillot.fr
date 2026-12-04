// Commande partitions : serveur web léger pour consulter des partitions
// ChordPro (paroles + accords). Prévu pour tourner sur un Raspberry Pi,
// derrière un reverse proxy HTTPS.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"partitions/internal/auth"
	"partitions/internal/catalog"
	"partitions/internal/store"
	"partitions/internal/web"
)

// version est fixée à la compilation : -ldflags "-X main.version=…".
var version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println(version)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "hash-password" {
		os.Exit(runHashPassword())
	}
	if len(os.Args) > 1 && os.Args[1] == "sauvegarde" {
		os.Exit(runBackup(os.Args[2:]))
	}
	addr := flag.String("addr", "127.0.0.1:8080", "adresse d'écoute HTTP")
	songs := flag.String("songs", "./songs", "dossier contenant les partitions .cho")
	passwordFile := flag.String("password-file", ".env", "fichier contenant le haché du mot de passe administrateur, brut ou au format .env (absent : édition désactivée)")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(*addr, *songs, *passwordFile, log); err != nil {
		log.Error("arrêt sur erreur", "erreur", err)
		os.Exit(1)
	}
}

// loadPassword lit le haché du mot de passe. En cas d'absence ou d'erreur,
// l'édition est désactivée (nil) et un avertissement est journalisé.
func loadPassword(path string, log *slog.Logger) []byte {
	hash, err := auth.LoadHash(path)
	if err != nil {
		log.Warn("édition désactivée, site en lecture seule", "raison", err)
		return nil
	}
	log.Info("édition activée", "mot_de_passe", path)
	return hash
}

func run(addr, songsDir, passwordFile string, log *slog.Logger) error {
	cat, err := catalog.Load(songsDir, log)
	if err != nil {
		return err
	}
	log.Info("partitions chargées", "dossier", songsDir, "chansons", cat.Len())

	handler, err := web.New(cat, log, web.Options{
		PasswordHash: loadPassword(passwordFile, log),
		Store:        store.New(songsDir),
	})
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

	// Le site suit le dossier des partitions : ajouts, modifications et
	// suppressions faits à la main sont pris en compte sans redémarrage.
	go cat.Watch(ctx)

	errc := make(chan error, 1)
	go func() {
		log.Info("serveur démarré", "adresse", "http://"+addr, "version", version)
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
