# Caching Module

Thread-safe in-memory key-value cache with per-entry TTL and background eviction.

## When to use

Use `CachingModule` to:

- Cache expensive database queries or API calls in memory
- Reduce repeated computations for frequently accessed data
- Store temporary state with automatic expiration (e.g. rate-limit counters, OTP codes)

> For distributed or shared caching across multiple instances, use `RedisModule`.

## Configuration

No environment variables required.

## API Reference

### `CacheService`

| Method | Signature | Description |
|--------|-----------|-------------|
| `Set` | `(key string, value any, ttl time.Duration)` | Store a value. TTL=0 means no expiry |
| `Get` | `(key string) (any, bool)` | Retrieve a value. Returns `(nil, false)` on miss or expiry |
| `Has` | `(key string) bool` | Check if a key exists and has not expired |
| `Delete` | `(key string)` | Remove a key immediately |
| `Flush` | `()` | Remove all entries |
| `TTL` | `(key string) (time.Duration, bool)` | Get remaining TTL for a key |
| `GetOrSet` | `(key string, ttl time.Duration, fn func() (any, error)) (any, error)` | Return cached value or compute and store it |
| `Size` | `() int` | Number of entries (including not-yet-evicted expired ones) |
| `Close` | `()` | Stop the background eviction goroutine |

## Practical Usage

### 1. Cache a database query

```go
func (s *ProductService) GetProduct(id string) (*Product, error) {
    cacheKey := "product:" + id

    if val, ok := s.cache.Get(cacheKey); ok {
        return val.(*Product), nil
    }

    product, err := s.repo.FindByID(id)
    if err != nil {
        return nil, err
    }

    s.cache.Set(cacheKey, product, 5*time.Minute)
    return product, nil
}
```

### 2. GetOrSet pattern (recommended)

```go
func (s *ProductService) GetProduct(id string) (*Product, error) {
    val, err := s.cache.GetOrSet("product:"+id, 5*time.Minute, func() (any, error) {
        return s.repo.FindByID(id)
    })
    if err != nil {
        return nil, err
    }
    return val.(*Product), nil
}
```

### 3. Cache with short TTL (rate limiting)

```go
func (s *AuthService) CheckLoginAttempts(ip string) bool {
    key := "login_attempts:" + ip
    val, ok := s.cache.Get(key)
    if !ok {
        s.cache.Set(key, 1, 15*time.Minute)
        return true
    }
    attempts := val.(int)
    if attempts >= 5 {
        return false // too many attempts
    }
    s.cache.Set(key, attempts+1, 15*time.Minute)
    return true
}
```

### 4. Invalidate on update

```go
func (s *ProductService) UpdateProduct(id string, dto UpdateDTO) error {
    if err := s.repo.Update(id, dto); err != nil {
        return err
    }
    s.cache.Delete("product:" + id) // invalidate
    return nil
}
```

### 5. Module wiring

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports:   []nexgou.IModule{nexgou.LogModule, nexgou.CachingModule},
    Providers: []any{NewProductService},
})
```

---

# Módulo Caching

Cache in-memory con TTL por entrada, eviction en background y una operación atómica `GetOrSet`.

## Cuándo usarlo

Usa `CachingModule` cuando necesites:

- Cachear resultados de consultas costosas dentro del mismo proceso
- TTL configurable por entrada
- Evitar race conditions con `GetOrSet` atómico
- No quieras dependencias externas (usa `RedisModule` para cache distribuido)

## Configuración

No requiere variables de entorno. El intervalo de limpieza por defecto es 1 minuto.

## Referencia de API

### `CachingService`

| Método | Firma | Descripción |
|--------|-------|-------------|
| `Set` | `(key string, value any, ttl time.Duration)` | Almacena un valor con TTL. TTL=0 significa sin expiración |
| `Get` | `(key string) (any, bool)` | Recupera un valor |
| `Has` | `(key string) bool` | Comprueba si la clave existe y no ha expirado |
| `Delete` | `(key string)` | Elimina una entrada |
| `Flush` | `()` | Vacía la cache completamente |
| `TTL` | `(key string) (time.Duration, bool)` | Tiempo restante hasta expiración |
| `GetOrSet` | `(key string, ttl time.Duration, fn func() (any, error)) (any, error)` | Devuelve el valor cacheado o lo calcula y almacena atómicamente |
| `ItemCount` | `() int` | Número de entradas activas |

## Uso práctico

### 1. Cachear el resultado de una consulta

```go
func (s *ProductService) GetProduct(id string) (*Product, error) {
    key := "product:" + id

    if cached, ok := s.cache.Get(key); ok {
        return cached.(*Product), nil
    }

    product, err := s.db.FindByID(id)
    if err != nil {
        return nil, err
    }

    s.cache.Set(key, product, 5*time.Minute)
    return product, nil
}
```

### 2. GetOrSet atómico (evita stampede)

```go
result, err := s.cache.GetOrSet("dashboard:stats", 10*time.Minute, func() (any, error) {
    return s.db.ComputeDashboardStats()
})
stats := result.(*DashboardStats)
```

### 3. Comprobar existencia y TTL

```go
if s.cache.Has("rate:user:123") {
    remaining, _ := s.cache.TTL("rate:user:123")
    fmt.Printf("Límite de tasa activo, expira en %s\n", remaining)
}
```

### 4. Invalidar al actualizar

```go
func (s *ProductService) Update(id string, data UpdateDTO) error {
    err := s.db.Update(id, data)
    if err == nil {
        s.cache.Delete("product:" + id)
    }
    return err
}
```

### 5. Configuración de módulo

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports: []nexgou.IModule{
        nexgou.LogModule,
        nexgou.CachingModule,
    },
    Providers: []any{NewProductService},
})
```
