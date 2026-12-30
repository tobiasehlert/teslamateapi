# TeslaMateApi

[![GitHub CI](https://img.shields.io/github/actions/workflow/status/tobiasehlert/teslamateapi/build.yml?branch=main&logo=github)](https://github.com/tobiasehlert/teslamateapi/actions/workflows/build.yml)
[![GitHub go.mod version](https://img.shields.io/github/go-mod/go-version/tobiasehlert/teslamateapi?logo=go)](https://github.com/tobiasehlert/teslamateapi/blob/main/go.mod)
[![GitHub release](https://img.shields.io/github/v/release/tobiasehlert/teslamateapi?sort=semver&logo=github)](https://github.com/tobiasehlert/teslamateapi/releases)
[![Docker image size (tag)](https://img.shields.io/docker/image-size/tobiasehlert/teslamateapi/latest?logo=docker)](https://hub.docker.com/r/tobiasehlert/teslamateapi)
[![GitHub license](https://img.shields.io/github/license/tobiasehlert/teslamateapi)](https://github.com/tobiasehlert/teslamateapi/blob/main/LICENSE)
[![Docker pulls](https://img.shields.io/docker/pulls/tobiasehlert/teslamateapi)](https://hub.docker.com/r/tobiasehlert/teslamateapi)

TeslaMateApi is a RESTful API to get data collected by self-hosted data logger **[TeslaMate](https://github.com/teslamate-org/teslamate)** in JSON.

- Written in **[Golang](https://golang.org/)**
- Data is collected from TeslaMate **Postgres** database and local **MQTT** Broker
- Endpoints return data in JSON format
- Send commands to your Tesla through the TeslaMateApi

### Table of Contents

- [How to use](#how-to-use)
  - [Docker-compose](#docker-compose)
  - [Environment variables](#environment-variables)
- [API documentation](#api-documentation)
  - [Available endpoints](#available-endpoints)
  - [Authentication](#authentication)
  - [Commands](#commands)
  - [Charge cost](#charge-cost)
- [Security information](#security-information)
- [Development and testing](#development-and-testing)
- [Credits](#credits)

## Development and testing

Run the test suite with race detection and generate a Go coverage report:

```sh
go test -race -coverprofile=coverage.out -covermode=atomic ./...
go tool -modfile=tools/go.mod gocover-cobertura < coverage.out > coverage.xml
```

GitHub Actions runs the tests for pull requests and pushes to `main`. For Codecov uploads, configure the `CODECOV_TOKEN` repository secret. Fork pull requests run the tests but skip coverage uploads because they do not have the required secrets. The GitHub Code Quality upload job is disabled because the feature is not currently available for this repository.

The CI suite also runs PostgreSQL integration tests against a disposable database initialized with the TeslaMate 4.5.0 migrations. To run them locally, migrate a dedicated test database with the same TeslaMate version, then run:

```sh
TEST_DATABASE_URL='postgres://teslamate:password@localhost:5432/teslamate_test?sslmode=disable' go test -tags=integration -race ./...
```

Use a test database only. The tests create temporary tables based on the migrated schema and roll back their fixtures.

## How to use

You can either use it in a Docker container or go download the code and deploy it yourself on any server.

### Docker-compose

If you run the simple Docker deployment of TeslaMate, then adding this will do the trick. You'll have TeslaMateApi exposed at port 8080 locally then.

```yaml
services:
  teslamateapi:
    image: tobiasehlert/teslamateapi:latest
    restart: always
    depends_on:
      - database
    environment:
      - ENCRYPTION_KEY=MySuperSecretEncryptionKey
      - DATABASE_USER=teslamate
      - DATABASE_PASS=secret
      - DATABASE_NAME=teslamate
      - DATABASE_HOST=database
      - MQTT_HOST=mosquitto
      - TZ=Europe/Berlin
    ports:
      - 8080:8080
```

If you are using TeslaMate Traefik setup in Docker with environment variables file (.env), then you can simply add this section to the `services:` section of the `docker-compose.yml` file:

```yaml
services:
  teslamateapi:
    image: tobiasehlert/teslamateapi:latest
    restart: always
    depends_on:
      - database
    environment:
      - ENCRYPTION_KEY=${TM_ENCRYPTION_KEY}
      - DATABASE_USER=${TM_DB_USER}
      - DATABASE_PASS=${TM_DB_PASS}
      - DATABASE_NAME=${TM_DB_NAME}
      - DATABASE_HOST=database
      - MQTT_HOST=mosquitto
      - TZ=${TM_TZ}
    labels:
      - "traefik.enable=true"
      - "traefik.port=8080"
      - "traefik.http.middlewares.redirect.redirectscheme.scheme=https"
      - "traefik.http.middlewares.teslamateapi-auth.basicauth.realm=teslamateapi"
      - "traefik.http.middlewares.teslamateapi-auth.basicauth.usersfile=/auth/.htpasswd"
      - "traefik.http.routers.teslamateapi-insecure.rule=Host(`${FQDN_TM}`)"
      - "traefik.http.routers.teslamateapi-insecure.middlewares=redirect"
      - "traefik.http.routers.teslamateapi.rule=Host(`${FQDN_TM}`) && (Path(`/api`) || PathPrefix(`/api/`))"
      - "traefik.http.routers.teslamateapi.entrypoints=websecure"
      - "traefik.http.routers.teslamateapi.middlewares=teslamateapi-auth"
      - "traefik.http.routers.teslamateapi.tls.certresolver=tmhttpchallenge"
```

In this case, the TeslaMateApi would be accessible at teslamate.example.com/api/

### Environment variables

Basically the same environment variables for the database, mqqt and timezone need to be set for TeslaMateApi as you have for TeslaMate.

**Required** environment variables (even if there are some default values available)

| Variable           | Type   | Default         |
| ------------------ | ------ | --------------- |
| **DATABASE_USER**  | string | _teslamate_     |
| **DATABASE_PASS**  | string | _secret_        |
| **DATABASE_NAME**  | string | _teslamate_     |
| **DATABASE_HOST**  | string | _database_      |
| **ENCRYPTION_KEY** | string |                 |
| **MQTT_HOST**      | string | _mosquitto_     |
| **TZ**             | string | _Europe/Berlin_ |

**Optional** environment variables

| Variable                      | Type    | Default                       |
| ----------------------------- | ------- | ----------------------------- |
| **TESLAMATE_SSL**             | boolean | _false_                       |
| **TESLAMATE_HOST**            | string  | _teslamate_                   |
| **TESLAMATE_PORT**            | string  | _4000_                        |
| **API_TOKEN**                 | string  |                               |
| **API_TOKEN_HEADER**          | string  | _Authorization_               |
| **API_TOKEN_DISABLE**         | string  | _false_                       |
| **DATABASE_PORT**             | integer | _5432_                        |
| **DATABASE_TIMEOUT**          | integer | _60000_                       |
| **DATABASE_SSL**              | string  | _disable_                     |
| **DATABASE_SSL_CA_CERT_FILE** | string  |                               |
| **DEBUG_MODE**                | boolean | _false_                       |
| **DISABLE_MQTT**              | boolean | _false_                       |
| **ENABLE_CHARGE_COST_EDIT**   | boolean | _false_                       |
| **MQTT_TLS**                  | boolean | _false_                       |
| **MQTT_PORT**                 | integer | _1883 (if TLS is true: 8883)_ |
| **MQTT_USERNAME**             | string  |                               |
| **MQTT_PASSWORD**             | string  |                               |
| **MQTT_NAMESPACE**            | string  |                               |
| **MQTT_CLIENTID**             | string  | _4 char random string_        |
| **TESLA_API_HOST**            | string  | _retrieved by access token_   |

**Commands** environment variables

| Variable                    | Type    | Default           |
| --------------------------- | ------- | ----------------- |
| **ENABLE_COMMANDS**         | boolean | _false_           |
| **COMMANDS_ALL**            | boolean | _false_           |
| **COMMANDS_ALLOWLIST**      | string  | _allow_list.json_ |
| **COMMANDS_LOGGING**        | boolean | _false_           |
| **COMMANDS_WAKE**           | boolean | _false_           |
| **COMMANDS_ALERT**          | boolean | _false_           |
| **COMMANDS_REMOTESTART**    | boolean | _false_           |
| **COMMANDS_HOMELINK**       | boolean | _false_           |
| **COMMANDS_SPEEDLIMIT**     | boolean | _false_           |
| **COMMANDS_VALET**          | boolean | _false_           |
| **COMMANDS_SENTRYMODE**     | boolean | _false_           |
| **COMMANDS_DOORS**          | boolean | _false_           |
| **COMMANDS_TRUNK**          | boolean | _false_           |
| **COMMANDS_WINDOWS**        | boolean | _false_           |
| **COMMANDS_SUNROOF**        | boolean | _false_           |
| **COMMANDS_CHARGING**       | boolean | _false_           |
| **COMMANDS_CLIMATE**        | boolean | _false_           |
| **COMMANDS_MEDIA**          | boolean | _false_           |
| **COMMANDS_SHARING**        | boolean | _false_           |
| **COMMANDS_SOFTWAREUPDATE** | boolean | _false_           |
| **COMMANDS_UNKNOWN**        | boolean | _false_           |

## API documentation

More detailed documentation of every endpoint will come..

### Available endpoints

- GET `/api`
- GET `/api/v1`
- GET `/api/v1/cars`
- GET `/api/v1/cars/:CarID`
- GET `/api/v1/cars/:CarID/battery-health`
- GET `/api/v1/cars/:CarID/charges`
  - Supported parameters:
    - `startDate` (optional, use canonical UTC format in RFC3339)
    - `endDate` (optional, use canonical UTC format in RFC3339)
    - `location` (optional, filter by location name or address)
- GET `/api/v1/cars/:CarID/charges/current`
- GET `/api/v1/cars/:CarID/charges/:ChargeID`
- PUT `/api/v1/cars/:CarID/charges/:ChargeID/cost` (see [Charge cost](#charge-cost))
- GET `/api/v1/cars/:CarID/command`
- POST `/api/v1/cars/:CarID/command/:Command`
- GET `/api/v1/cars/:CarID/drives`
  - Supported parameters:
    - `startDate` (optional, use canonical UTC format in RFC3339)
    - `endDate` (optional, use canonical UTC format in RFC3339)
    - `minDistance` (optional, filter by minimum trip distance, units based on TeslaMate settings)
    - `maxDistance` (optional, filter by maximum trip distance, units based on TeslaMate settings)
    - `location` (optional, filter by start or end location name or address)
- GET `/api/v1/cars/:CarID/drives/:DriveID`
- PUT `/api/v1/cars/:CarID/logging/:Command`
- GET `/api/v1/cars/:CarID/logging`
- GET `/api/v1/cars/:CarID/status`
- GET `/api/v1/cars/:CarID/updates`
- POST `/api/v1/cars/:CarID/wake_up`
- GET `/api/v1/globalsettings`
- GET `/api/healthz`
- GET `/api/ping`
- GET `/api/readyz`

> [!TIP]
> Canonical UTC format in RFC3339, e.g. `2006-01-02T15:04:05Z` or `2006-01-02T15:04:05+07:00`

### Authentication

If you want to use command, logging or charge cost endpoints such as `/api/v1/cars/:CarID/command/:Command`, `/api/v1/cars/:CarID/wake_up`, `/api/v1/cars/:CarID/logging/:Command`, or `/api/v1/cars/:CarID/charges/:ChargeID/cost` you need to add authentication to your request.

You need to specify a token yourself (called **API_TOKEN**) in the environment variables file, to set it. The token has the requirement to be a minimum of 32 characters long.

There are two main options available for authentication:

1. Adding extra header `Authorization: Bearer <token>` to your request. (recommended option)
   - Alternatively set `API_TOKEN_HEADER` to a custom header name (for example `X-API-Token`) and send the raw token in that header: `X-API-Token: <token>` (no "Bearer" prefix).

2. Adding URI parameter `?token=<token>` to the endpoint you try to reach. (not a good option)

\* _Note: If you use the second option and your logs get compromised, your token will be leaked._

### Commands

Commands are not enabled by default.

You need to enable them in your environment variables (with `ENABLE_COMMANDS=true`) and you need to specify which commands you want to use as well.

There are 3 ways of using Commands:

1. Specific groups of commands can be enabled for example `COMMANDS_ALERT=true` will enable the [alert](https://tesla-api.timdorr.com/vehicle/commands/alerts) commands group.

2. If you need a granular set of commands enabled `COMMANDS_ALLOWLIST=/path/to/allow_list.json` can be used to specify a [JSON formatted list of commands](./example/allow_list.json) to enable.

3. The most coarse option `COMMANDS_ALL=true` will enable all commands (specific groups and allow_list will be ignored).

\* _Note: if `COMMANDS_ALL` or any specific group of commands has been enabled `COMMANDS_ALLOWLIST` is ignored._

A list of possible commands can be found under [environment variables](#environment-variables).

Regarding what fields you need to provide in the commands, we will referr to the [timdorr/tesla-api](https://tesla-api.timdorr.com/vehicle/commands) documentation.

### Charge cost

The charges endpoints return `cost` as `0` both when a charge was free and when no cost is set. Use `cost_is_set` to tell them apart: it is `false` when no cost is set.

Setting the cost of a charge is not enabled by default. You need to enable it in your environment variables (with `ENABLE_CHARGE_COST_EDIT=true`) and add [authentication](#authentication) to your request. It is independent of `ENABLE_COMMANDS`.

```sh
curl -X PUT -H "Authorization: Bearer <token>" -d '{"cost": 12.34}' \
  http://localhost:8080/api/v1/cars/1/charges/42/cost
```

```json
{ "data": { "charge": { "charge_id": 42, "cost": 12.34, "cost_is_set": true } } }
```

`cost` is required and is the total cost of the charge, rounded to 2 decimals. The maximum is `999999999999.99`, or `9999.99` on TeslaMate versions before the cost column was widened (4.5.0 has the wider column). Use `0` for a free charge and `null` to clear the cost.

Only finished charges can be changed, since TeslaMate calculates the cost itself when a charge ends.

| Status | Meaning                                      |
| ------ | -------------------------------------------- |
| 200    | Cost updated                                 |
| 400    | Invalid `CarID`, `ChargeID` or request body  |
| 401    | Missing or invalid token                     |
| 403    | `ENABLE_CHARGE_COST_EDIT` is not enabled     |
| 404    | No finished charge with that ID for this car |
| 500    | Database error                               |

The cost is written directly to the TeslaMate database, so **DATABASE_USER** needs `UPDATE` permission on the `charging_processes` table.

## Security information

There is **no** possibility to get access to your Tesla account tokens by this API and we'll keep it this way!

The data that is accessible is data like the cars, charges, drives, current status, updates and global settings.

Also, apply some authentication on your webserver in front of the container, so your data is not unprotected and too exposed. In the example above, we use the same .htpasswd file as used by TeslaMate.

If you have applied a level of authentication in front of the container `API_TOKEN_DISABLE=true` will allow commands, and setting the cost of a charge if `ENABLE_CHARGE_COST_EDIT=true`, without requiring the header or uri token value. But even then it's always rekommended to use an apikey.

## Credits

- Authors: Tobias Lindberg – [List of contributors](https://github.com/tobiasehlert/teslamateapi/graphs/contributors)
- Distributed under MIT License
