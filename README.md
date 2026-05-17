# Buffalo Template

Minimal AppThrust template for Buffalo.

## Local development

```bash
go run .
```

## Docker

```bash
docker build -t buffalo .
docker run --rm -p 8080:8080 buffalo
```

Health check:

```bash
curl http://localhost:8080/healthz
```
