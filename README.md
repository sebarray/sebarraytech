# Sebarray Tech

API en Go para el portfolio personal y dos productos SaaS:

- `/`: portfolio.
- `/qralias`: producto QR Alias.
- `/menu`: producto Menu.

El proyecto sigue un monolito modular simple: handlers HTTP, services, repositories Postgres y migraciones SQL versionadas.

## Stack

- Go 1.25+
- PostgreSQL 16+
- `pgx` sin ORM
- MinIO compatible con S3
- HTML embebido con `go:embed`

## Estructura

```txt
cmd/api/                    # entrypoint HTTP
cmd/migrate/                # entrypoint migraciones
db/schema/                  # migraciones SQL
internal/platform/          # config, postgres, migrate, httpx, web
internal/iam/               # usuarios, productos, sesiones
internal/media/             # uploads presignados y metadatos
internal/qralias/           # paginas QR Alias y alias copiables
internal/menu/              # comercios, items, empleados y menu publico
internal/portfolio/         # ruta raiz
```

## Rutas HTML

```txt
GET /                     -> portfolio
GET /qralias              -> landing QR Alias
GET /qralias/login        -> login/registro QR Alias
GET /qralias/user         -> panel privado QR Alias
GET /qralias/{public_id}  -> pagina publica QR Alias
GET /menu                 -> landing Menu
GET /menu/login           -> login/registro Menu
GET /menu/employee/login  -> login empleados Menu
GET /menu/user            -> panel privado Menu
GET /menu/{public_id}     -> menu publico con carrito
```

## Rutas API

```txt
POST /qralias/api/auth/register
POST /qralias/api/auth/login
GET  /qralias/api/user/me
POST /qralias/api/user/pages
GET  /qralias/api/user/pages
PUT  /qralias/api/user/pages/{pageID}
DELETE /qralias/api/user/pages/{pageID}
GET  /qralias/api/user/pages/{pageID}/aliases
POST /qralias/api/user/pages/{pageID}/aliases
PUT  /qralias/api/user/pages/{pageID}/aliases/{aliasID}
DELETE /qralias/api/user/pages/{pageID}/aliases/{aliasID}
GET  /qralias/api/admin/pages

POST /menu/api/auth/register
POST /menu/api/auth/login
GET  /menu/api/me
POST /menu/api/employee/login
GET  /menu/api/employee/me
GET  /menu/api/user/me
POST /menu/api/user/stores
GET  /menu/api/user/stores
DELETE /menu/api/user/stores/{storeID}
POST /menu/api/user/items
GET  /menu/api/user/items?store_id={storeID}
PUT  /menu/api/user/items/{itemID}
DELETE /menu/api/user/items/{itemID}
POST /menu/api/user/uploads/images
POST /menu/api/user/uploads/images/{uploadID}/complete
POST /menu/api/user/employees
GET  /menu/api/user/employees
GET  /menu/api/admin/stores
```

## CI Docker

El workflow `.github/workflows/docker-image.yml` construye la imagen Docker en cada PR y publica en GitHub Container Registry cuando hay push a `main`, `master` o un tag `v*.*.*`.

Imagen publicada:

```txt
ghcr.io/sebarray/sebarraytech
```

## Quickstart local

Levantar todo con Docker Compose:

```powershell
docker compose up --build
```

API:

```txt
http://localhost:8080
```

MinIO:

```txt
S3 API:  http://localhost:9000
Console: http://localhost:9001
Usuario: minioadmin
Clave:   minioadmin
```

Ejecutar sin Docker:

```powershell
$env:DATABASE_URL = "postgres://postgres:postgres@localhost:5432/sebarraytech?sslmode=disable"
$env:MINIO_ENDPOINT = "localhost:9000"
$env:MINIO_PUBLIC_ENDPOINT = "localhost:9000"
$env:MINIO_ACCESS_KEY = "minioadmin"
$env:MINIO_SECRET_KEY = "minioadmin"
$env:MINIO_USE_SSL = "false"
$env:MINIO_REGION = "us-east-1"
go run ./cmd/migrate up
go run ./cmd/api
```

## Flujo QR Alias

