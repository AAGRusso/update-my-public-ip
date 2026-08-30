# update-my-public-ip

Actualizador dinámico de registros DNS en Cloudflare (DDNS). Obtiene la IP pública actual y actualiza registros tipo A en Cloudflare si han cambiado.

## Características

- Soporte para múltiples registros DNS
- Modo daemon con loop interno (`-d`)
- Re-lee config en cada ciclo (sin reiniciar daemon)
- Modo debug con logging detallado
- Notificaciones por Telegram y webhook genérico
- Variables de entorno con prioridad sobre config file
- Retry exponencial en errores de red/API
- Validación de configuración al inicio
- Token de API enmascarado en salida de información
- Multiplataforma: Linux y Windows (amd64)

## Requisitos

- Go 1.21 o superior (para compilar)
- Una cuenta de Cloudflare con registros DNS tipo A configurados
- Un API Token de Cloudflare con permisos `Zone:DNS:Edit`

## Instalación

### Compilar desde código fuente

```bash
chmod +x scripts/build.sh
./scripts/build.sh
```

Los binarios se generan en `bin/`:
- `bin/update-my-public-ip` (Linux)
- `bin/update-my-public-ip.exe` (Windows)

### Instalar en Linux

```bash
sudo bash scripts/install_linux.sh
```

Esto instala el binario en `/usr/local/bin/` y crea un servicio systemd con timer.

### Instalar en Windows

```powershell
.\scripts\install_windows.ps1
```

## Configuración

El archivo de configuración se busca en este orden:
1. `./update-my-public-ip.conf` (junto al ejecutable)
2. `/etc/update-my-public-ip.conf` (configuración global)

### Configuración completa

```conf
# Debug mode (logs detallados en el archivo de log)
Debug=false

# Cloudflare API
APIToken="tu_api_token"
ZoneID="tu_zone_id"

# IP service
IPServiceURL="https://api.ipify.org"

# Interval in minutes (daemon mode)
Interval=5

# Max retries on error
MaxRetries=3

# Files
IPFileName="ip_lastip.txt"
LogFileName="ip_updates.log"

# DNS Records (múltiples)
Record1_ID="record_id_1"
Record1_Name="subejemplo.dominio.com"
Record1_Proxied=false

Record2_ID="record_id_2"
Record2_Name="api.dominio.com"
Record2_Proxied=true

# Notifications (optional)
NotifyTelegram=false
TelegramBotToken=""
TelegramChatID=""
NotifyWebhook=false
WebhookURL=""
```

### Obtener los valores de Cloudflare

1. **APIToken**: Cloudflare Dashboard → My Profile → API Tokens → Create Token → "Edit zone DNS"
2. **ZoneID**: Página del dominio → panel derecho
3. **RecordID**: API call o DNS → Records → copiar ID

### Variables de entorno

Las variables de entorno tienen prioridad sobre el config file:

| Variable | Equivalente en config |
|----------|----------------------|
| `CF_DEBUG` | Debug |
| `CF_API_TOKEN` | APIToken |
| `CF_ZONE_ID` | ZoneID |
| `CF_IP_SERVICE_URL` | IPServiceURL |
| `CF_INTERVAL` | Interval |
| `CF_MAX_RETRIES` | MaxRetries |
| `CF_IP_FILE` | IPFileName |
| `CF_LOG_FILE` | LogFileName |
| `CF_NOTIFY_TELEGRAM` | NotifyTelegram |
| `CF_TELEGRAM_BOT_TOKEN` | TelegramBotToken |
| `CF_TELEGRAM_CHAT_ID` | TelegramChatID |
| `CF_NOTIFY_WEBHOOK` | NotifyWebhook |
| `CF_WEBHOOK_URL` | WebhookURL |

## Uso

### Ejecución única (por defecto)

```bash
./update-my-public-ip
```

### Modo daemon (loop cada N minutos)

```bash
./update-my-public-ip -d
```

En modo daemon, el config se re-lee en cada ciclo. Puedes cambiar opciones como `Debug`, `Interval`, o records sin reiniciar el daemon.

### Ver configuración actual

```bash
./update-my-public-ip -info
```

### Config file alternativo

```bash
./update-my-public-ip -c /ruta/otro/config.conf
```

## Modo Debug

Cuando `Debug=true` en el config, el programa escribe entradas detalladas en el log:

```
[2026-08-30 10:42:23] Modo daemon iniciado, intervalo: 5 min
[2026-08-30 10:47:23] [DEBUG] Config recargada
[2026-08-30 10:47:23] [DEBUG] CHECK: IP actual 83.38.106.160, sin cambios
[2026-08-30 10:52:23] [DEBUG] Config recargada
[2026-08-30 10:52:23] EXITO [juanma.gosub.es]: 83.38.106.160 -> 85.120.33.10
```

| Entrada | Descripción |
|---------|-------------|
| `Config recargada` | Se releyó el config correctamente |
| `CHECK: IP actual X, sin cambios` | IP no cambió, sin actualización |
| `EXITO [dominio]: X -> Y` | IP actualizada exitosamente |
| `ERROR ...` | Error obteniendo IP o actualizando DNS |

## Notificaciones

### Telegram

1. Crea un bot con [@BotFather](https://t.me/BotFather)
2. Obtén el token del bot
3. Obtén el chat ID (envía un mensaje a [@userinfobot](https://t.me/userinfobot))
4. Configura en `update-my-public-ip.conf`:

```conf
NotifyTelegram=true
TelegramBotToken="123456:ABC..."
TelegramChatID="-100123456"
```

### Webhook genérico

Envía un POST JSON a la URL configurada:

```json
{
  "text": "✅ IP actualizada\nRegistro: test.com\nAnterior: 1.1.1.1\nNueva: 2.2.2.2",
  "timestamp": "2026-08-29T16:30:00Z",
  "source": "update-my-public-ip"
}
```

Configuración:

```conf
NotifyWebhook=true
WebhookURL="https://hooks.slack.com/services/..."
```

## Programar ejecución periódica

### Linux (systemd timer)

```bash
sudo bash scripts/install_linux.sh
```

Comandos útiles:

```bash
sudo systemctl status update-my-public-ip.timer   # Ver estado del timer
sudo systemctl start update-my-public-ip.service   # Ejecutar ahora
sudo journalctl -u update-my-public-ip             # Ver logs del sistema
sudo nano /etc/update-my-public-ip.conf            # Editar config
```

### Windows (Task Scheduler)

```powershell
.\scripts\install_windows.ps1
```

## Archivos generados

| Archivo | Descripción |
|---------|-------------|
| `ip_lastip.txt` | Última IP pública conocida |
| `ip_updates.log` | Registro de actualizaciones |

## Solución de problemas

| Síntoma | Causa probable |
|---------|---------------|
| `config file not found` | `update-my-public-ip.conf` no existe |
| `APIToken is required` | Falta el token en config o env var |
| `at least one DNS record` | No hay Record*_ID definido |
| `Status 403` | Token sin permisos |
| `Status 404` | ZoneID o RecordID incorrectos |
| Sin cambios (pero IP cambió) | Verificar permisos de escritura en `ip_lastip.txt` |
| Log no se actualiza | Verificar que `Debug=true` o que la IP haya cambiado |
