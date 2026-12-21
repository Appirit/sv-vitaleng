package ssv

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"vitaleng/internal/domain"
)

const defaultSesamIni = "./data/sesam.ini" // défaut du wrapper apissv9

// Nom de fichier simple : ni chemin, ni caractère pouvant ajouter une ligne au sesam.ini
var virtualName = regexp.MustCompile(`^\w([\w. -]*\w)?$`)

// SetVirtualVitale désigne la carte Vitale virtuelle dans la section [Testssv] du sesam.ini.
// La carte doit exister dans le RepertoireTravail : sinon les API SSV liraient, sans erreur, la carte du lecteur.
// La section est remplacée si elle existe ; le reste du fichier est conservé à l'octet près.
func (r *Runtime) SetVirtualVitale(name string) error {
	if !virtualName.MatchString(name) {
		return domain.ErrInvalidVirtualCard
	}
	r.iniMu.Lock()
	defer r.iniMu.Unlock()

	content, err := os.ReadFile(r.ini)
	if err != nil {
		return fmt.Errorf("sesam.ini : %w", err)
	}
	dir, err := workDir(content)
	if err != nil {
		return err
	}
	info, err := os.Stat(filepath.Join(dir, name))
	if errors.Is(err, os.ErrNotExist) || err == nil && !info.Mode().IsRegular() {
		return domain.ErrVirtualCardNotFound
	}
	if err != nil {
		return fmt.Errorf("carte virtuelle : %w", err)
	}
	// remplacement par renommage : les API SSV ne lisent jamais un fichier incomplet
	tmp := r.ini + ".tmp"
	if err := os.WriteFile(tmp, withVirtualVitale(content, name), 0o644); err != nil {
		return fmt.Errorf("sesam.ini : %w", err)
	}
	if err := os.Rename(tmp, r.ini); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("sesam.ini : %w", err)
	}
	return nil
}

// workDir lit [COMMUN] RepertoireTravail, dossier des cartes virtuelles
func workDir(content []byte) (string, error) {
	section := ""
	for line := range bytes.Lines(content) {
		// fichier en ANSI : octets et caractères Unicode coïncident hors de 0x80-0x9F
		runes := make([]rune, len(line))
		for i, b := range line {
			runes[i] = rune(b)
		}
		s := strings.TrimSpace(string(runes))
		if strings.HasPrefix(s, "[") {
			section = s
			continue
		}
		key, value, _ := strings.Cut(s, "=")
		value = strings.TrimSpace(value)
		if value != "" && strings.EqualFold(section, "[COMMUN]") && strings.EqualFold(strings.TrimSpace(key), "RepertoireTravail") {
			// balise du wrapper, encore présente si les API SSV n'ont pas été initialisées (-nossv)
			return strings.ReplaceAll(value, "<local>", "."), nil
		}
	}
	return "", errors.New("sesam.ini : RepertoireTravail absent de la section [COMMUN]")
}

// withVirtualVitale retire toute section [Testssv] et l'écrit en fin de fichier
func withVirtualVitale(content []byte, name string) []byte {
	var out []byte
	skip := false
	for line := range bytes.Lines(content) {
		if t := bytes.TrimSpace(line); bytes.HasPrefix(t, []byte("[")) {
			skip = strings.EqualFold(string(t), "[Testssv]")
		}
		if !skip {
			out = append(out, line...)
		}
	}
	if out = bytes.TrimRight(out, "\r\n"); len(out) > 0 {
		out = append(out, "\r\n\r\n"...)
	}
	return append(out, "[Testssv]\r\nNumerofichiervitale=1\r\nNomfichiervitale1="+name+"\r\n"...)
}
