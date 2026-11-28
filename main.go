package main

import (
	"Hard/internal/engine"
	"Hard/internal/parser"
	"Hard/internal/platform"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
)

// Funcion para conocer el PATH dependiendo del SO
func know_path(so string) string {
	switch {
	case strings.Contains(so, "Windows 11"):
		fmt.Println("Es Windows 11")
		return "rules/windows_11/*.yaml"
	case strings.Contains(so, "Server 2022"):
		fmt.Println("Es Server_2022")
		return "rules/server_2022/*.yaml"
	}
	return ""
}

func main() {
	// ctx que se cancela con Ctrl+C (SIGINT)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Obtenemos el SO y si esta usando PRIV para ejecutar.
	so, priv := platform.CheckOSPrivileges()
	if !priv {
		log.Fatal("Executed without privilegies")
	}

	// Obtenemos el PATH de los YAML
	path := know_path(so)

	// Cargamos los YAML y Recibimos un Slice con todos cargados.
	load_yaml, err_parser := parser.Load(path)
	if err_parser != nil {
		log.Fatalf("No se pudieron cargar las reglas: %v", err_parser)
	}
	results, err := engine.Runner(ctx, load_yaml)
	if err != nil {

	}
	fmt.Printf("Results: %s\n", results)
	fmt.Printf("Sistema operativo: %s\n", so)
	fmt.Printf("Privilegios: %t\n", priv)
	fmt.Printf("Path segun sistema: %s\n", path)
	//fmt.Printf("Lo que devuelve el parser: %s\n", load_yaml)
}
