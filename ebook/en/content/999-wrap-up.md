# Wrap Up

You have reached the end of this book. You started with no Go and finished with a working web app. Links has routes and handlers, server-rendered pages and a React page through Inertia, validated forms, a PostgreSQL database with migrations, models and seeders, user accounts with a policy, a queued job that fetches page titles, a weekly digest email on a schedule, a test suite, and a Docker image of about 44 MB that runs it all.

You also learned where Laravel Go feels like Laravel PHP and where it does not: handlers are plain functions, models are structs, errors are values, migrations run forward only, and your whole app builds into one binary.

## Next steps

* **Build something of your own.** Take a small idea, run `laravel new --go`, and add the pieces from this book one at a time. Real projects teach more than any book.
* **Read the documentation.** The [Laravel Go documentation](https://laravel.com/go/docs) covers every feature in this book and many more, such as notifications, caching, file storage, broadcasting and search. The same pages ship with your app's version in the `go.laravel.com` module.
* **Get better at Go.** The [Tour of Go](https://go.dev/tour/) and [Effective Go](https://go.dev/doc/effective_go) are free and short. The better you know Go, the easier Laravel Go code becomes to read and write.
* **Follow the releases.** Laravel Go is still in beta. Read the upgrade notes before you update, and run your tests after each update, as the Going Further chapter shows.
* **Learn to run it in production.** The free [Introduction to Docker](https://github.com/bobbyiliev/introduction-to-docker-ebook) and [Introduction to Kubernetes](https://github.com/bobbyiliev/introduction-to-kubernetes-ebook) eBooks go further with the Docker image you built in the Deployment chapter. [DevOps Daily](https://devops-daily.com/) has hands-on tutorials and exercises on Linux, Docker and CI/CD.

## Contribute

This book is open source. If it helped you, star the project on [GitHub](https://github.com/bobbyiliev/introduction-to-laravel-go-ebook). If you find a mistake, or a command works differently on a newer Laravel Go version, open an issue or a pull request. The finished links app is in the `links` folder of the repository.

If you build something with Laravel Go that you are proud of, share it on X and tag [@bobbyiliev_](https://x.com/bobbyiliev_).

## Other eBooks

* [101 Linux Commands](https://github.com/bobbyiliev/101-linux-commands)
* [Introduction to Git and GitHub](https://github.com/bobbyiliev/introduction-to-git-and-github-ebook)
* [Introduction to Bash Scripting](https://github.com/bobbyiliev/introduction-to-bash-scripting)
* [Introduction to SQL](https://github.com/bobbyiliev/introduction-to-sql)
* [Introduction to Docker](https://github.com/bobbyiliev/introduction-to-docker-ebook)
* [Introduction to Kubernetes](https://github.com/bobbyiliev/introduction-to-kubernetes-ebook)

Thank you for reading, and good luck with your apps.
