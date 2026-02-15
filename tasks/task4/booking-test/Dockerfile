# Простой Node.js сервис с командой ping.
# Контекст сборки: tasks/task4. Из каталога task4: docker build -f booking-test/Dockerfile .

FROM node:18-alpine
RUN apk add --no-cache curl

WORKDIR /app

COPY booking-test/package.json ./
RUN npm install

COPY booking-test/ .

ENV PORT=8080
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:8080/ping || exit 1

CMD ["node", "index.js"]
