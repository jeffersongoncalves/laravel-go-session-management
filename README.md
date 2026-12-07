![Laravel Go Session Management](banners/laravel-go-session-management.png)

# Laravel Go Session Management

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-session-management?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-session-management/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-session-management/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-session-management/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-session-management?style=flat-square)](LICENSE.md)

Manage the `database` session driver's sessions in [Laravel for Go](https://go.laravel.com): list a user's active sessions (device, IP, last activity), revoke one, revoke all of a user's other sessions, and prune expired ones (`session:prune`, scheduled daily).

Go port of [jeffersongoncalves/laravel-session-management](https://github.com/jeffersongoncalves/laravel-session-management).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-session-management
```

```go
import sm "github.com/jeffersongoncalves/laravel-go-session-management"

laravel.Options{
	Packages: []laravel.Package{sm.New()}, // session:prune + daily schedule
}
```

It reads the framework's session config (`SESSION_TABLE`, `SESSION_CONNECTION`, `SESSION_LIFETIME`) and the `sessions` table `session.CreateTable` creates. Use `SESSION_DRIVER=database`.

## Usage

```go
sessions, err := sm.ForUser(r, userID)   // active only, most recent first
for _, s := range sessions {
	fmt.Println(s.ID, *s.IPAddress, *s.UserAgent, s.LastActivity, s.IsCurrent(r.Session().ID()))
}

sm.Active(ctx, false)                     // every user's active sessions (true: guests too)
sm.Revoke(ctx, "session-id")              // log one device out
sm.RevokeUser(ctx, userID, r.Session().ID()) // "log out other devices"
sm.Prune(ctx)                             // delete expired sessions
```

```bash
your-app session:prune
```

## Errors

Every function returns an `error` (query errors, or a missing `sessions` table). Differences from the PHP package: no facade (functions), and sessions are rows of the framework's table, not a model.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
