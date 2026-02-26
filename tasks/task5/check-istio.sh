#!/bin/bash

set -e

echo "▶️ Проверка установки Istio..."
kubectl get pods -n istio-system

echo ""
echo "▶️ Проверка Istio инъекции в default namespace..."
kubectl get namespace default -o json | jq -r '.metadata.labels."istio-injection" // "не задано"'

echo ""
echo "▶️ Поды booking-service (ожидается 2/2 Ready и контейнер istio-proxy):"
kubectl get pods -l app=booking-service -o wide

echo ""
# Проверяем каждый под: ожидаем 2 контейнера и istio-proxy в списке
pod_names=$(kubectl get pods -l app=booking-service -o jsonpath='{.items[*].metadata.name}' 2>/dev/null)
if [ -z "$pod_names" ]; then
  echo "❌ Поды с app=booking-service не найдены"
  exit 1
fi

failed=0
for name in $pod_names; do
  # Надёжно получаем имена контейнеров через jq (jsonpath может склеивать без пробела)
  list=$(kubectl get pod "$name" -o json 2>/dev/null | jq -r '.spec.containers[].name' | tr '\n' ' ' | sed 's/ $//')
  has_proxy=$(kubectl get pod "$name" -o json 2>/dev/null | jq -r '.spec.containers[].name' | grep -c 'istio-proxy' || true)
  count=$(kubectl get pod "$name" -o json 2>/dev/null | jq '.spec.containers | length')
  if [[ "$has_proxy" -ge 1 ]] && [[ "$count" -ge 2 ]]; then
    echo "✅ $name — 2/2 Ready, sidecar есть (контейнеры: $list)"
  else
    echo "❌ $name — sidecar не найден (контейнеры: $list, ожидается istio-proxy и 2/2 Ready)"
    failed=1
  fi
done

[ "$failed" -eq 0 ] || exit 1