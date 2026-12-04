package catalog

import (
	"context"
	"time"
)

// Réglages de la surveillance (modifiables par les tests).
var (
	pollInterval = 5 * time.Second        // vérification périodique, faute d'inotify
	debounce     = 200 * time.Millisecond // silence attendu après un événement
)

// sync appelle Sync et journalise une éventuelle erreur.
func (c *Catalog) sync() {
	if err := c.Sync(); err != nil {
		c.log.Warn("synchronisation des partitions", "erreur", err)
	}
}

// poll vérifie le dossier à intervalle régulier jusqu'à l'annulation de ctx.
func (c *Catalog) poll(ctx context.Context, every time.Duration) {
	c.log.Info("surveillance des partitions par vérification périodique", "intervalle", every)
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			c.sync()
		}
	}
}
