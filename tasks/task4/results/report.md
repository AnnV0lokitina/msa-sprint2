# Отчёт по заданию Task 4

---

## 1. Docker-образ сервиса

### booking-service
- **Стек:** Node.js 18 (Express), образ `node:18-alpine`.
- **Порт:** 8080 (задаётся через `PORT`, по умолчанию 8080).
- **Эндпоинты:**
  - `GET /ping` → ответ `pong`.
  - `GET /health`, `GET /ready` — для проверок состояния.
  - При `ENABLE_FEATURE_X=true` добавляется `GET /feature` → «Feature X is enabled!».
- **Сборка:** `docker build -f booking-service/Dockerfile .` из каталога task4.
- **HEALTHCHECK** в образе настроен на `http://localhost:8080/health`.

### booking-test
- Отдельный образ для проверки Service Discovery: простой HTTP-сервис с `/ping` и `/check-dns`, который обращается к `http://booking-service/ping` внутри кластера.

---

## 2. Helm-чарт (booking-service)

### Deployment
- Количество реплик, образ (`image.name`, `image.tag`, `image.pullPolicy`), порт контейнера берутся из `values.yaml`.
- **livenessProbe** и **readinessProbe** по пути `/ping` на `targetPort` (8080), с заданными `initialDelaySeconds`, `periodSeconds`, `timeoutSeconds`, `failureThreshold`.
- Переменные окружения: `ENABLE_FEATURE_X` и массив `env[]` из values.
- **resources:** `requests` и `limits` для CPU и памяти задаются в values.

### Service
- Тип **ClusterIP**.
- Порт **80** → **targetPort 8080**.

### Values
- **values.yaml** — базовые значения: `replicaCount`, `image`, `service`, `env`, `resources`, `ENABLE_FEATURE_X`.
- **values-staging.yaml** — staging: 1 реплика, `ENABLE_FEATURE_X: "true"`, `LOG_LEVEL=debug`, `NODE_ENV=development`, умеренные ресурсы.
- **values-prod.yaml** — production: 3 реплики, `ENABLE_FEATURE_X: "false"`, `LOG_LEVEL=info`, `NODE_ENV=production`, увеличенные лимиты (memory/CPU).

Для staging/prod деплой:  
`helm upgrade --install booking-service helm/booking-service -f helm/booking-service/values-staging.yaml` (или `values-prod.yaml`).

---

## 3. CI/CD пайплайн (.gitlab-ci.yml)

Реализованы стадии:

| Стадия   | Описание |
|----------|----------|
| **build** | Сборка образов `booking-service` и `booking-test` через `docker build` (образ `docker:24`, сервис dind). |
| **test**  | Запуск контейнеров, проверка `curl -f http://localhost:8080/ping` для обоих сервисов. |
| **deploy**| При `MINIKUBE_LOAD_ENABLED=true`: скрипт `scripts/minikube-load.sh` (при необходимости старт Minikube, сборка и `minikube image load`). Затем `helm upgrade --install` для `booking-service` и `booking-test`. |
| **tag**   | Создание git-тега с timestamp в формате `release-YYYYMMDD-HHMMSS`. |

- Переменные: `IMAGE_TAG`, `IMAGE_BOOKING_SERVICE`, `IMAGE_BOOKING_TEST`, `TASK4_DIR`, `MINIKUBE_LOAD_ENABLED`.
- Для локального запуска: `gitlab-ci-local build test deploy tag` (из каталога task4). Для использования локального образа в Minikube задаётся `image.pullPolicy: Never` или эквивалент при необходимости.

---

## 4. Service Discovery через DNS

- В кластере сервис доступен по имени **booking-service** (Kubernetes DNS).
- **check-dns.sh** — запускает временный pod с `busybox`, выполняет `wget -qO- http://booking-service/ping` и выводит результат; ожидаемый вывод содержит «pong» и «✅ Success».
- Дополнительная проверка: сервис **booking-test** с эндпоинтом `/check-dns` вызывает `http://booking-service/ping` из пода, что подтверждает работу DNS внутри кластера.

---

## 5. Вспомогательные скрипты и проверки

- **check-status.sh** — вывод списка подов и сервиса `booking-service`, списка Helm-релизов, подсказка по `kubectl port-forward` и опциональная проверка `curl http://localhost:8080/ping`.
- **scripts/minikube-load.sh** — установка Minikube (если нужно), сборка образов и загрузка их в Minikube через `minikube image load` (для локального/CI теста).

---

## Итог

Выполнены все пункты задания:
1. Docker-образ(ы) с портом 8080, `/ping` → pong и поведением при `ENABLE_FEATURE_X=true`.
2. Helm-чарт с Deployment (пробы по `/ping`), Service ClusterIP 80→8080, values и отдельные values для staging и prod.
3. CI/CD: стадии build, test, deploy, tag с поддержкой gitlab-ci-local и загрузкой образов в Minikube.
4. Проверка Service Discovery через DNS (check-dns.sh и сервис booking-test).
