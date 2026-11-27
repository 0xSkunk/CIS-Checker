//go:build !windows

// os_priv_stub.go
package platform

import (
	"fmt"
	"log"
	"os"

	"github.com/shirou/gopsutil/v4/host"
)

func isPrivileged() bool { // Funcion para comprobar si es Priv
	return os.Geteuid() == 0
}

func CheckOSPrivileges() (string, bool) { // Funcion para comprobar el SO
	info, err := host.Info()
	if err != nil {
		log.Fatal(err)
	}
	so := fmt.Sprintf("%s_%s", info.Platform, info.PlatformVersion)
	if info.OS == "linux" {
		priv := isPrivileged()
		return so, priv
	}

	if info.OS == "windows" {
		so := "Not Linux"
		priv := false
		return so, priv
	}

	log.Fatalf("Sistema operativo no soportado: %s", so)
	return "", false
}
