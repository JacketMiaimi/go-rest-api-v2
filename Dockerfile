FROM golang:1.24

# Рабочая директория внутри контейнера
WORKDIR /app

# Копируем go.mod и go.sum сначала (для кэширования зависимостей)
COPY go.mod go.sum ./
RUN go mod download


# Копируем остальные исходные файлы
COPY . .

COPY config/ ./config/

# Сборка бинарника из cmd/
RUN go build -v -o main ./cmd

# Открываем порт
EXPOSE 8080

# Запуск бинарника
CMD ["./main"]
