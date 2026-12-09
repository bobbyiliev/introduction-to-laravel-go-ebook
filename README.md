<p align="center"><img src="ebook/en/assets/cover.jpg" height="450" width="auto" alt="Introduction to Laravel Go cover"></p>

<div align="center">
    <p>
        <a name="stars"><img src="https://img.shields.io/github/stars/bobbyiliev/introduction-to-laravel-go-ebook?style=for-the-badge"></a>
        <a name="forks"><img src="https://img.shields.io/github/forks/bobbyiliev/introduction-to-laravel-go-ebook?logoColor=green&style=for-the-badge"></a>
        <a name="contributions"><img src="https://img.shields.io/github/contributors/bobbyiliev/introduction-to-laravel-go-ebook?logoColor=green&style=for-the-badge"></a>
        <a name="license"><img src="https://img.shields.io/github/license/bobbyiliev/introduction-to-laravel-go-ebook?style=for-the-badge"></a>
    </p>
</div>

# Introduction to Laravel Go

A free, open-source eBook that teaches you Laravel Go, the Go edition of the Laravel framework. You will learn how to build a web application with it: routes and handlers, views, validation, a database with migrations and models, user accounts, a React frontend with Inertia, background jobs, email, tests and deployment.

The book is for web developers who know a little Laravel PHP and have never written Go. It teaches the Go you need, then builds one app step by step: [the links app](links), a small link-sharing site with votes, a queued job and a weekly email. Where it helps, it shows the Laravel PHP way next to the Laravel Go way. Every command was run with Laravel Go 0.3, Go 1.27 and PostgreSQL 19, and the output in the book is real.

This is the 2027 edition. It replaces the earlier Laravel Tips and Tricks eBook from this repository, which is still available as the [final Laravel Tips and Tricks release](https://github.com/bobbyiliev/introduction-to-laravel-go-ebook/releases/tag/laravel-tips-and-tricks-final).

**If the book helps you, please give the repository a star.**

## Download

- **PDF**: [light theme](https://github.com/bobbyiliev/introduction-to-laravel-go-ebook/raw/main/ebook/en/export/introduction-to-laravel-go-light.pdf) or [dark theme](https://github.com/bobbyiliev/introduction-to-laravel-go-ebook/raw/main/ebook/en/export/introduction-to-laravel-go-dark.pdf)
- **EPUB** for e-readers: [introduction-to-laravel-go.epub](https://github.com/bobbyiliev/introduction-to-laravel-go-ebook/raw/main/ebook/en/export/introduction-to-laravel-go.epub)
- **Website**: [laravel.bobby.sh](https://laravel.bobby.sh)

Released versions are on the [releases page](https://github.com/bobbyiliev/introduction-to-laravel-go-ebook/releases).

## Chapters

- [About the book](ebook/en/content/000-about-the-book.md)
- [Why Laravel Go](ebook/en/content/001-why-laravel-go.md)
- [Go for Laravel Developers](ebook/en/content/002-go-for-laravel-developers.md)
- [Your First App](ebook/en/content/003-your-first-app.md)
- [Project Structure and Configuration](ebook/en/content/004-project-structure-and-configuration.md)
- [Routing and Handlers](ebook/en/content/005-routing-and-handlers.md)
- [Views and Templates](ebook/en/content/006-views-and-templates.md)
- [Requests and Validation](ebook/en/content/007-requests-and-validation.md)
- [Database, Migrations and Seeding](ebook/en/content/008-database-migrations-and-seeding.md)
- [Models and the Query Builder](ebook/en/content/009-models-and-the-query-builder.md)
- [Authentication and Authorization](ebook/en/content/010-authentication-and-authorization.md)
- [Inertia and React](ebook/en/content/011-inertia-and-react.md)
- [Queues and Jobs](ebook/en/content/012-queues-and-jobs.md)
- [Mail and Scheduling](ebook/en/content/013-mail-and-scheduling.md)
- [Testing](ebook/en/content/014-testing.md)
- [Deployment](ebook/en/content/015-deployment.md)
- [Going Further](ebook/en/content/016-going-further.md)
- [Appendix: Laravel PHP to Laravel Go](ebook/en/content/017-laravel-php-to-laravel-go.md)
- [Wrap Up](ebook/en/content/999-wrap-up.md)

## Sponsors

Thank you to the sponsors who support this book.

- **[DevOps Daily](https://devops-daily.com/)**: hands-on DevOps tutorials, interactive simulators, quizzes and exercises, and a weekly newsletter. A good place to learn the Linux, Docker and deployment skills that go with this book.
- **[DigitalOcean](https://m.do.co/c/2a9bba940f39)**: when you are ready to put your app online, you can run it on a DigitalOcean server with this referral link.
- **[DevDojo](https://devdojo.com?ref=bobbyiliev)**: tutorials, courses and a community for web developers, and the team behind Wave, an open-source Laravel SaaS starter kit.

## Build the eBook

The eBook is built with [Ibis Next](https://github.com/Hi-Folks/ibis-next). You need PHP 8.2 or newer and Composer.

```bash
composer global require hi-folks/ibis-next
cd ebook/en
ibis-next pdf          # PDF, light theme
ibis-next pdf dark     # PDF, dark theme
ibis-next epub         # EPUB
```

The files are saved in `ebook/en/export/`.

Every merge to `main` rebuilds the files. A new release is created by running the "Build eBooks" workflow from the Actions tab.

## About the author

My name is Bobby Iliev, and I have been working as a Linux DevOps Engineer since 2014. I am a Linux lover and a supporter of open source, and I believe in sharing knowledge.

Visit my blog at [bobbyiliev.com](https://bobbyiliev.com), follow me on X [@bobbyiliev\_](https://x.com/bobbyiliev_), or [buy me a coffee](https://www.buymeacoffee.com/bobbyiliev).

## Other eBooks

- [101 Linux Commands](https://github.com/bobbyiliev/101-linux-commands)
- [Introduction to Bash Scripting](https://github.com/bobbyiliev/introduction-to-bash-scripting)
- [Introduction to Git and GitHub](https://github.com/bobbyiliev/introduction-to-git-and-github-ebook)
- [Introduction to SQL](https://github.com/bobbyiliev/introduction-to-sql)
- [Introduction to Docker](https://github.com/bobbyiliev/introduction-to-docker-ebook)
- [Introduction to Kubernetes](https://github.com/bobbyiliev/introduction-to-kubernetes-ebook)

## Contributing

Contributions are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) before you open a pull request.

## Star history

[![Star History Chart](https://api.star-history.com/svg?repos=bobbyiliev/introduction-to-laravel-go-ebook&type=date&legend=top-left)](https://www.star-history.com/#bobbyiliev/introduction-to-laravel-go-ebook&type=date&legend=top-left)

## License

[MIT](LICENSE)
