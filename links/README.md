# The links app

The finished example app from the [Introduction to Laravel Go](../README.md) eBook: a small link-sharing site built with Laravel Go v0.3.0. Users register, post links and vote on them. A queued job fetches each page's title, and a weekly email lists the top links.

The book builds this app step by step, so read it there first. This folder is the state at the end of the Going Further chapter.

## Run it

You need Go 1.27 or later, Node.js LTS, the `laravel` CLI and Docker. See the Your First App chapter for the install steps.

```bash
docker run -d --name links-db -e POSTGRES_PASSWORD=secret -p 5432:5432 -v links-db:/var/lib/postgresql postgres:19
docker run -d --name links-mail -p 1025:1025 -p 8025:8025 axllent/mailpit:v1.34.1
cp .env.example .env
laravel key:generate
```

Set `DATABASE_URL=postgres://postgres:secret@127.0.0.1:5432/links` in `.env`, then:

```bash
npm install
laravel migrate:fresh --seed
laravel dev
```

Open http://127.0.0.1:8000 and log in as `alex@example.com` with the password `password`. Mail goes to Mailpit at http://127.0.0.1:8025. Run the tests with `go test ./...`.

The Deployment chapter covers the `Dockerfile` and `compose.yaml`.
