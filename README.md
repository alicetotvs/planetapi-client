# planetapi-client
**planetapi-client** is a generated client library for the Planet API.

## Unit tests

Run the unit tests without starting the API server:

```sh
make test
```

## Integration tests

The integration tests exercise the running Planet API. They cover the server's
current behavior: successful list, create, get, replace, and delete responses;
the configured missing-planet ID; and OpenAPI validation errors. Validation
failures are expected to return `400` with a `SCHEMA_ERROR` code and message in
the documented `Error` response.

Start the server, then run:

```sh
make integration-test
```

The tests target `http://localhost:8080/api/v1` by default. Set `PLANET_API_URL`
to override the API base URL:

```sh
PLANET_API_URL=http://localhost:8080/api/v1 make integration-test
```
