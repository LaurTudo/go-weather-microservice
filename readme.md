# Go Weather Microservice

A simple Go project that can be used as a CLI tool, a REST API server, and later as a Docker/Kubernetes service.

## CLI usage

### 1) Get an API key
Create a free account at https://www.weatherapi.com and copy your API key.

### 2) Set the API key
You can use either of these options:

Option A: create a file named `secrets.env` in the project root:

```bash
WEATHER_API_KEY=your_api_key_here
```

Option B: export it directly in your shell:

```bash
export WEATHER_API_KEY="your_api_key_here"
```

The app will automatically load `secrets.env` if it exists.

### 3) Run the CLI
From the project root:

```bash
go run . --city=Prague
```

You can also use the default city:

```bash
go run .
```

### 4) Example output
The CLI prints the current weather and the forecast for the rest of the day.

## Run as server

```bash
go run . --mode=server
```

Then open:

```bash
http://localhost:8080/weather?city=Prague
```

## Docker

### Build the image

```bash
docker build -t go-weather-microservice .
```

### Run the CLI in a container

```bash
docker run --rm -e WEATHER_API_KEY="your_api_key_here" go-weather-microservice --city=Prague
```

### Run the server in a container

```bash
docker run --rm -p 8080:8080 -e WEATHER_API_KEY="your_api_key_here" go-weather-microservice --mode=server
```

Then open:

```bash
http://localhost:8080/weather?city=Prague
```

## Kubernetes

For a local Kubernetes cluster such as `kind`, you can use the manifests from the `deploy/` folder.

### 1) Build the image

```bash
docker build -t go-weather:latest .
```

If you are using `kind`, load it into the cluster:

```bash
kind load docker-image go-weather:latest
```

### 2) Apply the manifests

```bash
kubectl apply -f deploy/secret.yaml
kubectl apply -f deploy/deployment.yaml
kubectl apply -f deploy/service.yaml
```

> The secret manifest already contains a sample value. Replace it with your own real API key before using it in a real environment.

### 3) Check the resources

```bash
kubectl get pods
kubectl get svc
```

### 4) Access the app

Because the service is of type `ClusterIP`, access it locally with port-forwarding:

```bash
kubectl port-forward service/go-weather-service 8080:8080
```

Then open:

```bash
http://localhost:8080/weather?city=Prague
```