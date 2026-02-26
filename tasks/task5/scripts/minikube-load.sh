#!/bin/sh
# Тестовый режим: установка Minikube, сборка образов, загрузка в Minikube.
# Использует переменные: IMAGE_BOOKING_SERVICE, IMAGE_BOOKING_TEST, IMAGE_TAG.
set -e
apk add --no-cache curl
curl -sSLf https://storage.googleapis.com/minikube/releases/latest/minikube-linux-amd64 -o /tmp/minikube
chmod +x /tmp/minikube && mv /tmp/minikube /usr/local/bin/
docker build -f booking-service/Dockerfile -t "${IMAGE_BOOKING_SERVICE}:${IMAGE_TAG}" .
docker build -f booking-test/Dockerfile -t "${IMAGE_BOOKING_TEST}:${IMAGE_TAG}" .
minikube start --driver=docker 2>/dev/null || true
minikube image load "${IMAGE_BOOKING_SERVICE}:${IMAGE_TAG}"
minikube image load "${IMAGE_BOOKING_TEST}:${IMAGE_TAG}"
