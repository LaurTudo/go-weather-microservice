# Go Weather Microservice

Go weather app with CLI, server, Docker and Kubernetes support.

## CLI

Set your API key in `secrets.env` or export it:

```bash
WEATHER_API_KEY=your_api_key_here
# or
export WEATHER_API_KEY="your_api_key_here"
```

Run:

```bash
go run . --city=Prague
```

## Server

```bash
go run . --mode=server
```

Open:

```bash
http://localhost:8080/weather?city=Prague
```

## Docker

```bash
docker build -t go-weather-microservice .
```

CLI:

```bash
docker run --rm -e WEATHER_API_KEY="your_api_key_here" go-weather-microservice --city=Prague
```

Server:

```bash
docker run --rm -p 8080:8080 -e WEATHER_API_KEY="your_api_key_here" go-weather-microservice --mode=server
```

## Kubernetes

```bash
docker build -t go-weather:latest .
kind load docker-image go-weather:latest  # only for kind
kubectl apply -f deploy/secret.yaml
kubectl apply -f deploy/deployment.yaml
kubectl apply -f deploy/service.yaml
kubectl port-forward service/go-weather-service 8080:8080
```

Open:

```bash
http://localhost:8080/weather?city=Prague
```

## Controller / Operator - work in progress

Controller / operator support is currently in progress.