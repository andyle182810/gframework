# Router 404/405 logged as `Unhandled error`

Status: open, harmless. Affects v1.10.x (Echo v5.2.1).

## Logs

An internet-facing service probed by scanners:

```
2026-11-29 04:32:31.469 error {"level":"error","error":"Not Found","method":"GET","path":"/.git/config","time":"2026-11-28T21:32:31Z","message":"Unhandled error"}
2026-11-29 03:22:22.533 error {"level":"error","error":"Not Found","method":"GET","path":"/.git/config","time":"2026-11-28T20:22:22Z","message":"Unhandled error"}
2026-11-29 03:22:18.492 error {"level":"error","error":"Not Found","method":"GET","path":"/.git/config","time":"2026-11-28T20:22:18Z","message":"Unhandled error"}
2026-11-29 03:14:08.631 error {"level":"error","error":"Not Found","method":"GET","path":"/","time":"2026-11-28T20:14:08Z","message":"Unhandled error"}
2026-11-29 01:14:36.703 error {"level":"error","error":"Not Found","method":"GET","path":"/","time":"2026-11-28T18:14:36Z","message":"Unhandled error"}
```

Development server, another internet-facing service (419 in 7 days):

```
{"level":"error","error":"Not Found","method":"GET","path":"/","time":"2026-11-27T18:28:11Z","message":"Unhandled error"}
{"level":"error","error":"Not Found","method":"GET","path":"/robots.txt","time":"2026-11-28T00:48:01Z","message":"Unhandled error"}
{"level":"error","error":"Not Found","method":"GET","path":"/enhancecp","time":"2026-11-28T00:48:01Z","message":"Unhandled error"}
{"level":"error","error":"Not Found","method":"GET","path":"/","time":"2026-11-28T05:39:23Z","message":"Unhandled error"}
{"level":"error","error":"Not Found","method":"GET","path":"/api/session/properties","time":"2026-11-28T05:50:43Z","message":"Unhandled error"}
{"level":"error","error":"Not Found","method":"GET","path":"/api/session/properties","time":"2026-11-28T05:50:45Z","message":"Unhandled error"}
{"level":"error","error":"Not Found","method":"GET","path":"/.git/HEAD","time":"2026-11-28T10:04:46Z","message":"Unhandled error"}
{"level":"error","error":"Not Found","method":"GET","path":"/","time":"2026-11-29T00:37:50Z","message":"Unhandled error"}
```

Reverse-proxy access log for the last line, showing the source is the Censys scanner:

```
2026-11-29T00:37:50Z  GET /  404  66.132.172.134  Mozilla/5.0 (compatible; CensysInspect/1.1; +https://about.censys.io/)
```

Most frequent paths over the same 7 days:

```
17 GET  /
 6 GET  /.env
 3 GET  /.git/config
 2 GET  /socket.io/
 2 GET  /.git/HEAD
 2 GET  /.env.production
 2 GET  //.env
 2 GET  /backend/.env
 2 GET  /api/session/properties
 1 POST /xml
 1 POST /soap
 1 POST /api/v1/validate/code
 1 POST /api
 1 POST /
 1 GET  /ws/
```

## Cause

Echo v5 router errors are not `*echo.HTTPError`; they are a private type that only implements `echo.HTTPStatusCoder`:

```go
ErrNotFound         = &httpError{http.StatusNotFound}
ErrMethodNotAllowed = &httpError{http.StatusMethodNotAllowed}
```

`middleware.ErrorHandler` matches only `*echo.HTTPError` (`errors.As`), so an unknown path or wrong method falls through to `logError`.

## Effects

- logged at `error` instead of `warn`, so a scanner probing `/` trips error-level alerts
- no `status_code` or `request_id` in the log line
- body is echo's `{"message":"Not Found"}`, not `{"code":"NOT_FOUND","message":...}`, and is not localized

Harmless otherwise: the status code is correct (404/405), and handler-raised errors (`httpserver.NotFoundError`, etc.) are unaffected.

## Fix

In `ErrorHandler`, promote any error with `echo.StatusCode(err) != 0` to an `*echo.HTTPError` before the `errors.As` check, so it goes through `handleHTTPError`.
