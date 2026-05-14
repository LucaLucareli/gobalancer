# GoBalancer

Um balanceador de carga (Load Balancer) robusto e didático escrito em Go, focado em alta disponibilidade, observabilidade e extensibilidade.

## Funcionalidades

### Resiliência
-   **Health Checks**: Verificações periódicas de saúde via TCP para detectar servidores offline.
-   **Circuit Breaker (Disjuntor)**: Proteção em tempo real que remove servidores que falham consecutivamente.
-   **Auto-Retries**: Tentativas automáticas em outros servidores se um request falhar (com suporte a `POST/PUT` via buffer de corpo).

### Gerenciamento de Tráfego
-   **Várias Estratégias**:
    -   **Round Robin**: Distribuição circular simples.
    -   **Least Connections**: Direciona para o servidor com menos conexões ativas.
    -   **IP Hash**: Persistência de sessão baseada no IP do cliente.
-   **Rate Limiting**: Limitação de taxa por IP (Token Bucket) para proteção contra abusos.

### Observabilidade
-   **Logging Middleware**: Logs detalhados com método, URL, status code e latência.
-   **Custom Response Wrapper**: Interceptação de códigos de status para métricas.

### Operação
-   **Graceful Shutdown**: Desligamento seguro que aguarda a finalização de requisições em curso.

## Estrutura do Projeto

```text
.
├── cmd/
│   └── lb-server/          # Entry point do servidor
├── internal/
│   ├── domain/             # Modelos e interfaces (Server, Strategy)
│   ├── proxy/              # Handler, Middlewares, Health Check, Rate Limit
│   └── strategy/           # Implementações das estratégias de balanceamento
└── go.mod
```

## Como Rodar

1.  Clone o repositório.
2.  Inicie seus servidores backend.
3.  Configure as URLs no `cmd/lb-server/main.go`.
4.  Execute:
    ```bash
    go run cmd/lb-server/main.go
    ```

## Testes

O projeto conta com testes unitários para todas as estratégias e componentes lógicos.
```bash
go test ./...
```
