# Deployment

A Laravel Go app compiles to one binary, so a deploy is short: build the frontend, build the binary, set the production settings, and keep three processes running: the web server, a queue worker and the scheduler. This chapter does it by hand first, then packs the Links app into a small Docker image and runs everything with Docker Compose. You continue with the Links app from the Testing chapter.

## Building the binary

Build the CSS and JavaScript first, because the pages load them from `public/build`. Then build the Go program:

```bash
npm run build
go build -o app .
```

`npm run build` lists the files it wrote to `public/build`, and `go build` prints nothing when it works. The result is one file, `app`, of about 48 MB, with your Go code, migrations and views inside. If your server runs another system than your computer, such as Linux on an x86 server while you work on a Mac, set the target when you build: `GOOS=linux GOARCH=amd64 go build -o app .`. On the server, the binary needs two folders next to it: `public/` with the built assets, and `storage/`, where the app writes files. It does not need Go, Node.js or the source code.

## Running it with production settings

The binary is also the CLI. With no arguments it starts the web server, and with a command name it runs that command, like `laravel` does in development. Production settings come from environment variables, which win over a `.env` file:

```bash
APP_ENV=production APP_DEBUG=false ./app
```

```text
Server running at `http://127.0.0.1:8000`. Press Ctrl+C to stop.
```

A production environment needs at least these values:

```env
APP_ENV=production
APP_DEBUG=false
APP_KEY=base64:...
APP_URL=https://links.example.com
DATABASE_URL=postgres://links:secret@db.internal:5432/links
```

Never set `APP_DEBUG=true` in production: error pages would show your code and messages to visitors. Use a new `APP_KEY`, not the one from your laptop. `./app key:generate --show` prints a fresh key without writing it anywhere. The server listens on `127.0.0.1` by default, which only the same machine can reach. Set `SERVER_HOST=0.0.0.0` when it runs in a container or must accept outside connections.

### The app only answers for APP_URL

In production, Laravel Go answers only requests for the host in `APP_URL` and its subdomains. This stops a forged `Host` header from putting another site's address into links such as password resets. Every other host gets `400 Bad Request`. With `APP_URL=http://localhost:8000`, the server above answers like this:

```bash
curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:8000/links
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8000/links
```

```text
400
200
```

The health check route `/up` answers for every host, so a load balancer that calls the server by IP still sees it as healthy. If you set `APP_URL` to your domain and test with the server's IP address, expect a 400. To serve more hosts, list them in the `TrustHosts` middleware, as the [middleware documentation](https://laravel.com/go/docs/middleware#trusting-hosts) shows.

## Migrations, the worker and the scheduler

Run the migrations as part of every deploy, before the new version serves requests. In production `migrate` asks for confirmation, so a script passes `--force`:

```bash
./app migrate --force
```

The Links app dispatches `FetchTitle` and queues email, so it needs a worker, `./app queue:work`, and the weekly digest needs the scheduler, `./app schedule:run`. `queue:work` runs until you stop it. A worker keeps the code it started with, so restart it on every deploy; `./app queue:restart` asks running workers to finish their job and exit, and your process manager starts them again. `schedule:run` checks the schedule once and exits, so cron runs it every minute, as the Mail and Scheduling chapter showed. In a container, `./app schedule:work` replaces cron.

## A Docker image

Docker packs the binary, the assets and a small Linux system into one image that runs the same on any server. The Dockerfile has three stages: Node.js builds the assets, Go builds the binary, and a small Alpine Linux image receives only the results. Create `Dockerfile` in the project folder:

```dockerfile
# Stage 1: build the CSS and JavaScript with Node.js.
FROM node:26-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# Stage 2: build the Go binary.
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# -s -w leaves out debug symbols, so the binary is about 15 MB smaller.
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o app .

# Stage 3: a small image that only runs the binary.
FROM alpine:3.25
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 1000 links
WORKDIR /app
COPY --from=build /src/app ./app
COPY --from=assets /src/public ./public
COPY --chown=links:links storage ./storage
USER links
ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000
EXPOSE 8000
ENTRYPOINT ["./app"]
```

