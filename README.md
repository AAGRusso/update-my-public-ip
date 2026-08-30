# update-my-public-ip

Actualizador dinámico de registros DNS en Cloudflare (DDNS). Obtiene la IP pública actual y actualiza registros tipo A en Cloudflare si han cambiado.

## Características

- Soporte para múltiples registros DNS
- Modo daemon con loop interno (`-d`)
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

## Configuración

El archivo de configuración se busca en este orden:
1. `./update-my-public-ip.conf` (junto al ejecutable)
2. `/etc/update-my-public-ip.conf` (configuración global)

Crea o edita el archivo basándote en el ejemplo:

```bash
cp configs/update-my-public-ip.conf.example update-my-public-ip.conf
nano update-my-public-ip.conf
```

### Configuración completa

```conf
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

### Ver configuración actual

```bash
./update-my-public-ip -info
```

Salida de ejemplo:

```
--- update-my-public-ip v2.0 - Config Info ---
Config search:   update-my-public-ip.conf, /etc/update-my-public-ip.conf
Zone ID:         c272c790fbb9d657fb062aac06273010
API Token:       cfat_2j...4bce
IP Service:      https://api.ipify.org
Interval:        5 min
Max Retries:     3
Last IP file:    ip_lastip.txt
Log file:        ip_updates.log
DNS Records:     1
  Record1:       juanma.gosub.es (75487803cbc...) proxied=false
Telegram:        false
Webhook:         false
Last known IP:   51.210.26.1
Current IP:      85.120.33.10
```

### Config file alternativo

```bash
./update-my-public-ip -c /ruta/otro/config.conf
```

## Programar ejecución periódica

### Linux (systemd timer)

```bash
sudo bash scripts/install_linux.sh
```

### Windows (Task Scheduler)

```powershell
.\scripts\install_windows.ps1
```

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
