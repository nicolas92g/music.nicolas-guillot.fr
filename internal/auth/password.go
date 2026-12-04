// Package auth gère l'unique compte administrateur : mot de passe haché,
// sessions en mémoire, jetons anti-falsification et limitation des tentatives
// de connexion.
package auth

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// MinPasswordLength est la longueur minimale d'un mot de passe, en caractères.
const MinPasswordLength = 12

// hashCost est le coût bcrypt : environ 0,3 s de vérification sur un Pi 3.
const hashCost = 12

// ErrPasswordTooShort est renvoyée pour un mot de passe trop court.
var ErrPasswordTooShort = fmt.Errorf("le mot de passe doit contenir au moins %d caractères", MinPasswordLength)

// ValidateNewPassword vérifie qu'un mot de passe peut être adopté.
func ValidateNewPassword(password string) error {
	if utf8.RuneCountInString(password) < MinPasswordLength {
		return ErrPasswordTooShort
	}
	return nil
}

// HashPassword valide puis hache un mot de passe avec bcrypt.
func HashPassword(password string) (string, error) {
	if err := ValidateNewPassword(password); err != nil {
		return "", err
	}
	h, err := bcrypt.GenerateFromPassword([]byte(password), hashCost)
	if err != nil {
		return "", err
	}
	return string(h), nil
}

// HashEnvKey est la clé du haché dans un fichier au format .env.
const HashEnvKey = "PARTITIONS_PASSWORD_HASH"

// LoadHash lit le fichier de mot de passe. Il accepte deux formats : une
// seule ligne contenant le haché bcrypt, ou un fichier .env contenant
// « PARTITIONS_PASSWORD_HASH=<haché> » (guillemets facultatifs, lignes vides
// et commentaires « # » ignorés). Un fichier absent, illisible ou sans haché
// valide est une erreur.
func LoadHash(path string) ([]byte, error) {
	if path == "" {
		return nil, errors.New("aucun fichier de mot de passe configuré")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	hash := findHash(data)
	if _, err := bcrypt.Cost(hash); err != nil {
		return nil, fmt.Errorf("haché bcrypt invalide dans %s : %w", path, err)
	}
	return hash, nil
}

// CheckPassword compare un mot de passe à son haché, en temps constant.
func CheckPassword(hash []byte, password string) bool {
	return bcrypt.CompareHashAndPassword(hash, []byte(password)) == nil
}

// findHash extrait le haché d'un fichier brut ou au format .env.
func findHash(data []byte) []byte {
	for _, line := range bytes.Split(data, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		key, value, isEnv := bytes.Cut(line, []byte("="))
		if !isEnv {
			return line // format brut : la première ligne utile est le haché
		}
		key = bytes.TrimSpace(bytes.TrimPrefix(key, []byte("export ")))
		if string(key) != HashEnvKey {
			continue
		}
		value = bytes.TrimSpace(value)
		if n := len(value); n >= 2 && (value[0] == '\'' || value[0] == '"') && value[n-1] == value[0] {
			value = value[1 : n-1]
		}
		return value
	}
	return nil
}
