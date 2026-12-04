//go:build !linux

package catalog

import "context"

// Watch maintient le catalogue à jour jusqu'à l'annulation de ctx. Hors de
// Linux, le dossier est vérifié périodiquement.
func (c *Catalog) Watch(ctx context.Context) {
	c.poll(ctx, pollInterval)
}