`CGO_ENABLED=0` builds a binary that needs no C libraries, so it runs on Alpine. `ca-certificates` lets `FetchTitle` open `https://` sites, and `tzdata` holds time zone data. The app runs as the user `links` instead of root, and only `storage/` is writable for it. Because of `ENTRYPOINT ["./app"]`, arguments after the image name become a command: no arguments serves the app, and `migrate --force` runs the migrations. Create `.dockerignore`, so your secrets and local builds stay out of the image:

```text
.git
.env
.env.*
!.env.example
/app
node_modules
public/build
public/hot
bootstrap/ssr
storage/framework/air
storage/framework/air-queue
storage/logs/*.log
```

`public/hot` matters: while `laravel dev` runs, it tells the app to load assets from the Vite dev server. In an image, that file would break every page. Build the image and generate a production key with it:

```bash
docker build -t links:1.0 .
docker image ls links:1.0
docker run --rm links:1.0 key:generate --show
```

```text
IMAGE       ID             DISK USAGE   CONTENT SIZE   EXTRA
links:1.0   fb7fa03bd854       44.3MB             0B
base64:Stf5BhfjZzSc/VQZdImZtd8r3DZnAP3jK/hh0SaprL8=
```

The whole image is 44.3 MB: 34 MB of binary, about 9 MB of Alpine and a few hundred KB of assets. Without `-ldflags="-s -w"` it is 59.7 MB.

## Docker Compose with PostgreSQL

Docker Compose runs several containers from one file. The Links app needs five services: the database, a one-off `migrate` service, the web server, the queue worker and the scheduler. All four app services use the same image and settings, so the file defines them once in an `x-app` block and copies them into each service with `<<: *app`. Create `compose.yaml`:

```yaml
# Settings that the app, migrate, queue and scheduler services share.
x-app: &app
    build: .
    image: links
    restart: unless-stopped
    environment:
        APP_KEY: ${APP_KEY:?Set APP_KEY, for example with ./app key:generate --show}
        APP_URL: http://localhost:8000
        DATABASE_URL: postgres://postgres:secret@db:5432/links
        MAIL_MAILER: log
    depends_on:
        db:
            condition: service_healthy

services:
    db:
        image: postgres:19
        restart: unless-stopped
        environment:
            POSTGRES_PASSWORD: secret
            POSTGRES_DB: links
        volumes:
            - db-data:/var/lib/postgresql
        healthcheck:
            test: ['CMD', 'pg_isready', '-U', 'postgres', '-d', 'links']
            interval: 5s
            retries: 10

    migrate:
        <<: *app
        command: ['migrate', '--force']
        restart: 'no'

    app:
        <<: *app
        ports:
            - '8000:8000'
        depends_on:
            migrate:
                condition: service_completed_successfully

    queue:
        <<: *app
        command: ['queue:work']
        depends_on:
            migrate:
                condition: service_completed_successfully

    scheduler:
        <<: *app
        command: ['schedule:work']
        depends_on:
            migrate:
                condition: service_completed_successfully

volumes:
    db-data:
```

The services wait for each other: `migrate` starts when the database is healthy, and the other three start only after `migrate` has finished without errors. A service's own `depends_on` replaces the shared one, which is why they list `migrate` only. `MAIL_MAILER: log` writes email to the log until you set up `resend` or `ses`. The starter's `npm run check` also formats YAML files, which is why the file uses four spaces and single quotes.

### Keep the development key out

`${APP_KEY:?...}` takes the key from your environment and refuses to start without one. Compose also reads a `.env` file next to `compose.yaml` to fill these values, and your development `.env` is right there. Without care, production silently runs with your laptop's key. Put the production values in their own file instead, `.env.production`, which the starter's `.gitignore` already ignores:

```env
APP_KEY=base64:Stf5BhfjZzSc/VQZdImZtd8r3DZnAP3jK/hh0SaprL8=
```

`COMPOSE_ENV_FILES` tells Compose to read that file instead of `.env`, for every `docker compose` command in this terminal. You can also pass `--env-file .env.production` to each command. Start everything:

