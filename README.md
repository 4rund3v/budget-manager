# Budget Manager

Household budget and expense tracking, self-hosted on k3s. Go, PostgreSQL, React and Envoy.

Open [docs/index.html](docs/index.html) in a browser for the design, a team walkthrough and
[installation](docs/deployment.html).

## Development

Needs Go 1.26, Node 24 and Docker.

    (cd web && npm ci)
    GOBIN=$PWD/bin go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
    make check       # lint and test everything
    make web-build   # build the web app into web/dist

`make generate` rebuilds the database models after a migration changes. It also needs:

    GOBIN=$PWD/bin go install github.com/aarondl/sqlboiler/v4@v4.19.7
    GOBIN=$PWD/bin go install github.com/aarondl/sqlboiler/v4/drivers/sqlboiler-psql@v4.19.7
