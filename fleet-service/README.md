# Fleet service

Gin API backed by MySQL. Copy `.env.example` to `.env`, configure database access, then run:

```powershell
go run ./cmd/migrate up
go run ./cmd
```

The HTTP listener defaults to `:8081`; set `HTTP_ADDR` to override it. The API is versioned under `/api/v1`:

| Resource | Endpoints |
| --- | --- |
| Garages | `GET/POST /garages`, `GET/PUT/DELETE /garages/:id` |
| Fleets | `GET/POST /fleets`, `GET/PUT/DELETE /fleets/:id` |
| Service schedules | `GET/POST /service-schedules`, `GET/PUT/DELETE /service-schedules/:id` |

All responses use JSON. `PUT` replaces the writable fields of a resource; garage deletion is soft deletion. Fleet types are `car` and `motorbike`; service types are `routine`, `repair`, and `inspection`.
