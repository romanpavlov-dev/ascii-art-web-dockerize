# ---- Build stage ----
FROM golang:1.25-alpine AS builder 

#names the alpine standard image as a "builder"

WORKDIR /app

#sets "/app" as the working directory in this stage

COPY go.mod ./
RUN go mod download

#copying the go.mod and downloading the dependancies

COPY . .

#copying the rest of the project into /app

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/ascii-art-web .

#This is actual go buidl
#CGO_ENABLED=0 - disables cgo, forcing a fully static binary ?
#GOOS=linux - cross- compiles on the linux ?
#-o /app/ascii-art-web - names/pleaces the output binary ?
#. - building the package in the current directory ?

# ---- Final stage ----
FROM alpine:3.20

LABEL org.opencontainers.image.title="ascii-art-web" \
      org.opencontainers.image.description="Go web server that renders ASCII art banners" \
      org.opencontainers.image.authors="rpavlov" \
      org.opencontainers.image.source="https://01.tomorrow-school.ai/git/rpavlov/ascii-art-web-dockerize" \
      org.opencontainers.image.licenses="MIT"

RUN addgroup -S app && adduser -S app -G app

WORKDIR /app

COPY --from=builder /app/ascii-art-web ./ascii-art-web
COPY --from=builder /app/frontend ./frontend
COPY --from=builder /app/standard.txt /app/shadow.txt /app/thinkertoy.txt ./

USER app

EXPOSE 8080

ENTRYPOINT ["./ascii-art-web"]
