# Release notes template

Reference for writing a gframework release note. The v1.4.1 notes below show the expected structure; copy it, keep the sections that apply, drop the rest.

Sections, in order:

1. Version heading + release date
2. Highlights: one paragraph on what the release is for
3. One section per area changed (feature, dependencies, linting, tests), each with a usage example where it helps
4. What Changed: new features / improvements as flat lists
5. Migration Guide: breaking changes first (state "None" explicitly), then opt-in steps
6. Install & Update: the `go get` line

---

## v1.4.1

**Released:** July 1, 2026

### ✨ Highlights

v1.4.1 adds automatic data transformation and PII scrubbing capabilities, updates all dependencies including Go 1.26.4, and modernizes the linting configuration. Request data can now be automatically normalized before validation, and sensitive fields can be automatically redacted from logs.

---

## 🔄 Data Transformation & PII Scrubbing

### New Transformer Package

- **Struct field transformation via go-playground/mold**: Automatically normalize and conform data before validation
- **`mod:` tags for data transformation**: Trim whitespace, convert types, apply custom transformations
- **`scrub:` tags for PII redaction**: Automatically redact sensitive fields (passwords, tokens, SSNs) from request logs
- **HTTP middleware injection**: Transformer available in handlers and request logging via context

### Example Usage

```go
type CreateUserRequest struct {
    Email    string `json:"email" mod:"trim" validate:"required,email"`
    Password string `json:"password" scrub:"" validate:"required,min=8"`
    Phone    string `json:"phone" mod:"trim"`
}

// In HTTP handler
tfm := transformerFromContext(c)
transformed, err := tfm.Transform(c.Request().Context(), req)

// In logs - sensitive fields automatically redacted
// {"body": {"email": "user@example.com", "password": "[REDACTED]"}}
```

### Benefits

- **Data normalization before validation**: Trim whitespace, uppercase/lowercase conversion, type coercion
- **Automatic PII redaction**: Passwords, tokens, SSNs, and custom fields hidden from logs
- **Reduces duplicate validation logic**: Let mold handle transformation, focus validation on business rules
- **Production-safe logging**: No accidental credential leaks in request logs

---

## 📦 Dependency Updates

### Major Updates

- **Go 1.26.4**: Latest stable Go version with improved performance and security
- **Echo v5.2.1**: Minor version bump with stability improvements
- **gocloak v14**: Updated Keycloak client for latest admin API
- **go-playground/mold v4.5.1**: New data transformation library
- **PostgreSQL driver (pgx/v5)**: v5.10.0 for improved connection handling
- **AWS SDK v2**: v1.42.0 with S3 improvements
- **Redis client**: Updated go-redis/v9
- **JWT libraries**: lestrrat-go/jwx v3.1.1 for enhanced token handling

### Security Updates

- **All indirect dependencies** audited and updated for security patches
- **Docker API module** added (moby/moby/api v1.55.0) for container management

---

## 🛠️ Linter Configuration Modernization

### golangci-lint v2 Migration

- **Deprecated linters removed**: `gomodguard` → `gomodguard_v2`, `wsl` → `wsl_v5`
- **Updated linter rules**: `wsl_v5` configuration with explicit whitespace settings
  - `allow-first-in-block: false`
  - `allow-whole-block: false`
  - `branch-max-lines: 2`
- **Cleaner, more maintainable configuration**: Consolidated in `.golangci.yaml`

---

## 🧪 Test & Validation Improvements

### Validator Enhancements

- **Better complex struct support**: Improved handling of nested validation
- **Enhanced error messages**: More informative validation failure messages
- **Integration with transformer**: Validation rules work seamlessly with transformed data

### Test Reliability

- Updated test utilities for PostgreSQL and Valkey containers
- Improved test contexts and helper functions

---

## 📋 What Changed

### New Features

- ✅ **Data transformation package** with `mod:` and `scrub:` tags
- ✅ **HTTP middleware for transformer injection** in handlers and logs
- ✅ **Automatic PII redaction** in request logging
- ✅ **Support for custom transformation rules** (trim, case conversion, type coercion)

### Improvements

- ✅ Go 1.26.4 support
- ✅ Comprehensive dependency updates for security and performance
- ✅ Modernized linter configuration (golangci-lint v2)
- ✅ Enhanced validation error handling for complex structs
- ✅ Better test utilities and context helpers

---

## 📝 Migration Guide

### ⚠️ Breaking Changes: None

### Optional: Enable Data Transformation

1. **Configure httpserver with transformation enabled**

   ```go
   type Config struct {
       HTTPDisableTransform bool // Set to false (default) to enable transformation
       HTTPLogRequestBody   bool // Set to true to include request body in logs with scrubbing
   }

   server := httpserver.New(&httpserver.Config{
       DisableTransform: cfg.HTTPDisableTransform, // false = enabled
       LogRequestBody:   cfg.HTTPLogRequestBody,   // true to log bodies with PII redacted
   })
   ```

2. **Define transformation and scrubbing rules on request structs**

   ```go
   type UserRequest struct {
       Email       string `json:"email" mod:"trim" validate:"required,email"`
       Password    string `json:"password" scrub:"" validate:"required,min=8"`
       DisplayName string `json:"display_name" mod:"trim"`
   }
   ```

   - `mod:"trim"` — automatically trim whitespace before validation
   - `scrub:""` — automatically redact from logs (passwords, tokens, SSNs, etc.)
   - Transformation happens automatically if `DisableTransform` is false

3. **Request logs automatically scrub sensitive fields**
   - Enable with `LogRequestBody: true`
   - All `scrub:""` tagged fields are automatically redacted as `[REDACTED]`
   - No handler code changes needed; middleware handles transformation and scrubbing

4. **Update Go toolchain** (optional but recommended)
   ```bash
   go install golang.org/dl/go1.26.4@latest
   go1.26.4 download
   go mod tidy
   ```

---

## 🔗 Install & Update

```bash
go get -u github.com/andyle182810/gframework@v1.4.1
```

---

**v1.4.0 → v1.4.1**  
July 2026