```bash
export COMPOSE_ENV_FILES=.env.production
docker compose up -d
docker compose ps -a --format 'table {{.Service}}\t{{.State}}\t{{.Status}}'
```

```text
SERVICE     STATE     STATUS
app         running   Up 8 seconds
db          running   Up 14 seconds (healthy)
migrate     exited    Exited (0) 9 seconds ago
queue       running   Up 8 seconds
scheduler   running   Up 8 seconds
```

`migrate` exited with status 0, which means the migrations ran. The logs show every service:

```bash
docker compose logs app migrate queue scheduler
```

```text
scheduler-1  | Running scheduled tasks every minute. Press Ctrl+C to stop.
app-1        | Server running at `http://[::]:8000`. Press Ctrl+C to stop.
queue-1      | Processing jobs from `database:default`. Press Ctrl+C to stop.
migrate-1    | Migrating `0001_01_01_000000_create_users_table`...
...
migrate-1    | 5 migrations ran.
```

`[::]` means every address, the IPv6 way of writing `0.0.0.0`. Check the health route with `curl -i http://localhost:8000/up`; it answers `HTTP/1.1 200 OK`. Register at http://localhost:8000/register and post `https://go.dev` without a title, and `docker compose logs queue` shows the worker at work: `queue-1  | jobs.FetchTitle  388.1ms`. The production server does not log a line for every request; it logs errors and what your code logs. To ship a new version, run `docker compose up -d --build`. Compose rebuilds the image, runs `migrate` again and restarts the other services. Run any other command in a running service with `docker compose exec app ./app <command>`.

## A plain server with systemd

Without Docker, copy `app`, `public/` and `storage/` to a Linux server, for example a droplet on DigitalOcean, in a folder such as `/srv/links`, and put the production settings in `/srv/links/.env`. systemd, the service manager on most Linux systems, keeps the processes running. Create `/etc/systemd/system/links.service`:

```ini
[Unit]
Description=Links
After=network.target

[Service]
User=links
WorkingDirectory=/srv/links
ExecStart=/srv/links/app
Restart=always

[Install]
WantedBy=multi-user.target
```

Make a second unit, `links-queue.service`, with `ExecStart=/srv/links/app queue:work`, and add the scheduler's cron line for the `links` user. Start both with `sudo systemctl enable --now links links-queue`, and read the logs with `journalctl -u links`. Put a web server such as Caddy or Nginx in front for HTTPS, and tell Laravel to trust it, as the [deployment documentation](https://laravel.com/go/docs/deployment) explains. A deploy is then: upload the new files, run `./app migrate --force`, and `sudo systemctl restart links links-queue`.

## Laravel Cloud

[Laravel Cloud](https://laravel.com/cloud) is Laravel's own hosting platform, and it supports Laravel Go. You connect a Git repository, add `npm ci && npm run build` and `go build -o app .` as build commands and `./app migrate --force` as a deploy command, and Cloud builds and runs the app. It sets the address, the port, the proxies and a separate `APP_KEY` for each environment, and runs the scheduler and queue workers for you. The [Laravel Cloud section](https://laravel.com/go/docs/deployment#deploying-to-laravel-cloud) of the deployment documentation lists the steps.

## Summary

- `npm run build` and `go build -o app .` produce everything a server needs: the binary plus `public/` and `storage/`.
- The binary is the CLI: `./app` serves, `./app migrate --force` migrates, `./app queue:work` and `./app schedule:run` (or `schedule:work`) run the background work.
- Set `APP_ENV=production`, `APP_DEBUG=false`, a new `APP_KEY` and the real `APP_URL`. Other hosts get a 400, while `/up` answers every host.
- A three-stage Dockerfile gives a 44.3 MB image, and Compose runs the database, a one-off `migrate` service, the app, the worker and the scheduler.
- Keep the production key in `.env.production` and set `COMPOSE_ENV_FILES=.env.production`, so Compose does not take the development key from `.env`.

Links is now running in production form, and the next chapter, Going Further, tours the Laravel Go features you have not used yet.