```powershell
$body = @{ email = "user@example.com"; password = "password123" } | ConvertTo-Json
$auth = Invoke-RestMethod -Method Post -Uri http://localhost:8080/qralias/api/auth/register -ContentType application/json -Body $body

$headers = @{ Authorization = "Bearer $($auth.token)" }
$page = Invoke-RestMethod -Method Post -Uri http://localhost:8080/qralias/api/user/pages -Headers $headers -ContentType application/json -Body (@{ title = "Mis alias"; description = "Formas de pago" } | ConvertTo-Json)

Invoke-RestMethod -Method Post -Uri "http://localhost:8080/qralias/api/user/pages/$($page.id)/aliases" -Headers $headers -ContentType application/json -Body (@{ label = "Mercado Pago"; copy_value = "sebarray.mp"; deep_link_url = "https://www.mercadopago.com.ar"; sort_order = 1 } | ConvertTo-Json)
```

Abrir:

```txt
http://localhost:8080/qralias/{public_id}
```

## Flujo Menu

```powershell
$body = @{ email = "menu@example.com"; password = "password123" } | ConvertTo-Json
$auth = Invoke-RestMethod -Method Post -Uri http://localhost:8080/menu/api/auth/register -ContentType application/json -Body $body

$headers = @{ Authorization = "Bearer $($auth.token)" }
$store = Invoke-RestMethod -Method Post -Uri http://localhost:8080/menu/api/user/stores -Headers $headers -ContentType application/json -Body (@{ name = "Cafe Norte"; whatsapp_phone = "5491111111111"; payment_alias = "cafe.norte.mp" } | ConvertTo-Json)
$category = Invoke-RestMethod -Method Post -Uri http://localhost:8080/menu/api/user/categories -Headers $headers -ContentType application/json -Body (@{ store_id = $store.id; name = "Promos"; sort_order = 1 } | ConvertTo-Json)

Invoke-RestMethod -Method Post -Uri "http://localhost:8080/menu/api/user/items" -Headers $headers -ContentType application/json -Body (@{ store_id = $store.id; category_id = $category.id; name = "Cafe"; description = "Vaso grande"; price_cents = 120000; promo_label = "Promo"; active = $true; sort_order = 1 } | ConvertTo-Json)
Invoke-RestMethod -Method Put -Uri "http://localhost:8080/menu/api/user/stores/$($store.id)/settings" -Headers $headers -ContentType application/json -Body (@{ payment_alias = "cafe.norte.mp"; cover_image_upload_id = ""; theme_preset = "editorial"; accent_color = "gold" } | ConvertTo-Json)

$employee = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/menu/api/user/employees" -Headers $headers -ContentType application/json -Body (@{ username = "caja_noche"; password = "password123" } | ConvertTo-Json)
$employeeAuth = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/menu/api/employee/login" -ContentType application/json -Body (@{ username = "caja_noche"; password = "password123" } | ConvertTo-Json)
```

Abrir:

```txt
http://localhost:8080/menu/{public_id}
```

## Uploads de imagen

El panel de `/menu/user` procesa imagenes en el navegador antes de subir:

- valida JPEG, PNG o WebP por firma real;
- rechaza archivos mayores a 15 MB;
- corrige orientacion EXIF cuando aplica;
- redimensiona sin ampliar, con lado maximo de 1600 px;
- convierte a WebP con calidad aproximada de 80%;
- muestra preview, tamano original y tamano final;
- pide una URL prefirmada, sube por `PUT` directo a MinIO y luego confirma al backend.

El backend no confia en el `Content-Type` del frontend: al confirmar la subida lee el objeto desde MinIO, valida firma real, dimensiones y tamano, y solo entonces marca el upload como `completed`. Si la validacion falla, intenta borrar el objeto.

Si el API corre dentro de Docker, `MINIO_ENDPOINT` debe apuntar al host interno de MinIO (`minio:9000`) y `MINIO_PUBLIC_ENDPOINT` al host que usa el navegador (`localhost:9000`). La URL prefirmada se firma con el endpoint publico. El frontend React sube las imagenes por el backend cuando existe un endpoint `/object`, asi que produccion no necesita exponer MinIO para estos flujos. Si se usa la URL prefirmada directa, `MINIO_PUBLIC_ENDPOINT` tiene que ser un host alcanzable desde ese navegador y MinIO debe permitir ese origen por CORS. `MINIO_REGION` debe estar definida, por ejemplo `us-east-1`, para que el firmado no intente consultar la ubicacion del bucket contra el endpoint publico desde dentro del contenedor.


## Tests

```powershell
go test ./...
```
