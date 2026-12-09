# Your First App

In this chapter you install the tools, create the Links app, connect it to PostgreSQL and see it run in your browser. Every later chapter builds on the app you create here.

This book uses Laravel Go v0.3.0 and the `laravel` CLI 0.5.2. Releases before 1.0 may change APIs and configuration, so if a command prints something different on a newer version, check the [installation guide](https://laravel.com/go/docs/installation) for that version.

## Install Go

You need Go 1.27 or later. On macOS and Windows, download the installer from [go.dev/dl](https://go.dev/dl/) and run it. On Linux, download the archive and unpack it into `/usr/local`:

```bash
curl -fsSLO https://go.dev/dl/go1.27.5.linux-amd64.tar.gz
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.27.5.linux-amd64.tar.gz
```

Then add `export PATH=$PATH:/usr/local/go/bin` to your `~/.bashrc` or `~/.profile`, and open a new terminal. Use the `arm64` archive on an ARM machine. Check the version:

```bash
go version
```

```text
go version go1.27.5 linux/arm64
```

The last part shows your system, so on a Mac you see something like `darwin/arm64`.

## Install Node.js

The app's frontend uses React and Vite, which run on Node.js. Install the LTS release from [nodejs.org](https://nodejs.org/en/download). The download page also shows commands for version managers such as nvm, if you prefer one. Check the version:

```bash
node -v
```

```text
v26.15.0
```

You also need Git, which most machines already have, and Docker for the database. If you do not have Docker yet, follow [Get Docker](https://docs.docker.com/get-started/get-docker/).

## Install the laravel CLI

The `laravel` command creates new apps and runs your app's commands, the way `php artisan` does in Laravel PHP. On macOS and Linux, install it with:

```bash
curl -fsSL https://laravel.com/install.sh | sh
```

```text
Installed Laravel CLI 0.5.2 to `~/.laravel/bin`
Restart your shell or run `source ~/.config/laravel-cli/env.sh`
```

On Windows, run this in PowerShell instead:

```bash
powershell -ExecutionPolicy Bypass -c "irm https://laravel.com/install.ps1 | iex"
```

The installer adds `~/.laravel/bin` to your `PATH` in your shell profile files, so open a new terminal and check the version:

```bash
laravel --version
```

```text
Laravel CLI 0.5.2
```

On a minimal Linux system, such as a small server or a container, the installer can fail while it unpacks the download:

```text
tar (child): xz: Cannot exec: No such file or directory
```

The CLI ships as a `.tar.xz` archive, and `tar` needs the `xz` program to open it. Install it (`sudo apt install xz-utils` on Debian and Ubuntu, `sudo dnf install xz` on Fedora) and run the installer again.

### When another laravel command answers

Laravel Herd and the older Composer installer (`laravel/installer`) also install a command named `laravel`. If `laravel --version` prints something that does not start with `Laravel CLI`, another directory comes before `~/.laravel/bin` in your `PATH`. List every `laravel` your shell can find:

```bash
which -a laravel
```

```text
/root/.laravel/bin/laravel
```

You want the one in `.laravel/bin` first. Move the `PATH` line the installer added to `~/.zshrc` or `~/.bashrc` below the Herd or Composer lines, then open a new terminal. If you no longer use the Composer installer, remove it with `composer global remove laravel/installer`. On Windows, use `Get-Command laravel -All` and move `%USERPROFILE%\.laravel\bin` up in your user `Path` variable.

## Start PostgreSQL in Docker

A new Laravel Go app uses PostgreSQL by default. Run PostgreSQL 19 in a container named `links-db`:

```bash
docker run -d --name links-db -e POSTGRES_PASSWORD=secret -p 5432:5432 -v links-db:/var/lib/postgresql postgres:19
```

```text
9adccf7f91a7991131dc50a90fd858b9f20bc8b48b372ae0d3b6f5c614ed2798
```

`-d` runs the container in the background, `-e` sets the password for the `postgres` user, `-p` makes port 5432 reachable from your machine, and `-v` keeps the data in a Docker volume, so it survives when you remove the container. The first run also downloads the image. Docker prints the new container's ID. Check that the server accepts connections:

```bash
docker exec links-db pg_isready
```

```text
/var/run/postgresql:5432 - accepting connections
```

If `docker run` says the port is already in use, another PostgreSQL server (from Herd, DBngin, Postgres.app or a system package) is running on port 5432. Stop it, or use `-p 5433:5432` and port `5433` in the database URL below. After a restart of your computer, start the container again with `docker start links-db`.

## Create the app

Go to the folder where you keep your projects and create the app:

```bash
laravel new links --go
cd links
```

```text
Starter app downloaded  2.54s
npm dependencies installed  2.66s
Application compiled  14.10s
Application ready

You can start your local development using:

1. cd links
2. laravel migrate
3. laravel dev
...
```

Without `--go`, `laravel new` asks whether you want PHP, Rust or Go. It downloaded the starter app into the `links` folder, created `.env` from `.env.example` with a fresh `APP_KEY`, ran `npm install` and compiled the app once into a file named `app`, so your first command starts quickly. The folder name is `links`, but the Go module is always `app`, so your own packages import as `app/models`, `app/handlers/links` and so on.

The new folder is not a Git repository yet. Run `git init` in it if you want version control. The included `.gitignore` already leaves out `.env`, `node_modules` and the `app` binary. Keep it that way: `.env` holds your secrets.

You also find `AGENTS.md`, `CLAUDE.md` and a `.agents` folder in the app. They hold instructions for AI coding tools, and the Project Structure and Configuration chapter explains them.

## Point the app at the database

Open `.env` in the `links` folder. The starter's `DATABASE_URL` points at a database named `laravel` with no password. Change it to use your container's password and a database named `links`:

```env
DATABASE_URL=postgres://postgres:secret@127.0.0.1:5432/links
```

The URL has the parts you know from the `DB_*` variables in Laravel PHP: the driver (`postgres`), the user and password, the host and port, and the database name, all in one line.

## Run the migrations

The starter app has migrations for its tables: users, sessions, cache and queue jobs. Run them from the `links` folder:

```bash
laravel migrate
```

The `links` database does not exist yet, so `migrate` asks before it creates it. Press Enter to accept `Yes`:

```text
▲ Database `links` doesn't exist on connection `default`.
› Would you like to create it?
  Yes
◆ Database `links` created.
◇ Migrating `0001_01_01_000000_create_users_table`...
◇ Migrating `0001_01_01_000001_create_cache_table`...
◇ Migrating `0001_01_01_000002_create_jobs_table`...
◆ 3 migrations ran.
```

The `laravel` CLI compiles your app before it runs the command and only shows compiler output when the build fails. A script or CI job has no terminal to answer the question, so there `laravel migrate` stops with ``database `links` doesn't exist on connection `default`; use `--force` to create it``. Pass `--force` to create the database without asking.

Run `laravel migrate` again and it answers `No pending migrations found.` If `laravel migrate` fails with `dial tcp 127.0.0.1:5432: connect: connection refused`, the database container is not running. Start it with `docker start links-db`.

## Start the development server

Start the app:

```bash
laravel dev
```

```text
...
[vite]   VITE+ v1.8.0  ready in 137 ms
[vite]
[vite]   ➜  Local:   http://localhost:5173/
...
[queue] [warning] build.bin is deprecated; set build.entrypoint instead
[server] [warning] build.bin is deprecated; set build.entrypoint instead
[queue] Processing jobs from `database:default`. Press Ctrl+C to stop.
[server] Server running at `http://127.0.0.1:8000`. Press Ctrl+C to stop.
```

`laravel dev` runs three processes side by side, and each line starts with the name of the one that printed it:

- `[server]` builds and runs your app on port 8000, and rebuilds and restarts it when you save a `.go` file, `go.mod`, `go.sum` or `.env`.
- `[queue]` runs a queue worker, so queued jobs run while you develop.
- `[vite]` serves the CSS and React code with hot reloading.

The server and the queue worker use a file watcher called air. The very first `laravel dev` downloads it, so it can take half a minute to start. The `build.bin is deprecated` warning comes from the starter's air settings and does no harm.

![The laravel dev command starts three processes, the server with your app on port 8000 and the queue worker, which air rebuilds when you save, and Vite with the CSS and React on port 5173, and the browser talks to the server and to Vite](../assets/images/laravel-dev.png)

Open http://127.0.0.1:8000 in your browser. You see the welcome page with a "Let's get started" box, links to the documentation and to Laravel Go, and the version line `Laravel Go v0.3.0`. The terminal logs each request, such as `[server] GET     200  /  18.3ms`.

Open a second terminal and ask for the health route, `/up`:

```bash
curl -i http://127.0.0.1:8000/up
```

```text
HTTP/1.1 200 OK
Content-Length: 212
Content-Type: text/html; charset=utf-8
X-Request-Id: a1d15ad9cc2a4f567e30708ddf7f8b54
Date: Wed, 09 Dec 2026 17:22:19 GMT

<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Application up</title>
...
```

`/up` answers `200` once the app has started. Load balancers and uptime monitors use it, and you use it again in the Deployment chapter. A URL the app does not know, such as `/nope`, returns a 404 page.

Press Ctrl+C in the first terminal to stop all three processes. Run `laravel dev` again whenever you work on the app.

## Set up your editor

Any editor works, but Go support makes a big difference: completion, jumping to a function's definition and errors as you type. All of this comes from `gopls`, the Go language server. In VS Code, install the Go extension from the [VS Code Go guide](https://code.visualstudio.com/docs/languages/go); it offers to install `gopls` and the other tools it needs. For other editors, install `gopls` yourself:

```bash
go install golang.org/x/tools/gopls@latest
```

Go puts the program in `~/go/bin`, so add that folder to your `PATH` if your editor cannot find it. GoLand from JetBrains has Go support built in. Turn on "format on save" in your editor, so `gofmt` keeps your code in the standard style.

## Summary

- Install Go 1.27 or later, Node.js LTS and the `laravel` CLI with `curl -fsSL https://laravel.com/install.sh | sh`. On minimal Linux, install `xz` first.
- If `laravel --version` does not print `Laravel CLI`, Herd or the Composer installer comes first in your `PATH`.
- PostgreSQL runs in the `links-db` container, and `DATABASE_URL` in `.env` points the app at the `links` database.
- `laravel new links --go` creates the app, `laravel migrate` creates the database and tables, and `laravel dev` runs the server, a queue worker and Vite.
- The app answers on http://127.0.0.1:8000, and `/up` is its health check.

You have a running app, and the next chapter, Project Structure and Configuration, shows what is inside the `links` folder and how the app reads its settings.
