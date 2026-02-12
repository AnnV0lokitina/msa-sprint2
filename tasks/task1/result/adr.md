### <a name="_b7urdng99y53"></a>**Название задачи:** Миграция на микросервисную архитектуру
### <a name="_hjk0fkfyohdk"></a>**Автор:**
### <a name="_uanumrh8zrui"></a>**Дата:**

### <a name="_qmphm5d6rvi3"></a>**Существующая архитектура**

```puml
@startuml
!includeurl https://raw.githubusercontent.com/plantuml-stdlib/C4-PlantUML/master/C4_Component.puml

LAYOUT_WITH_LEGEND()

System_Boundary(hotelio, "Hotelio Monolith") {

  Container(monolith, "Monolith Application", "Spring Boot", "Legacy app exposing REST endpoints for hotel booking") {

    ' Controllers
    Component(bookingController, "BookingController", "Spring MVC", "/api/bookings")
    Component(hotelController, "HotelController", "Spring MVC", "/api/hotels")
    Component(promoController, "PromoCodeController", "Spring MVC", "/api/promos")
    Component(reviewController, "ReviewController", "Spring MVC", "/api/reviews")
    Component(userController, "UserController", "Spring MVC", "/api/users")

    ' Services
    Component(bookingService, "BookingService", "Java Service", "Validates and creates bookings")
    Component(hotelService, "HotelService", "Java Service", "Retrieves hotel details")
    Component(userService, "UserService", "Java Service", "Validates user status and blacklist")
    Component(promoService, "PromoCodeService", "Java Service", "Applies discounts and rules")
    Component(reviewService, "ReviewService", "Java Service", "Manages hotel reviews")

    ' DB
    ComponentDb(postgres, "Monolith DB", "PostgreSQL", "Stores users, hotels, bookings, reviews, promos")

    ' Controller-Service relations
    Rel(bookingController, bookingService, "Uses")
    Rel(hotelController, hotelService, "Uses")
    Rel(promoController, promoService, "Uses")
    Rel(reviewController, reviewService, "Uses")
    Rel(userController, userService, "Uses")

    ' Service-Service and Service-DB
    Rel(bookingService, hotelService, "Calls")
    Rel(bookingService, userService, "Calls")
    Rel(bookingService, promoService, "Calls")
    Rel(bookingService, reviewService, "Calls")

    Rel(bookingService, postgres, "Reads/Writes")
    Rel(userService, postgres, "Reads")
    Rel(hotelService, postgres, "Reads")
    Rel(promoService, postgres, "Reads")
    Rel(reviewService, postgres, "Reads/Writes")
  }
}

Person(user, "User", "Interacts with frontend")
Rel(user, bookingController, "Uses")
Rel(user, hotelController, "Uses")
Rel(user, promoController, "Uses")
Rel(user, reviewController, "Uses")
Rel(user, userController, "Uses")
@enduml
```

### <a name="_3bfxc9a45514"></a>**Назначение модулей**

|**№**|**Действующие лица или системы**|**Use Case**|**Описание**|
| :-: | :- | :- | :- |
| 1 | BookingService | Создание бронирований.| Обрабатывает создание бронирований. Выполняет все проверки: пользователя, отеля, промокода, отзывов. Вычисляет финальную цену, скидку и сохраняет результат. |
| 2 | UserService | Проверка статуса пользователя| Проверяет статус пользователя: активен ли он, не находится ли в чёрном списке. И возвращает его статус. |
| 3 | HotelService | Валидация бронирования. Отображение информации об отелях.| Предоставляет информацию об отелях. Используется для валидации бронирования и отображения информации в интерфейсе. |
| 4 | PromoCodeService | Проверка промокодов | Проверяет промокоды: действительность, применимость к конкретному пользователю. |
| 5 | ReviewService | Проверка отзывов и рейтинга | Отвечает за отзывы и рейтинг отеля. Влияет на возможность бронирования, если у отеля плохая репутация. |

### <a name="_3bfxc9a45514"></a>**Текущие проблемы**

1. **Сложность сопровождения**
   - Любое изменение требует понимания всей кодовой базы.
   - Невозможно менять один модуль, не затрагивая другие.
2. **Низкая масштабируемость**
   - При пиковых нагрузках (например, на бронирование) нельзя масштабировать только нужный компонент.
   - Производительность неравномерна.
3. **Невозможность гибкой разработки**
   - Разные команды не могут работать независимо.
   - Трудно внедрить быстрый CI/CD.
4. **Ограничения на фронтенде**
   - REST API монолита слишком универсален и плохо адаптируется под разные платформы.
   - Нет поддержки BFF.
5. **Сложности с запуском новых фич**
   - Большой риск ошибок из-за плотной связанности.
   - Тестирование требует понимания всех зависимостей.
