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
`thingsdb_token`    | str (optional)  | Token with `QUERY` + `CHANGE` privileges in at least the `@thinhsdb` scope (*required for list calls).
`thingsdb_port`     | int (optional)  | Client port of the thingsdb node. Defaults to `9200`.
`thingsdb_timeout`  | int (optional)  | Timeout in seconds for thingsdb queries. Defaults to `10` seconds.
`schema_scope`      | str (optional)  | Collection scope for storing the schema. Defaults to `//schema`.


Example configuration:

```javascript
set_module_conf('ridder', {
    ridder_base_url: 'https://api.example.com/company/version/v2',
    ridder_api_key: '01a217ea-0979-7642-ad05-7cdeb07cb3f3',
    thingsdb_token: '98c3fzHAIwYILw7JLyJbvH',
});
```

## Exposed functions

Name              | Description
----------------- | -----------
[get](#get)       | Plain Ridder API call (GET).
[list](#list)     | Execute a list request (uses pagination, required a thingsdb token and scope where `list` tasks are defined).

### get

Syntax: `get(path, params)`

#### Example:

```javascript
mysqlendpoint.info();
```

### reload

Syntax: `reload()`

#### Example:

```javascript
mysqlendpoint.reload();
```

#### Return value:

`nil`

## Schema collection
Once configured, this module automatically creates a **`schema`** collection in ThingsDB to define your virtual MySQL database, tables, queries, and users.
<img width="1306" height="621" alt="image" src="https://github.com/user-attachments/assets/d167567f-9778-4a94-bc9f-833da92d1a52" />
### Scope Resolution (Multi-Tenant & Shared Data)

A ThingsDB `scope` can be defined on a **User**, on a **Table**, or both:

* **Table scope takes precedence:** If a `scope` is set on a table, it overrides any user-level scope.
* **User scope as default:** If a table's `scope` is left empty, queries automatically route to the `scope` configured for the authenticated MySQL user.

> **Tip:** This precedence allows you to combine **per-user collections** (tables with no fixed scope) alongside **shared global collections** (tables pinned to a specific scope) within the same MySQL database.

---

### Select Queries (`all` & `count`)

Currently, the `Select` configuration supports two query definitions:

| Field | Expected Return Value | Description |
| :--- | :--- | :--- |
| **`all`** | `list` or `tuple` of rows | Each row must be a list or tuple matching the order and types of the defined table columns. |
| **`count`** | `int` | Must return the total number of rows available for the table. |

#### Dynamic Filtering with `username`

Both `all` and `count` queries are executed with an injected **`username`** variable (`str`) containing the logged-in MySQL client's username. You can reference `username` directly inside your ThingsDB queries to filter rows or compute user-specific values, even when querying a shared collection.

# module-go-ridder
