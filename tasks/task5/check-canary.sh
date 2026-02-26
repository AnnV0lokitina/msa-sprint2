#!/bin/bash
#
# Проверка канареечного релиза (VirtualService 90% v1 / 10% v2).
# Запросы выполняются из пода booking-test (в mesh), чтобы применялся VirtualService.
#
set -e

TOTAL="${1:-300}"
NAMESPACE="${KUBECTL_NS:-default}"

echo "▶️ Проверка канареечного релиза (ожидается ~90% v1, ~10% v2), запросов: $TOTAL..."
echo "   Запросы из пода booking-test (namespace=$NAMESPACE)"
echo ""

# Считаем v1/v2 внутри пода, выводим одну строку v1=N v2=M
out=$(kubectl exec -n "$NAMESPACE" deploy/booking-test -- sh -c "
  v1=0; v2=0
  for i in \$(seq 1 $TOTAL); do
    r=\$(curl -s http://booking-service/version 2>/dev/null | tr -d '\\\\n\\\\r')
    [ \"\$r\" = 'v1' ] && v1=\$((v1+1))
    [ \"\$r\" = 'v2' ] && v2=\$((v2+1))
  done
  echo \"v1=\$v1 v2=\$v2\"
" 2>/dev/null) || { echo "Ошибка: не удалось выполнить запросы из booking-test. Проверьте: kubectl get pods -n $NAMESPACE -l app=booking-test"; exit 1; }

v1=${out#*v1=}; v1=${v1%% *}
v2=${out#*v2=}; v2=${v2%% *}
v1=${v1:-0}
v2=${v2:-0}

echo "   v1: $v1 ($(( v1 * 100 / TOTAL ))%)"
echo "   v2: $v2 ($(( v2 * 100 / TOTAL ))%)"
echo ""

if [[ "$v1" -ge $(( TOTAL * 75 / 100 )) ]] && [[ "$v2" -le $(( TOTAL * 25 / 100 )) ]]; then
  echo "✅ Канарейка в порядке (трафик разделён между v1 и v2)"
  if [[ "$v2" -eq 0 ]] && [[ "$TOTAL" -ge 50 ]]; then
    echo "   Подсказка: 0% v2 при 90/10 — проверьте, что поды v2 есть и Ready: kubectl get pods -n $NAMESPACE -l app=booking-service"
  fi
else
  echo "⚠️ Соотношение не 90/10: проверьте VirtualService и поды booking-service"
  exit 1
fi