6. **Единая точка отказа (SPOF)**
   - Падение монолита или БД останавливает весь сервис бронирований.
   - Невозможно изолировать сбой в одном домене (например, промокоды) от остальных.
7. **Риски деплоя и релизов**
   - Один релиз затрагивает всё приложение; откат — целиком.
   - Длительное время сборки и развёртывания из-за размера кодовой базы.
8. **Жёсткая привязка к технологическому стеку**
   - Невозможно применить другой язык/фреймворк для отдельного домена (например, Node для высоконагруженного API).
   - Обновление зависимостей (Spring, БД) затрагивает всю систему.
9. **Данные и консистентность**
   - Одна БД — единая схема миграций; изменения структуры рискованны.
   - Сложно внедрить разные стратегии репликации/шардирования под разные домены.
10. **Нагрузка и узкие места**
    - При пике на бронирование страдают и запросы к отелям, отзывам, пользователям.
    - Невозможно применить разную политику кэширования и rate limiting по доменам.

### <a name="_3bfxc9a45514"></a>**Функциональные требования**


|**№**|**Действующие лица или системы**|**Use Case**|**Описание**|
| :-: | :- | :- | :- |
| 1 | Booking | Создание бронирований.| Обрабатывает создание бронирований. Выполняет все проверки: пользователя, отеля, промокода, отзывов. Вычисляет финальную цену, скидку и сохраняет результат. |
| 2 | Users | Проверка статуса пользователя| Проверяет статус пользователя: активен ли он, не находится ли в чёрном списке. И возвращает его статус. |
| 3 | Hotel | Валидация бронирования. Отображение информации об отелях.| Предоставляет информацию об отелях. Используется для валидации бронирования и отображения информации в интерфейсе. |
| 4 | Promo Codes | Проверка промокодов | Проверяет промокоды: действительность, применимость к конкретному пользователю. |
| 5 | Review | Проверка отзывов и рейтинга | Отвечает за отзывы и рейтинг отеля. Влияет на возможность бронирования, если у отеля плохая репутация. |


### <a name="_u8xz25hbrgql"></a>**Нефункциональные требования**
Опишите здесь нефункциональные требования и архитектурно значимые требования.

|**№**|**Требование**|
| :-: | :- |
| 1 | Полный переход на микросервисную архитектуру. |
| 2 | Межсервисное взаимодействие (Booking и остальная система) — gRPC. |
| 3 | Service mesh с автоматизированными rollouts. |
| 4 | Масштабируемая Kafka-инфраструктура. |
| 5 | Метрики и трассировка на каждый сервис. |
| 6 | GraphQL для фронтенда; ACL на уровне поля/запроса. |

### <a name="_qmphm5d6rvi3"></a>**Решение**

```puml
@startuml
!includeurl https://raw.githubusercontent.com/plantuml-stdlib/C4-PlantUML/master/C4_Component.puml

LAYOUT_WITH_LEGEND()

System_Boundary(hotelio, "Hotelio Microservices") {

  Container(frontend, "Frontend", "React", "Фронтенд Hotelio")

  Container(mobile, "MobileApp", "Java", "Мобильное приложение Hotelio")

  Container(api_gateway, "Api Gateway (replicated)", "Kong", "Маршрутизация, аутентификация, rate limiting")
  Container(graph_ql, "GraphQL Federation (replicated)", "Apollo Federation", "Единый GraphQL-слой, авторизация")

  Container(observability, "Observability", "Prometheus, Jaeger", "Метрики и распределённая трассировка")
  Container(servicemesh, "Service Mesh", "Istio/Linkerd", "mTLS, управляемые rollouts, resilience")

  Container(booking, "Booking", "Go", "Сервис бронирования, оркестрация валидаций")
  Container(hotel, "Hotel", "Go", "Сервис отеля")
  Container(promo, "Promo Codes", "Go", "Сервис промокода")
  Container(review, "Review", "Go", "Сервис отзыва")
  Container(users_list, "Users", "Go", "Сервис пользователя")
  Container(message_broker, "Message Broker", "Kafka", "События: BookingCreated, доменная событийность")

  ' DB
  'ComponentDb(postgres, "Monolith DB", "PostgreSQL", "Stores users, hotels, bookings, reviews, promos")

  ComponentDb(booking_postgres, "Booking DB", "PostgreSQL", "Хранит бронирования")
  ComponentDb(hotel_postgres, "Hotel DB", "PostgreSQL", "Хранит отели")
  ComponentDb(promo_postgres, "Promo DB", "PostgreSQL", "Хранит промо-коды")
  ComponentDb(review_postgres, "Review DB", "PostgreSQL", "Хранит отзывы")
  ComponentDb(user_postgres, "User DB", "PostgreSQL", "Хранит пользователей")


    Rel(frontend, api_gateway, "GraphQL")
    Rel(mobile, api_gateway, "GraphQL")

    Rel(api_gateway, graph_ql, "GraphQL")

    Rel(graph_ql, servicemesh, "GraphQL subgraphs")
    Rel(servicemesh, booking, "GraphQL")
    Rel(servicemesh, users_list, "GraphQL")
    Rel(servicemesh, hotel, "GraphQL")
    Rel(servicemesh, promo, "GraphQL")
    Rel(servicemesh, review, "GraphQL")

    Rel(booking, booking_postgres, "Reads/Writes")
    Rel(users_list, user_postgres, "Reads/Writes")
    Rel(hotel, hotel_postgres, "Reads/Writes")
    Rel(promo, promo_postgres, "Reads/Writes")
    Rel(review, review_postgres, "Reads/Writes")

    Rel(promo, users_list, "uses")

    Rel(booking, users_list, "uses")
    Rel(booking, hotel, "uses")
    Rel(booking, promo, "uses")
    Rel(booking, review, "uses")

    Rel(booking, message_broker, "publishes BookingCreated")
    Rel(message_broker, hotel, "consumes BookingCreated")
    Rel(message_broker, promo, "consumes BookingCreated")

    Rel(booking, observability, "metrics, traces")
    Rel(hotel, observability, "metrics, traces")
    Rel(promo, observability, "metrics, traces")
    Rel(review, observability, "metrics, traces")
    Rel(users_list, observability, "metrics, traces")
  '}
}

Person(user, "User", "Interacts with frontend")
Rel(user, frontend, "Uses")
Rel(user, mobile, "Uses")
'Rel(user, promoController, "Uses")
'Rel(user, reviewController, "Uses")
'Rel(user, userController, "Uses")
@enduml
```

