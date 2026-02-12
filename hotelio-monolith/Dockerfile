FROM eclipse-temurin:17-jdk AS build
WORKDIR /app

# Копируем файлы сборки и исходники
COPY gradlew .
COPY gradle gradle
COPY build.gradle .
COPY settings.gradle .
COPY libs libs
COPY src src

# Делаем gradlew исполняемым и собираем приложение (без тестов для ускорения)
RUN chmod +x gradlew && ./gradlew bootJar --no-daemon -x test

# Финальный образ для запуска
FROM eclipse-temurin:17-jre-alpine
WORKDIR /app

COPY --from=build /app/build/libs/*.jar app.jar

EXPOSE 8080
ENTRYPOINT ["java", "-jar", "app.jar"]
