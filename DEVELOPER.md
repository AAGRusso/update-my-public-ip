# Guía de Desarrollo

## Estructura del proyecto

```
update-my-public-ip/
├── cmd/
│   └── updater/
│       └── main.go                  # Entry point, parseo de args
├── internal/
│   ├── config/
│   │   ├── config.go                # Config, loadConfig, validateConfig, env vars
│   │   └── config_test.go
│   ├── cloudflare/
│   │   ├── client.go                # updateDNSRecord, retry
│   │   └── client_test.go
│   ├── network/
│   │   ├── ip.go                    # getPublicIP, retry
│   │   └── ip_test.go
│   └── notify/
│       ├── notifier.go              # Interfaz Notifier
│       ├── telegram.go              # Telegram Bot API
│       ├── webhook.go               # Webhook genérico
│       └── notify_test.go
├── configs/
│   └── update-my-public-ip.conf.example
├── scripts/
│   ├── build.sh
│   ├── install_linux.sh
│   └── install_windows.ps1
├── go.mod
├── .gitignore
├── README.md
└── DEVELOPER.md
```

## Dependencias

Solo usa la estándar de Go (`stdlib`). No hay dependencias externas.

## Compilación

```bash
chmod +x scripts/build.sh
./scripts/build.sh
```

### Flags de optimización

| Flag | Efecto | Reducción |
|------|--------|-----------|
| `-s` | Elimina tabla de símbolos | ~20% |
| `-w` | Elimina info de debug DWARF | ~15% |
| `-trimpath` | Elimina rutas del filesystem | Seguridad |

### Compilar manualmente

```bash
# Linux
go build -ldflags="-s -w" -trimpath -o update-my-public-ip ./cmd/updater

# Windows
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -trimpath -o update-my-public-ip.exe ./cmd/updater
```

## Arquitectura

### Paquetes

| Paquete | Responsabilidad |
|---------|----------------|
| `cmd/updater` | Entry point, parseo de args, orquestación |
| `internal/config` | Carga de config, validación, env vars, debug logging |
| `internal/cloudflare` | Comunicación con API Cloudflare |
| `internal/network` | Obtención de IP pública |
| `internal/notify` | Sistema de notificaciones extensible |

### Flujo principal

```
1. Parsear args (-d, -info, -c)
2. Cargar config (file + env vars)
3. Validar config
4. Ejecutar:
   - info → mostrar config y salir
   - daemon → loop con ticker (re-lee config en cada ciclo)
   - default → ejecución única
5. Obtener IP pública (con retry)
6. Comparar con última IP conocida
7. Para cada registro DNS:
   - Actualizar en Cloudflare (con retry)
   - Notificar (éxito o error grave)
8. Guardar IP conocida
```

### Modo daemon y re-leeída de config

En modo daemon (`-d`), el config se re-lee en cada ciclo del ticker:

```go
for range ticker.C {
    cfg = reloadConfig(cfg, configPath)  // Recargar config
    doUpdate(cfg, ipFile, logFilePath, notifiers)
}
```

Si hay error releyendo el config, se usa el anterior y se registra en el log.

Esto permite cambiar opciones como `Debug`, `Interval`, o records sin reiniciar el daemon.

### Modo Debug

Cuando `Debug=true`:

1. **Salida por consola**: Logs `[DEBUG]` con detalles del funcionamiento
2. **Archivo de log**: Entradas adicionales para monitoreo:
   - `Config recargada` — en cada ciclo del daemon
   - `CHECK: IP actual X, sin cambios` — cuando la IP no cambia
   - `EXITO: X -> Y` — cuando la IP cambia y se actualiza

La función `DebugLog()` solo imprime en consola si `debug=true`:

```go
func DebugLog(debug bool, format string, a ...interface{}) {
    if !debug {
        return
    }
    msg := fmt.Sprintf(format, a...)
    fmt.Printf("[DEBUG] %s\n", msg)
}
```

Para escribir al archivo de log en modo debug:

```go
if cfg.Debug {
    logToFile(logFilePath, "[DEBUG] Config recargada")
}
```

### Configuración

**Prioridad:**
1. Variables de entorno (máxima)
2. Archivo config
3. Valores por defecto

**Búsqueda de config:**
1. Junto al ejecutable
2. `/etc/update-my-public-ip.conf`

**Records múltiples:**
Formato secuencial: `Record1_ID`, `Record1_Name`, `Record1_Proxied`, `Record2_ID`, etc.

### Notificaciones

**Interfaz:**
```go
type Notifier interface {
    Name() string
    Send(message string) error
}
```

**Implementaciones:**
- `Telegram` — Bot API de Telegram
- `Webhook` — POST genérico a URL configurable

**Para agregar nuevo notificador:**
1. Crear archivo `internal/notify/nombre.go`
2. Implementar interfaz `Notifier`
3. Agregar caso en `BuildNotifiers()` en `notifier.go`

### Retry con backoff

```
Intento 0: inmediato
Intento 1: espera 2s
Intento 2: espera 4s
Intento 3: espera 8s
```

Configurable con `MaxRetries` (default: 3).

## Tests

```bash
# Ejecutar todos los tests
go test ./...

# Ejecutar con verbose
go test -v ./...

# Ejecutar con cobertura
go test -cover ./...

# Test de un paquete específico
go test ./internal/config/...
```

### Áreas de test

| Paquete | Cobertura |
|---------|-----------|
| `config` | Parsing, quotes, comments, env vars, validación, records, debug |
| `network` | Mock HTTP server, retry, errores |
| `notify` | Mock HTTP, envío, errores |
| `cloudflare` | Estructura de request, manejo de errores |

## Debugging

```bash
# Compilar sin optimizaciones
go build -o update-my-public-ip-debug ./cmd/updater

# Ejecutar directamente
go run ./cmd/updater
go run ./cmd/updater -info
go run ./cmd/updater -d

# Con config alternativo
go run ./cmd/updater -c /path/to/config.conf
```

## Seguridad

- API token enmascarado en salida de `info`
- Config file no debe versionarse con tokens reales
- Binarios no deben subirse al repositorio
- `ip_lastip.txt` e `ip_updates.log` contienen info sensible

## TODO / Ideas futuras

- [ ] Soporte para registros AAAA (IPv6)
- [ ] Modo dry-run (simular sin actualizar)
- [ ] Health check endpoint (HTTP)
- [ ] Métricas Prometheus
- [ ] Soporte Docker (multi-stage build)
