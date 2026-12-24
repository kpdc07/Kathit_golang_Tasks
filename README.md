# Golang Task 1

A small task management API and independent Go examples for Realms 1–7.

## Files

- `main.go`: routes and server
- `auth.go`, `token.go`, `refresh.go`, `middleware.go`, `config.go`: registration, login, tokens and roles
- `models/`, `repositories/`, `services/`, `handlers/`: CRUD layers (Realm 3)
- `rate_limit.go`: token bucket, sliding window, per-IP limit
- `monitor.go`: request logs, metrics and health
- `examples/`: standalone Realm 1, 3 and 4 programs
- `*_test.go`: unit and HTTP tests
- `TASK1.md`: quest snippets, study prompts and XP tracker

## Start the API (Windows PowerShell)

Use the Go version from the original project (`go 1.27.3` in `go.mod`, or a compatible newer version). Open the extracted folder, not its parent.

Run once to make a local `.env` file. The admin password below is only for this local example.

```powershell
$key = New-Object byte[] 32
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
$rng.GetBytes($key)
$rng.Dispose()
$secret = [Convert]::ToBase64String($key)
@"
JWT_SECRET=$secret
DB_URI=mongodb://localhost:27017
ADMIN_USERNAME=admin
ADMIN_PASSWORD=AdminPractice123
"@ | Set-Content -Encoding ascii .env
```

Do not commit `.env`. The example file has placeholder values only.

```powershell
Remove-Item Env:JWT_SECRET,Env:DB_URI,Env:ADMIN_USERNAME,Env:ADMIN_PASSWORD -ErrorAction SilentlyContinue
go mod download
go test ./...
go run .
```

The server listens at `http://127.0.0.1:8080`. Leave it running and use a second terminal. See `test_command.txt` for API requests. Stop the server with Ctrl+C before running the standalone Realm 1 server.

## Standalone examples

```powershell
go run ./examples/realm1
go run ./examples/realm3/q3_1
go run ./examples/realm4/q4_1
go run ./examples/realm4/q4_2
go run ./examples/realm4/q4_3
go run ./examples/realm4/q4_4
go run ./examples/realm4/q4_5
```

## Routes

| Method | Path | Access |
|---|---|---|
| POST | /register | Public |
| POST | /login | Public |
| POST | /refresh | Refresh token |
| GET | /verify | Access token |
| GET | /tasks | Access token; 5 requests per IP per 10 seconds |
| GET | /tasks/{id} | Access token |
| POST | /tasks | Access token |
| PUT | /tasks/{id} | Access token |
| DELETE | /tasks/{id} | Access token |
| GET | /admin | Admin token |
| GET | /metrics | Admin token |
| GET | /health | Public |

## Scope

This is a local practice project. Tasks, users, refresh tokens and statistics are stored in memory and reset on restart. `DB_URI` is loaded from `.env` for Q2.5, but there is no live database connection. All authenticated users share the same task list. The standalone concurrency examples do not run as background jobs in the server. This is not a production authentication system. If Task 0(b) was not completed, the assignment also requires a database-backed API as a prerequisite; that prerequisite is not supplied by this in-memory version.

`TASK1.md` includes code snippets and prompts, not personal explanations. Write your explanations and boss answers in your own words after running the examples. Realms 1–7 have 415 base XP available. See `VERIFICATION.txt` for the actual test scope.
