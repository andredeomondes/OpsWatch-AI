FROM node:24-bookworm-slim AS frontend
WORKDIR /src
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml .npmrc ./
COPY artifacts/opswatch-ai/package.json ./artifacts/opswatch-ai/
COPY lib/api-client-react/package.json ./lib/api-client-react/
RUN npm install --global pnpm@10.34.9 && pnpm --filter @workspace/opswatch-ai... install --frozen-lockfile
COPY tsconfig.base.json ./
COPY lib/api-client-react ./lib/api-client-react
COPY artifacts/opswatch-ai ./artifacts/opswatch-ai
RUN pnpm --filter @workspace/opswatch-ai run typecheck && \
    PORT=5173 BASE_PATH=/ pnpm --filter @workspace/opswatch-ai run build

FROM golang:1.26.11-alpine AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/cmd ./cmd
COPY backend/internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/opswatch ./cmd/opswatch

FROM alpine:3.23
COPY --from=build /out/opswatch /usr/local/bin/opswatch
COPY --from=frontend /src/artifacts/opswatch-ai/dist/public /app/frontend
ENV OPSWATCH_STATIC_DIR=/app/frontend
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/opswatch"]
