FROM golang:1.23-alpine AS backend-builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/api

FROM node:20-alpine AS frontend-builder

WORKDIR /app

COPY frontend/package*.json frontend/package-lock.json ./
RUN npm ci

COPY frontend/ ./
RUN npm run build

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=backend-builder /app/server .
COPY --from=frontend-builder /app/dist ./frontend/dist

EXPOSE 8080

ENV PORT=8080
ENV FRONTEND_DIR=./frontend/dist

CMD ["./server"]
