# Ridder Module (Go)

Module for communicating with Ridder, written using the [Go language](https://golang.org).

## Installation

Install the module by running the following command in the `@thingsdb` scope:

```javascript
new_module('ridder', 'github.com/thingsdb/module-go-ridder');
```

Optionally, you can choose a specific version by adding a `@` followed with the release tag. For example: `@v0.1.0`.

## Configuration

Property            | Type            | Description
------------------- | --------------- | -----------
`ridder_base_url`   | str (required)  | Base URL for ridder API calls.
`ridder_api_key`    | str (required)  | API Key.
`thingsdb_token`    | str (optional)  | Token with `QUERY` + `CHANGE` privileges in at least the `@thingsdb` scope (*required for list calls).
`thingsdb_port`     | int (optional)  | Client port of the thingsdb node. Defaults to `9200`.
`thingsdb_timeout`  | int (optional)  | Timeout in seconds for thingsdb queries. Defaults to `10` seconds.
`schema_scope`      | str (optional)  | Collection scope for storing the schema. Defaults to `//ridder_schema`.


Example configuration:

```javascript
set_module_conf('ridder', {
    ridder_base_url: 'https://api.example.com/company/version/v2',
    ridder_api_key: '01a217ea-0979-7642-ad05-7cdeb07cb3f3',
    thingsdb_token: '98c3fzHAIwYILw7JLyJbvH',
});
```

## Exposed functions

Name                        | Description
--------------------------- | -----------
[get](#get)                 | Plain Ridder API call (GET).
[get_list](#fetch-list)     | Execute a fetch list request (uses pagination, required a thingsdb token and scope where `list` tasks are defined).

### get

Syntax: `get(path, params)`

#### Example:

```javascript
ridder.get('/itemmanagement/items', [["page", "1"], ["size": "25"]])
```

### fetch_list

Syntax: `fetch_list()`

#### Example:


```javascript
ridder.fetch_list();
```
