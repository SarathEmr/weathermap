# Weathermap

Go HTTP service backed by PostgreSQL.

## Run

```sh
docker compose -f docker-compose.yml -f docker-compose.dev.yml up --build
```

The app is available at `http://localhost:3000`.

- `GET /` returns the service status.
- `GET /healthz` checks both the app and PostgreSQL connection.

Stop the services with `docker compose down`. Add `-v` if you also want to remove the database volume.

Staging and production run without a local PostgreSQL container:

```sh
docker compose --env-file .env.stg up --build
docker compose --env-file .env.prod up --build
```

To run the app locally against staging RDS:

```sh
docker compose --env-file .env.dev-stg up --build
```
