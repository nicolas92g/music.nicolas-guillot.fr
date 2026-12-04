package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"

	"partitions/internal/auth"
)

// readSecret lit un mot de passe sans l'afficher. Si l'entrée standard n'est
// pas un terminal (script, test), il lit simplement une ligne.
func readSecret(prompt string, in *bufio.Reader, errOut io.Writer) (string, error) {
	fmt.Fprint(errOut, prompt)
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		b, err := term.ReadPassword(fd)
		fmt.Fprintln(errOut)
		return string(b), err
	}
	line, err := in.ReadString('\n')
	if err != nil && !(errors.Is(err, io.EOF) && line != "") {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// hashPassword implémente « partitions hash-password » : double saisie,
// contrôle de la longueur, puis affichage du haché sur la sortie standard.
// Le mot de passe n'est jamais affiché.
func hashPassword(read func(prompt string) (string, error), out, errOut io.Writer) error {
	first, err := read("Mot de passe : ")
	if err != nil {
		return err
	}
	if err := auth.ValidateNewPassword(first); err != nil {
		return err
	}
	second, err := read("Confirmation : ")
	if err != nil {
		return err
	}
	if first != second {
		return errors.New("les deux saisies ne correspondent pas")
	}
	hash, err := auth.HashPassword(first)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, hash)
	fmt.Fprintln(errOut, "Copiez cette ligne dans le fichier passé à -password-file.")
	return nil
}

func runHashPassword() int {
	in := bufio.NewReader(os.Stdin)
	read := func(prompt string) (string, error) { return readSecret(prompt, in, os.Stderr) }
	if err := hashPassword(read, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "Erreur :", err)
		return 1
	}
	return 0
}
