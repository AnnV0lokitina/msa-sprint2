#!/bin/bash
#
# Проверка фича-флага (X-Feature-Enabled: true -> маршрутизация на v2).
# Запрос выполняется из пода booking-test (в mesh), чтобы применялся VirtualService/EnvoyFilter.
#
set -e

NAMESPACE="${KUBECTL_NS:-default}"

echo "▶️ Проверка фича-флага (X-Feature-Enabled: true -> маршрутизация на v2)..."
echo "   Запрос из пода booking-test (namespace=$NAMESPACE)"
echo ""

resp=$(kubectl exec -n "$NAMESPACE" deploy/booking-test -- curl -s -H "X-Feature-Enabled: true" http://booking-service/version 2>/dev/null) || {
  echo "❌ Не удалось выполнить запрос из booking-test. Проверьте: kubectl get pods -n $NAMESPACE -l app=booking-test"
  exit 1
}
resp="${resp//[$'\r\n']}"

if [[ "$resp" == "v2" ]]; then
  echo "✅ С заголовком X-Feature-Enabled: true ответ от v2: $resp"
else
  echo "❌ Ожидался v2, получено: $resp"
  exit 1
fi

resp2=$(kubectl exec -n "$NAMESPACE" deploy/booking-test -- curl -s http://booking-service/version 2>/dev/null)
resp2="${resp2//[$'\r\n']}"
echo "   Без заголовка: $resp2"
