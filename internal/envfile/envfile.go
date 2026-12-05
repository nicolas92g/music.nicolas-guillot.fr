// Package envfile lit la configuration du serveur : variables
// d'environnement, ou à défaut fichier au format .env (« CLÉ=valeur »,
// guillemets facultatifs, lignes vides et commentaires « # » ignorés,
// préfixe « export » accepté).
package envfile

import (
	"os"
	"strings"
)

// Read renvoie les couples clé-valeur d'un fichier .env. Un fichier absent
// donne une table vide, sans erreur ; les autres erreurs de lecture sont
// renvoyées.
func Read(path string) (map[string]string, error) {
	values := map[string]string{}
	if path == "" {
		return values, nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return values, nil
	}
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(strings.TrimPrefix(key, "export "))
		value = strings.TrimSpace(value)
		if n := len(value); n >= 2 && (value[0] == '\'' || value[0] == '"') && value[n-1] == value[0] {
			value = value[1 : n-1]
		}
		values[key] = value
	}
	return values, nil
}

// Lookup renvoie la valeur d'une clé : la variable d'environnement si elle
// est définie et non vide, sinon la valeur du fichier.
func Lookup(file map[string]string, key string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return file[key]
}
