#!/bin/bash

set -e

BASE_URL="${BASE_URL:-http://localhost:8080}"

echo "▶️ Проверка fallback-маршрута"
echo ""
echo "   Перед запуском погасите часть подов v1"
# kubectl scale deployment/booking-service-v1 --replicas=0
# kubectl get pods -l app=booking-service
# kubectl port-forward svc/booking-service 8080:80

echo "   Отправка запросов..."
for i in 1 2 3; do
  code=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/ping" 2>/dev/null) || code="000"
  echo "   GET /ping -> HTTP $code"
  if [[ "$code" == "200" ]]; then
    echo "✅ Fallback сработал: трафик ушёл на оставшиеся инстансы"
    exit 0
  fi
done
echo "❌ Запросы не вернули 200."
[[ "$code" == "000" ]] && echo "   Подсказка: нет доступа к $BASE_URL"
exit 1
