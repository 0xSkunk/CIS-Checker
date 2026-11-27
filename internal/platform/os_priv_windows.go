//go:build windows

// os_priv_stub.go

package platform

import (
	"fmt"
	"log"

	"github.com/shirou/gopsutil/v4/host"
	"golang.org/x/sys/windows"
)

func isPrivileged() (bool, error) {
	// Obtiene el token del proceso actual y comprueba si está elevado.
	return windows.GetCurrentProcessToken().IsElevated(), nil
}

func CheckOSPrivileges() (string, bool) {
	info, err := host.Info()
	if err != nil {
		log.Fatal(err)
	}
	so := fmt.Sprintf("%s_%s", info.Platform, info.PlatformVersion)
	if info.OS == "linux" {
		so := "No es windows"
		priv := false
		return so, priv
	}

	if info.OS == "windows" {
		priv, err := isPrivileged()
		if err != nil {
			log.Fatalf("Error: %s", err)
		}
		return so, priv
	}

	log.Fatalf("Sistema operativo no soportado: %s", so)
	return "", false
}
