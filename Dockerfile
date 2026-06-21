# syntax=docker/dockerfile:1.4

# Build stage
FROM public.ecr.aws/docker/library/golang:1.25 AS builder

WORKDIR /app

ENV GOPRIVATE=github.com/***
ENV GONOSUMDB=github.com/***

COPY go.mod go.sum ./

RUN git config --global url."git@github.com:".insteadOf "https://github.com/"

RUN --mount=type=ssh mkdir -p /root/.ssh && \
    ssh-keyscan github.com >> /root/.ssh/known_hosts && \
    go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o kroger-backend .

# Runtime stage
FROM public.ecr.aws/docker/library/alpine:latest

WORKDIR /app

RUN apk --no-cache add ca-certificates

COPY --from=builder /app/kroger-backend .

CMD ["./kroger-backend"]