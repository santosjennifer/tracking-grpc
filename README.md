# Tracking (gRPC em Go)

Este projeto é um **exemplo simples de gRPC em Go**, usando **client streaming** para envio de eventos de tracking.

Estrutura do projeto:

```
tracking-grpc/
├── go.mod
├── proto/
│   └── event.proto
├── server/
│   └── main.go
└── client/
    └── main.go
```

---

## 1️⃣ Pré-requisitos

* Go **1.25**
* `protoc` (Protocol Buffers compiler)
* Plugins Go para protobuf e gRPC

---

## 2️⃣ Instalar o `protoc`

### Windows (Chocolatey – recomendado)

```powershell
choco install protoc
```

## 3️⃣ Instalar plugins Go do protobuf

```powershell
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

⚠️ Garanta que o diretório abaixo esteja no **PATH**:

```
C:\Users\SEU_USUARIO\go\bin
```

Verifique:

```powershell
protoc-gen-go --version
protoc-gen-go-grpc --version
```

---

## 4️⃣ Definir o contrato gRPC (`proto/event.proto`)

O arquivo `.proto` define o **contrato** entre client e server.

Após qualquer mudança nele, é obrigatório **regenerar o código**.

---

## 5️⃣ Gerar código Go a partir do `.proto`

Na raiz do projeto:

```powershell
protoc --go_out=. --go-grpc_out=. proto/event.proto
```

Isso vai gerar:

```
proto/gen/event.pb.go
proto/gen/event_grpc.pb.go
```

Esses arquivos **não devem ser editados manualmente**.

---

## 6️⃣ Rodar o servidor gRPC

No terminal:

```powershell
go run server/main.go
```

Saída esperada:

```
gRPC server running on port 50051
```

O servidor fica aguardando conexões.

---

## 7️⃣ Rodar o client gRPC

Em outro terminal:

```powershell
go run client/main.go
```

O client:

* abre conexão gRPC
* envia vários eventos via stream
* fecha o stream
* recebe a resposta final

---

