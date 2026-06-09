# runtime.yml — Manifest Specification

> Agent instruction: This is the authoritative spec for the `runtime.yml` format.  
> The manifest parser must accept all valid forms and reject all invalid ones  
> with clear, actionable error messages.

---

## Overview

`runtime.yml` is the **project-level declaration file** that tells phpvm  
exactly what runtime environment this project needs.

It lives in the **project root** alongside `composer.json`.  
It **must be committed to Git** — it's the reproducibility contract.

---

## Full Example (All Fields)

```yaml
# runtime.yml
# phpvm manifest — https://github.com/yourname/phpvm

phpvm: "1"                    # manifest schema version (required)

runtime:
  php: "8.3"                  # required — minor version (8.x) or exact (8.3.14)
  node: "20"                  # optional
  composer: "2"               # optional — "2" or "2.8.1"

database:
  engine: mysql               # optional — mysql | mariadb | sqlite | none
  version: "8"                # required if engine is mysql or mariadb

extensions:                   # optional — list of PHP extensions to enable
  - redis
  - imagick
  - intl
  - pdo_mysql                 # always enabled by default, listed for clarity

server:
  engine: nginx               # optional — nginx | apache | none (default: nginx)
  port: 8080                  # optional — default: auto-allocated
  root: public                # optional — document root relative to project (default: public)

environment:                  # optional — extra env vars injected into processes
  APP_ENV: local
  APP_DEBUG: "true"
  DB_HOST: 127.0.0.1

project:
  name: my-laravel-app        # optional — used for .local domain + display name
  domain: myapp.local         # optional — custom local domain (default: {name}.local)
```

---

## Minimal Valid Example

```yaml
phpvm: "1"

runtime:
  php: "8.3"
```

This is the smallest valid `runtime.yml`.  
Everything else is optional with sensible defaults.

---

## Field Reference

### `phpvm` (required, string)

Schema version of the manifest format. Always `"1"` for now.

Used for forward compatibility — if phpvm reads a manifest with a higher  
schema version than it supports, it warns and exits gracefully.

---

### `runtime.php` (required, string)

The PHP version this project needs.

| Format | Example | Meaning |
|---|---|---|
| Minor | `"8.3"` | Use highest installed 8.3.x patch |
| Exact | `"8.3.14"` | Use exactly this version |

**Always quote version numbers in YAML.** `8.3` without quotes parses as a float and loses the minor version. The parser must validate this and give a clear error if unquoted.

---

### `runtime.node` (optional, string)

Node.js version. Same format as `runtime.php`.  
If omitted, Node is not injected into the environment.

---

### `runtime.composer` (optional, string)

Composer version. Format: `"2"` or `"2.8.1"`.  
If omitted, phpvm uses the Composer bundled with the PHP pack.

---

### `database.engine` (optional, enum)

| Value | Meaning |
|---|---|
| `mysql` | Spin up MySQL server (per-project) |
| `mariadb` | Spin up MariaDB server (per-project) |
| `sqlite` | No server needed, just validates SQLite extension is enabled |
| `none` | No database |

Default: `none`

---

### `database.version` (optional, string)

Required when `database.engine` is `mysql` or `mariadb`.  
Accepts: `"8"`, `"8.0"`, `"8.0.36"`, `"5.7"`, `"10.11"` (MariaDB).

---

### `extensions` (optional, list of strings)

PHP extensions to enable for this project.  
Extension names match the `php_*.dll` filename pattern without the `php_` prefix and `.dll` suffix.

**Always-enabled extensions (cannot be disabled):**
- `curl`
- `mbstring`
- `openssl`
- `pdo`
- `tokenizer`
- `json`
- `ctype`
- `fileinfo`

**Common optional extensions:**
```
pdo_mysql      pdo_sqlite     redis          imagick
intl           zip            gd             soap
xdebug         opcache        sodium         bcmath
```

---

### `server.engine` (optional, enum)

| Value | Meaning |
|---|---|
| `nginx` | Use Nginx with PHP-FPM (default) |
| `apache` | Use Apache with PHP-CGI |
| `none` | No web server (CLI projects, APIs with built-in server) |

Default: `nginx`

---

### `server.port` (optional, integer)

Preferred HTTP port for this project.

- If omitted: phpvm auto-allocates a free port and stores it in `.phpvm/state.json`
- If specified: phpvm uses that port if available; errors if it's in use

---

### `server.root` (optional, string)

Document root, relative to project root.

Default: `public` (correct for Laravel, Symfony, and most modern frameworks)

For WordPress: set to `""` or `"."` to use the project root.

---

### `environment` (optional, map)

Additional environment variables injected into all processes phpvm manages for this project.

These supplement (not replace) the system environment.  
Values are always strings — quote numbers and booleans.

---

### `project.name` (optional, string)

Human-readable project name.

- Used for `phpvm status` display
- Defaults to the directory name if omitted

---

### `project.domain` (optional, string)

Local domain for the reverse proxy.

- Default: `{project-name}.local`
- phpvm manages the hosts file entry automatically (requires one-time admin elevation)

---

## Validation Rules

The manifest parser must enforce:

| Rule | Error Message |
|---|---|
| `phpvm` field missing | "runtime.yml is missing required field 'phpvm'" |
| `runtime.php` field missing | "runtime.yml is missing required field 'runtime.php'" |
| PHP version is unquoted float | "runtime.php must be a quoted string. Use php: \"8.3\" not php: 8.3" |
| Unknown extension name | "Unknown extension 'xyz'. See: phpvm extensions list" |
| `database.version` missing when engine set | "database.version is required when database.engine is 'mysql'" |
| Port out of range | "server.port must be between 1024 and 65535" |
| Unknown server engine | "server.engine must be one of: nginx, apache, none" |

---

## Generating a runtime.yml

Running `phpvm init` in a project directory generates a `runtime.yml` interactively:

```
$ phpvm init

phpvm — Runtime Manifest Generator

Detected: Laravel project (composer.json found)

? PHP version: [8.3]
? Database: mysql [8]
? Web server: nginx
? Extensions (detected from composer.json): redis, imagick

Created runtime.yml ✓
Run 'phpvm install' to install missing runtimes.
Run 'phpvm up' to start your environment.
```

---

## Upgrading Between Schema Versions

When phpvm introduces new manifest fields in future schema versions:

1. `phpvm: "1"` manifests continue to work forever
2. phpvm prints a one-time notice: "A newer manifest schema is available. Run: phpvm manifest upgrade"
3. `phpvm manifest upgrade` rewrites the file to the new schema non-destructively
