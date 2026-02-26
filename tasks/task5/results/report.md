# Task5 — сводка выполненной работы

Краткое описание всего, что было сделано в task5: Istio Service Mesh, две версии сервиса, маршрутизация, Retry/Circuit Breaking, фича-флаг, проверочные скрипты и документация.

## 2. Istio Service Mesh для booking-service

- **Helm chart**
  - В `values.yaml` добавлена секция `istio` с флагом `enabled: true`.
  - В шаблонах деплойментов в metadata пода добавлена аннотация `sidecar.istio.io/inject: "true"` при `istio.enabled: true` — в поды внедряется sidecar Envoy.
- **Скрипт** `check-istio.sh` — проверка установки Istio, метки `istio-injection` в namespace `default` и наличия sidecar (2/2 Ready, контейнер `istio-proxy`) у подов с `app=booking-service`.

Отключение Istio для сервиса: в values задать `istio.enabled: false`.

---

## 3. Две версии сервиса booking-service (v1 и v2)

- **Код (booking-service/index.js)**
  - **v1** — основная версия: маршрут `/feature` только при `ENABLE_FEATURE_X=true`.
  - **v2** — новая версия: маршрут `/feature` всегда есть; фича включается через `ENABLE_FEATURE_X` или заголовок **X-Feature-Enabled: true**; иначе 404 с подсказкой.
  - Версия задаётся переменной окружения **SERVICE_VERSION** (v1 / v2).
  - Добавлен эндпоинт **GET /version** — возвращает v1 или v2 (для проверочных скриптов).

---

## 4. Istio-маршрутизация: канареечный деплой и fallback

- **DestinationRule** (`templates/destination-rule.yaml`)
  - Подмножества (subsets) **v1** и **v2** по метке `version`.
  - Позже в него же добавлены Retry и Circuit Breaking (см. п. 5).
- **VirtualService** (`templates/virtual-service.yaml`)
  - **Канареечный релиз:** один HTTP-маршрут с весами 90% на v1 и 10% на v2 (настраиваются в `istio.canary.weightV1` / `weightV2`).
  - **Retry:** при 5xx, reset, connect-failure — до 2 попыток, `perTryTimeout: 2s`.
- **Fallback**
  - Реализован через **outlier detection** в DestinationRule: при нескольких подряд 5xx инстанс исключается из балансировки на заданное время; трафик перераспределяется на здоровые v1 и v2.

Оба ресурса создаются только при `istio.enabled: true`.

---

## 5. Retry и Circuit Breaking (DestinationRule)

- **Connection pool (Circuit Breaking)** в `trafficPolicy` для хоста booking-service:
  - **tcp.maxConnections:** 100
  - **http.http1MaxPendingRequests:** 50
  - **http.http2MaxRequests:** 100
  - **http.maxRequestsPerConnection:** 2
  - **http.maxRetries:** 3 (внутренние retry Envoy к upstream)
- **Outlier detection (Circuit Breaking):**
  - **consecutive5xxErrors:** 2
  - **interval:** 30s, **baseEjectionTime:** 30s
  - **maxEjectionPercent:** 50
- Политика применяется ко всем subsets (v1 и v2).
- В **values** добавлены секции `istio.connectionPool` и обновлена `istio.outlierDetection`; все параметры переопределяемы.

---

## 6. Фича-флаг через EnvoyFilter

- **EnvoyFilter** (`templates/envoy-filter-feature-flag.yaml`)
  - Имя: `<release-name>-feature-flag` (например, `booking-service-feature-flag`).
  - В outbound-конфиге sidecar добавляется маршрут: при заголовке **X-Feature-Enabled: true** запрос направляется в subset **v2**.
  - Патч: `applyTo: HTTP_ROUTE`, `INSERT_BEFORE` первого маршрута к booking-service; match по `prefix: "/"` и `headers: x-feature-enabled: exact_match "true"`; cluster — v2 для сервиса booking-service.
  - **workloadSelector: {}** — действует на все sidecar (любой клиент, обращающийся к booking-service).
  - Включение/выключение: `istio.featureFlagEnvoyFilter.enabled` (по умолчанию true).
- **VirtualService**
  - В начало `http` добавлен маршрут **feature-flag-v2**: при `headers.x-feature-enabled: exact "true"` — 100% трафика в subset v2 (дублирование логики на случай, если EnvoyFilter не применится).

