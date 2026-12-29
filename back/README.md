# Financial Platform Backend

Backend inicial da plataforma financeira simulada, gerado a partir do Gini.

## Executar localmente

```powershell
Copy-Item .env.example .env
go run .
```

O servidor fica disponível em `http://localhost:8080`.

Para habilitar o PostgreSQL, defina `DATABASE_URL` no `.env`. Sem essa variável,
o servidor inicia normalmente, mas o endpoint de transferências informa que o
repositório não está disponível.

## Executar com Docker Compose

```powershell
docker compose up --build
```

## Endpoints iniciais

- `GET /healthz` — verifica se o servidor está saudável.
- `GET /api/v1` — informa a disponibilidade da API.
- `POST /api/v1/transfers` — solicita uma transferência entre carteiras.

Exemplo de payload:

```json
{
  "id": "transfer-001",
  "source_wallet_id": "wallet-source",
  "target_wallet_id": "wallet-target",
  "amount_cents": 1500,
  "currency": "BRL-SIM",
  "idempotency_key": "transfer-001-request"
}
```

## Verificações

```powershell
gofmt -w *.go
go test ./...
go build ./...
```
