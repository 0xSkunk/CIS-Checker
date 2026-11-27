package parser

import (
	"Hard/internal/models"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

func Load(path string) ([]models.Rule, error) {
	// Nuestro slice general que contendra todas las reglas.
	var rules []models.Rule

	// Recibimos el path dependiendo de nuestro Sistema operativo y version(Gestionado por platform/os_priv.go).
	files, err := filepath.Glob(path)
	if err != nil {
		fmt.Println("Error al cargar archivos")
	}
	// Creamos un for que recorrera cada archivo y su contenido.
	for _, r := range files {
		content, err := os.ReadFile(r)
		if err != nil {
			fmt.Printf("Error leyendo %s %v\n", r, err)
			continue
		}
		// Creamos otro slice donde iran las reglas de un mismo archivo que despues se uniran al general.
		var FilesRules []models.Rule
		if err := yaml.Unmarshal(content, &FilesRules); err != nil {
			return nil, fmt.Errorf("error parseando YAML en %s: %w", r, err)
		}
		rules = append(rules, FilesRules...)
	}
	return rules, nil

}