### <a name="_bjrr7veeh80c"></a>**Альтернативы**

| **Вариант** | **Описание** | **Плюсы** | **Минусы** |
| :--- | :--- | :--- | :--- |
| **A. Полная MSA (выбранное решение)** | Все домены выделены в отдельные сервисы, API Gateway + GraphQL Federation, Kafka, Service Mesh, отдельные БД. | Максимальная масштабируемость, независимые релизы, гибкий стек. | Высокая сложность, операционные затраты, распределённые транзакции и отладка. |
| **B. Strangler Fig + поэтапный переход** | Сначала перед монолитом ставится API Gateway и GraphQL; **первым выносится Booking** (быстро снимает пиковую нагрузку с монолита), затем по одному — Hotel, User, Review, Promo. Booking на первом этапе вызывает монолит для валидаций, затем переключается на новые сервисы. | Быстрое снятие пиковой нагрузки; снижение риска; откат на каждом шаге. | Временная двойная поддержка (монолит + сервисы); Booking сначала зависит от API монолита. |
| **C. Модульный монолит** | Оставить один сервис, но жёстко разделить код на модули (пакеты/библиотеки) с чёткими границами и запретом кросс-зависимостей. Добавить API Gateway + GraphQL перед монолитом. | Меньше изменений в инфраструктуре, проще отладка и транзакции. | Масштабирование по-прежнему только всего приложения; границы зависят от дисциплины команды. |
| **D. Гибрид: только Booking вынесен + кэш** | Вынести только Booking Service, остальное оставить в монолите; в Booking — кэш ответов монолита (user, hotel, promo, review) с TTL. | Быстрое снятие пиковой нагрузки с монолита при минимальном объёме миграции. | Нагрузка с монолита лишь снижается; eventual consistency из-за кэша; монолит остаётся SPOF для остальных доменов. |

**Рекомендация:** для баланса между целями (масштабируемость, GraphQL, независимые команды) оптимальным считается **вариант B (Strangler Fig)** с переходом к целевому состоянию варианта A. Порядок миграции: (1) реализация Booking Service с Kafka и gRPC, (2) GraphQL Federation на Node.js с ACL и миграцией типов, (3) автоматизация развёртывания и тестирования в Kubernetes.

---

**Недостатки, ограничения и риски выбранного решения (полная MSA)**

| **Категория** | **Описание** |
| :--- | :--- |
| **Сложность эксплуатации** | Несколько кластеров/сервисов, мониторинг, деплой, версионирование API и событий Kafka. |
| **Распределённые данные** | Нет единой ACID-транзакции при создании бронирования; нужна стратегия (сага, компенсации или eventual consistency). |
| **Надёжность цепочки** | Создание бронирования зависит от доступности User, Hotel, Promo, Review; нужны retry, circuit breaker, таймауты (частично закрываются Service Mesh). |
| **Консистентность событий** | Kafka и событие BookingCreated требуют идемпотентности потребителей и обработки дублей. |
| **Стоимость** | Больше ресурсов (отдельные БД, брокер, mesh, observability), выше порог входа для новых разработчиков. |


