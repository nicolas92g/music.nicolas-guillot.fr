package main

import (
	"archive/zip"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// writeArchive crée le zip out avec tous les fichiers réguliers de dir
// (sous-dossiers compris, donc la corbeille), chemins relatifs à dir. Les
// temporaires d'écriture (.*.tmp) sont exclus. Le zip est écrit dans un
// temporaire puis renommé : un zip incomplet n'a jamais son nom final.
func writeArchive(dir, out string) (n int, err error) {
	info, err := os.Stat(dir)
	if err != nil {
		return 0, err
	}
	if !info.IsDir() {
		return 0, fmt.Errorf("%s n'est pas un dossier", dir)
	}
	tmp, err := os.CreateTemp(filepath.Dir(out), "."+filepath.Base(out)+"-*.tmp")
	if err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	zw := zip.NewWriter(tmp)
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if !d.Type().IsRegular() || (strings.HasPrefix(name, ".") && strings.HasSuffix(name, ".tmp")) {
			return nil // dossiers (parcourus), liens, fichiers spéciaux, temporaires
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		h, err := zip.FileInfoHeader(fi)
		if err != nil {
			return err
		}
		h.Name = filepath.ToSlash(rel)
		h.Method = zip.Deflate
		w, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		if _, err := io.Copy(w, f); err != nil {
			return err
		}
		n++
		return nil
	})
	if err != nil {
		return 0, err
	}
	if err = errors.Join(zw.Close(), tmp.Sync(), tmp.Close()); err != nil {
		return 0, err
	}
	if err = os.Chmod(tmp.Name(), 0o644); err != nil {
		return 0, err
	}
	if err = os.Rename(tmp.Name(), out); err != nil {
		return 0, err
	}
	return n, nil
}

// runBackup implémente « partitions sauvegarde -songs DIR -out FICHIER.zip ».
func runBackup(args []string) int {
	fl := flag.NewFlagSet("sauvegarde", flag.ContinueOnError)
	songs := fl.String("songs", "./songs", "dossier des partitions à sauvegarder")
	out := fl.String("out", "", "fichier zip à créer (remplacé s'il existe)")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if *out == "" {
		fmt.Fprintln(os.Stderr, "Erreur : -out est obligatoire")
		return 2
	}
	n, err := writeArchive(*songs, *out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erreur :", err)
		return 1
	}
	fmt.Printf("%s : %d fichiers\n", *out, n)
	return 0
}
