# CIS Checker

**Idiomas:** [English](README.md) | Español

**Auditor de hardening para Linux y Windows basado en CIS Benchmarks.**

`CIS Checker` es una herramienta CLI escrita en Go que evalúa el nivel de endurecimiento (hardening) de un sistema operativo, comparando su configuración real contra los controles definidos en los CIS Benchmarks. Genera reportes en consola y JSON/HTML, y está diseñada para distribuirse como un único binario portable y sin dependencias externas.

**Estado:** MVP funcional. Actualmente soporta checks de registro en Windows (`registry`), operadores `equals`, `contains` y `regex`, y la semántica `absent_is_compliant`. Los checks de `command` y `file` están en desarrollo.


## Tabla de contenidos

- [Características](#características)
- [Cómo funciona](#cómo-funciona)
- [Instalación](#instalación)
- [Uso](#uso)
- [Estructura del proyecto](#estructura-del-proyecto)
- [Roadmap](#roadmap)
- [Licencia](#licencia)

## Características

- **Motor declarativo:** Las reglas de seguridad se definen en archivos YAML externos. Puedes añadir o actualizar controles sin recompilar la aplicación.
- **Detección de plataforma:** Identifica automáticamente el sistema operativo y su versión, cargando únicamente las reglas aplicables.
- **Checks nativos:**
  - `registry` (Windows): Lectura de valores DWORD y QWORD del registro, incluyendo la detección de valores ausentes y la semántica `absent_is_compliant`.
- **Evaluador flexible:** Soporta los operadores `equals`, `contains` y `regex`. Distingue entre fallos de cumplimiento (`FAIL`) y errores de ejecución (`ERROR`).
- **Reportes:** Salida por consola y exportación a JSON/HTML (en desarrollo).

## Cómo funciona

El flujo de ejecución está diseñado para ser sencillo y modular:

1. **Detección:** `platform` identifica el sistema operativo, su versión y si la aplicación se ejecuta con privilegios elevados.
2. **Carga:** `parser` lee los archivos YAML de `rules/<os>/<version>/`, valida cada regla y las filtra según la plataforma detectada.
3. **Ejecución:** `engine.Runner` orquesta la ejecución de las reglas (secuencial por ahora, con concurrencia prevista para futuras versiones). Para cada regla, `exec` despacha el check correspondiente a través de `checks`.
4. **Evaluación:** El check devuelve el valor obtenido y un posible error de ejecución. `evaluator.Evaluate` compara el resultado con el valor `expected` definido en el YAML, utilizando el `operator` especificado y generando un `AuditResult` (`PASS`, `FAIL` o `ERROR`).
5. **Reporte:** El `AuditResult` se formatea para la consola o se serializa a JSON/HTML.

## Instalación

**Requisitos:**

- Go 1.21 o superior.
- En Windows, se recomienda ejecutar la herramienta como Administrador para realizar los checks de registro.

**Compilar desde el código fuente:**

```bash
git clone https://github.com/tu-usuario/Hardening.git
cd Hardening
go build -o hardening .
```

Esto generará un binario `hardening` (o `hardening.exe` en Windows) que podrás ejecutar directamente.

## Uso

La herramienta no requiere flags. Detecta automáticamente el sistema operativo y ejecuta las reglas disponibles.

```bash
./hardening
```

## Ejemplo de salida (Windows)

```text
[PASS] WIN11-FW-001 — Habilitar el Firewall en el perfil de dominio
[FAIL] WIN11-FW-002 — Habilitar el Firewall en el perfil privado
    value "0" != expected "1"
[PASS] WIN11-FW-003 — Bloquear las conexiones entrantes por defecto
    value not present; secure OS default applies
```

## Estructura de una regla YAML

Ejemplo de definición de una regla de seguridad:

```yaml
- id: "WIN11-FW-001"
  title: "Habilitar el Firewall en el perfil de dominio"
  description: "Protege los equipos conectados a redes de dominio..."
  os: "windows"
  severity: "critical"
  check:
    type: "registry"
    path: "SYSTEM\\CurrentControlSet\\Services\\SharedAccess\\Parameters\\FirewallPolicy\\DomainProfile"
    target: "EnableFirewall"
    operator: "equals"
    expected: "1"
    # absent_is_compliant: true  # Opcional: asume el valor seguro por defecto del SO si el valor no existe.
  remediation: "Ejecutar 'Set-NetFirewallProfile -Profile Domain -Enabled True' en PowerShell."
```

## Roadmap

- [x] Checks de registry (DWORD/QWORD y valores ausentes).
- [x] Evaluador con operadores `equals`, `contains` y `regex`.
- [x] Semántica `absent_is_compliant`.
- [ ] Ejecución concurrente en el runner (`errgroup`, `recover`, timeouts).
- [ ] Check de `command` (ejecución de comandos de shell).
- [ ] Check de `file` (permisos POSIX en Linux).
- [ ] Reporter de consola con colores y tablas.
- [ ] Reporters JSON y HTML autocontenidos.
- [ ] Operador `permissions`.

## Licencia

Consulta el archivo [LICENSE](LICENSE) para más información.