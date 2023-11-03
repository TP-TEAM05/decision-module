FROM golang:1.21.23-bullseye
 
WORKDIR /app
COPY . .
 
RUN go mod download

RUN go build -o /godocker
 
EXPOSE 8080
 
CMD [ “/godocker” ]