# Go Payment API

API REST en Go con Gin para simulación de pagos. Proyecto de práctica orientado a roles de Backend Developer en infraestructura de pagos.

## Stack

- **Go 1.21+**
- **Gin** - Framework HTTP

## Estructura del proyecto

```
go-payment-api/
├── main.go                 # Entry point
├── config/                 # Configuración
├── internal/
│   ├── handlers/           # HTTP handlers
│   ├── models/             # DTOs y estructuras
│   └── routes/             # Definición de rutas
├── go.mod
├── .env.example
└── README.md
```

## Ejecución

```bash
# Instalar dependencias
go mod tidy

# Ejecutar (puerto 3000 por defecto)
go run main.go
```

Con variable de entorno:
```bash
PORT=8080 go run main.go
```

## Endpoints

### GET /ping
Health check simple.
```bash
curl http://localhost:3000/ping
```
Respuesta: `{"message":"pong"}`

### GET /health
Probe de readiness.
```bash
curl http://localhost:3000/health
```
Respuesta: `{"status":"ok","service":"go-payment-api"}`

### POST /payments
Crea un pago simulado.

**Request:**
```json
{
  "amount": 50000,
  "currency": "COP",
  "method": "card"
}
```

**Validaciones:**
- `amount` > 0
- `currency` obligatorio (COP, USD, MXN, BRL, CLP, PEN, ARS)
- `method` obligatorio (card, transfer, pix, cash, nequi, daviplata)

**Ejemplo:**
```bash
curl -X POST http://localhost:3000/payments \
  -H "Content-Type: application/json" \
  -d '{"amount":50000,"currency":"COP","method":"card"}'
```

**Respuesta 201:**
```json
{
  "payment_id": "pay_a1b2c3d4",
  "status": "approved",
  "amount": 50000,
  "currency": "COP",
  "method": "card",
  "created_at": "2025-02-15T14:30:00Z"
}
```




