# Compilar el binario estático.
FROM golang:1.27.4 AS compilacion
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /servidor .

# Entregar únicamente el binario y el sistema mínimo, como usuario 65532.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=compilacion /servidor /servidor
ENTRYPOINT ["/servidor"]
