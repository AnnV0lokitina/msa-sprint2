# Образ для booking-service (HTTP сервис с /ping, /version, /health, /ready).
# Контекст сборки: tasks/task5. Собирать из каталога task5: docker build -f booking-service/Dockerfile .

FROM node:18-alpine

RUN apk add --no-cache curl

WORKDIR /app

COPY booking-service/package.json ./
RUN npm install

COPY booking-service/ .

ENV PORT=8080
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD curl -f http://localhost:8080/health || exit 1

CMD ["node", "index.js"]
