# Financial Platform Backend

Backend inicial da plataforma financeira simulada, gerado a partir do Gini.

## Executar localmente

```powershell
Copy-Item .env.example .env
go run .
```

O servidor fica disponível em `http://localhost:8080`.

## Executar com Docker Compose

```powershell
docker compose up --build
```

## Endpoints iniciais

- `GET /healthz` — verifica se o servidor está saudável.
- `GET /api/v1` — informa a disponibilidade da API.

## Verificações

```powershell
gofmt -w *.go
go test ./...
go build ./...
```
