# Sistema de Testes de Carga em Go

Um sistema CLI robusto para realizar testes de carga em serviços web, desenvolvido em Go com suporte a execução via Docker.

## Funcionalidades

- **Testes de carga concorrentes** com número configurável de goroutines
- **Relatórios detalhados** com estatísticas completas
- **Métricas de tempo** (médio, mínimo, máximo)
- **Taxa de requests por segundo**
- **Distribuição de códigos de status HTTP**
- **Execução via Docker** para fácil deploy
- **Thread-safe** com sincronização adequada

## Como Usar

### Execução Local

```bash
# Compilar a aplicação
go build -o stress-test .

# Executar testes
./stress-test --url=http://google.com --requests=1000 --concurrency=10
```

### Execução via Docker

```bash
# Construir a imagem
docker build -t stress-test .

# Executar testes
docker run stress-test --url=http://google.com --requests=1000 --concurrency=10
```

## Parâmetros

| Parâmetro       | Descrição                      | Obrigatório | Exemplo             |
| --------------- | ------------------------------ | ----------- | ------------------- |
| `--url`         | URL do serviço a ser testado   | ✅          | `http://google.com` |
| `--requests`    | Número total de requests       | ✅          | `1000`              |
| `--concurrency` | Número de chamadas simultâneas | ✅          | `10`                |

## 📊 Exemplo de Saída

```
 Iniciando teste de carga...
 URL: http://google.com
 Total de requests: 1000
 Concorrência: 10
==================================================

============================================================
 RELATÓRIO DE TESTES DE CARGA
============================================================
  Tempo Total de Execução: 2.5s
  Requests por Segundo: 400.00
  Total de Requests: 1000
  Requests com Status 200: 950 (95.0%)
  Requests com Falha: 50

   ESTATÍSTICAS DE TEMPO DE RESPOSTA:
   • Tempo Médio: 25ms
   • Tempo Mínimo: 15ms
   • Tempo Máximo: 150ms

 DISTRIBUIÇÃO DE CÓDIGOS DE STATUS:
    Status 200: 950 requests (95.0%)
    Status 429: 30 requests (3.0%)
    Status 500: 20 requests (2.0%)
============================================================
```

### Componentes Principais

#### `StressTester`

- Gerencia a execução dos testes de carga
- Distribui requests entre goroutines
- Controla concorrência e sincronização

#### `TestResults`

- Armazena resultados de forma thread-safe
- Calcula estatísticas em tempo real
- Gerencia distribuição de códigos de status

#### `Report`

- Gera relatórios formatados
- Calcula métricas de performance
- Exibe estatísticas detalhadas

## Desenvolvimento

### Pré-requisitos

- Go 1.23 ou superior
- Docker (opcional, para containerização)

### Compilação

```bash
# Desenvolvimento
go build -o stress-test .

# Produção (binário estático)
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o stress-test .
```

### Testes

```bash
# Executar testes unitários
go test ./...

# Executar com cobertura
go test -cover ./...
```

## Docker

### Construir Imagem

```bash
docker build -t stress-test .
```

### Executar Container

```bash
# Teste básico
docker run stress-test --url=http://google.com --requests=100 --concurrency=5

# Com volume para logs (opcional)
docker run -v $(pwd)/logs:/app/logs stress-test --url=http://google.com --requests=1000 --concurrency=10
```

## Métricas Coletadas

- **Tempo total de execução**
- **Requests por segundo**
- **Taxa de sucesso (status 200)**
- **Tempo médio de resposta**
- **Tempo mínimo e máximo**
- **Distribuição de códigos de status HTTP**
- **Número de falhas**

## Segurança

- Execução em container com usuário não-root
- Timeout configurado para requests HTTP
- Validação de parâmetros de entrada
- Tratamento adequado de erros
