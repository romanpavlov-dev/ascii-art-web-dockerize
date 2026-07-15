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

#This is actual go build
#CGO_ENABLED=0 - disables cgo, forcing a fully static binary ?
#GOOS=linux - cross- compiles on the linux ?
#-o /app/ascii-art-web - names/pleaces the output binary ?
#. - building the package in the current directory ?

# ---- Final stage ----
FROM alpine:3.20

#starts absolutely new stage from scratch 

LABEL org.opencontainers.image.title="ascii-art-web" \
      org.opencontainers.image.description="Go web server that renders ASCII art banners" \
      org.opencontainers.image.authors="rpavlov" \
      org.opencontainers.image.source="https://01.tomorrow-school.ai/git/rpavlov/ascii-art-web-dockerize" \
      org.opencontainers.image.licenses="MIT"

#Image's METADATA - just the doucmentation of image 

RUN addgroup -S app && adduser -S app -G app

# 2 commands chained in there. "addgroup -S app" creates a new group named "app", whereas "adduser" creates a new user and links it to the app group

WORKDIR /app

#Setting the working directory of the image

COPY --from=builder /app/ascii-art-web ./ascii-art-web
#Pulling only compiled binary out of the builder 
COPY --from=builder /app/frontend ./frontend
#copies the frontend folder from the builder stage
COPY --from=builder /app/standard.txt /app/shadow.txt /app/thinkertoy.txt ./
#copying the ascii fonts from builder

USER app

#Switches the active user for all remaining instructions and for the container at runtime from root to the app

EXPOSE 8080

#States that container listens on port 8080

ENTRYPOINT ["./ascii-art-web"]

#command to execute instructions 