### <a name="_migration_plan"></a>**План миграции (оптимальный путь: Strangler Fig → полная MSA)**

Цель — прийти к целевому состоянию полной MSA с минимальным риском. Порядок миграции: сначала реализация сервиса бронирования с Kafka и gRPC, затем GraphQL Federation, затем автоматизация развёртывания и тестирования в Kubernetes.

| **Фаза** | **Содержание** | **Критерий завершения** |
| :--- | :--- | :--- |
| **1. Миграция сервисов: Booking Service + Kafka** | Реализовать **сервис бронирований (BookingService)** как первый выделенный микросервис. Язык и стек — на выбор команды. Интеграция с остальной системой — **gRPC**. Использовать **Kafka** для событийной модели (например, публикация BookingCreated и потребление событий от других сервисов). Своя БД для бронирований; валидации (user, hotel, promo, review) — через gRPC-вызовы к монолиту или к будущим сервисам. | Booking Service в проде; общение с системой через gRPC; Kafka развёрнута, события бронирований публикуются и потребляются; пиковая нагрузка по бронированиям снимается с монолита. |
| **2. GraphQL Federation** | Реализовать federated-сервисы на **Node.js**. Интегрировать внешние сервисы (в т.ч. Booking Service) в единую GraphQL-схему. Добавить **ACL на уровне GraphQL-поля или запроса**. Выполнить **миграцию типов из схемы монолита** в отдельный микросервис (постепенный перенос типов/полей в subgraph'ы). Реализовать **оптимальную загрузку данных по отелям** (batching, DataLoader, выбор полей). При необходимости ввести **API Gateway** (Kong) перед Federation как единую точку входа. | Единая GraphQL-схема (Federation) в проде; ACL на полях/запросах; типы мигрированы из монолита в микросервисы; загрузка данных по отелям оптимизирована; клиенты заходят через Gateway → GraphQL. |
| **3. Автоматизация развёртывания и тестирования** | Настроить CI/CD и пайплайны тестирования. Развёртывание микросервисов в **Kubernetes** с возможностью масштабирования. Цели: **ускорить доставку фич**, **уменьшить количество ошибок при выкладке**, **упростить масштабирование** (horizontal scaling, ресурсы по сервисам). Включить автоматизированные тесты (unit, integration, e2e по необходимости) в пайплайн. | Фичи доставляются быстрее; выкладки сопровождаются автоматическими тестами; масштабирование в Kubernetes настроено и упрощено. |
| **4. Вынос доменов Hotel, User, Promo, Review** | Реализовать микросервисы **Hotel**, **Users**, **Promo**, **Review**: каждый со своей БД (миграция/репликация данных из монолита), своим subgraph'ом в GraphQL Federation. **Booking Service** переключить с gRPC-вызовов к монолиту на вызовы новых сервисов (user, hotel, promo, review). Подключить потребителей Kafka (Hotel, Promo) к событию BookingCreated. | Все пять доменов (Booking, Hotel, User, Promo, Review) — отдельные микросервисы; Booking оркестрирует валидации через вызовы этих сервисов; монолит больше не участвует в потоке бронирований и отдаёт данные только до полной миграции. |
| **5. Observability и Service Mesh** | Развернуть **Observability**: Prometheus (метрики), Jaeger (распределённая трассировка) для каждого сервиса. Внедрить **Service Mesh** (Istio/Linkerd): маршрутизация запросов от GraphQL Federation к сервисам через mesh, mTLS, управляемые rollouts, политики resilience (retry, circuit breaker, таймауты). | Метрики и трассировка доступны по всем сервисам; межсервисное взаимодействие идёт через Service Mesh; rollouts и отказоустойчивость управляются через mesh. |
| **6. Отключение монолита** | Убедиться, что весь трафик обслуживается микросервисами через API Gateway → GraphQL Federation. Отключить оставшиеся части монолита (если ещё используются для чтения/миграции). Вывести **монолит из эксплуатации**. | Монолит снят с поддержки; архитектура соответствует целевой схеме решения (все сервисы, Gateway, Federation, Kafka, Service Mesh, Observability). |

**Порядок работ:** (1) Booking Service + Kafka + gRPC → (2) GraphQL Federation на Node.js с ACL, миграцией типов, оптимизацией загрузки по отелям, при необходимости API Gateway → (3) автоматизация развёртывания и тестирования в Kubernetes → (4) вынос Hotel, User, Promo, Review и переключение Booking на новые сервисы → (5) Observability и Service Mesh → (6) отключение монолита. После этапа 6 достигнута полная миграция до схемы решения.
