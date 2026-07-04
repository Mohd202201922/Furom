# golang base image
FROM golang:1.24.2

WORKDIR /app

# windows uses /app
# linux would copy the go.mod3
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 go build -o main .

# expose the port to use
EXPOSE 8080

CMD ["./main"]

# metadata
LABEL version="1.0"
LABEL description="a web app running on port 8080 which is a forum designed to allow multiple users to share thoughts"
LABEL name="forum"

# docker build -t forum-app .
# docker run -p 8080:8080 -v "$(pwd)/database.db:/app/database.db" forum-app