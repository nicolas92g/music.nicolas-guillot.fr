package catalog

import (
	"context"
	"errors"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// Événements qui déclenchent une synchronisation.
const watchMask = unix.IN_CREATE | unix.IN_DELETE | unix.IN_MODIFY | unix.IN_CLOSE_WRITE |
	unix.IN_MOVED_FROM | unix.IN_MOVED_TO | unix.IN_ATTRIB | unix.IN_DELETE_SELF | unix.IN_MOVE_SELF

// Watch maintient le catalogue à jour jusqu'à l'annulation de ctx. Sous
// Linux, il attend les notifications du noyau (inotify) : aucun travail tant
// que rien ne change. Les événements ne font que déclencher Sync, après
// 200 ms de calme. Si inotify est indisponible, ou si le dossier surveillé
// disparaît, il se replie sur une vérification périodique.
func (c *Catalog) Watch(ctx context.Context) {
	if err := c.inotify(ctx); err != nil {
		c.log.Warn("notifications du noyau indisponibles", "erreur", err)
		c.poll(ctx, pollInterval)
	}
}

// inotify renvoie nil à l'annulation de ctx, une erreur s'il faut se replier.
func (c *Catalog) inotify(ctx context.Context) error {
	fd, err := unix.InotifyInit1(unix.IN_CLOEXEC | unix.IN_NONBLOCK)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	root, err := unix.InotifyAddWatch(fd, c.dir, watchMask)
	if err != nil {
		return err
	}
	c.log.Info("surveillance des partitions activée", "dossier", c.dir)
	// inotify n'est pas récursif : chaque sous-dossier d'artiste est suivi
	// à part, après chaque synchronisation (un dossier créé entre-temps
	// produit un événement sur la racine, donc une synchronisation qui le
	// lit en entier).
	syncAndWatch := func() {
		c.sync()
		dirs, err := c.subdirs()
		if err != nil {
			return
		}
		for _, d := range dirs {
			// Sans effet sur un dossier déjà suivi ; un échec (dossier
			// disparu) est rattrapé à la prochaine synchronisation.
			_, _ = unix.InotifyAddWatch(fd, filepath.Join(c.dir, d), watchMask)
		}
	}
	syncAndWatch() // changements survenus entre le chargement et la surveillance

	buf := make([]byte, 64<<10)
	var due time.Time // synchronisation en attente
	for {
		if ctx.Err() != nil {
			return nil
		}
		// Attente bornée à 1 s pour vérifier régulièrement ctx.
		timeout := 1000
		if !due.IsZero() {
			timeout = int(max(0, time.Until(due).Milliseconds()))
		}
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, err := unix.Poll(fds, timeout)
		if err != nil && !errors.Is(err, unix.EINTR) {
			return err
		}
		if n > 0 {
			r, err := unix.Read(fd, buf)
			if err != nil && !errors.Is(err, unix.EAGAIN) {
				return err
			}
			if gone := dirGone(buf[:max(r, 0)], int32(root)); gone {
				return errors.New("dossier des partitions supprimé ou déplacé")
			}
			due = time.Now().Add(debounce)
			continue
		}
		if !due.IsZero() && !time.Now().Before(due) {
			due = time.Time{}
			syncAndWatch()
		}
	}
}

// dirGone indique si les événements lus signalent la disparition du dossier
// des partitions lui-même (descripteur root) ; celle d'un sous-dossier
// d'artiste est un changement ordinaire.
func dirGone(buf []byte, root int32) bool {
	for off := 0; off+unix.SizeofInotifyEvent <= len(buf); {
		ev := (*unix.InotifyEvent)(unsafe.Pointer(&buf[off]))
		if ev.Wd == root && ev.Mask&(unix.IN_DELETE_SELF|unix.IN_MOVE_SELF|unix.IN_IGNORED) != 0 {
			return true
		}
		off += unix.SizeofInotifyEvent + int(ev.Len)
	}
	return false
}
