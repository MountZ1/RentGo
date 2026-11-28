Project study case of Rent car and bike application, using micro service architecture. each folder should represent each repository and service. Every service will be placed in 1 monolith repository so it woyld be easier to develop or maintenance (not normal practice in microservice architecture)

## Fleet development

Fleet service provides versioned Gin CRUD APIs for garages, fleets, and service schedules. Configure `fleet-service/.env` from `.env.example`, then, from an elevated PowerShell window, add local test domains and start the three services:

```powershell
.\setup-dev-hosts.ps1
.\dev.ps1
```

Make Windows Nginx available on `PATH` or set `NGINX_HOME` to its installation directory. The hosts script maps each microservice to its own `.test` domain (`api-fleet.test` with the legacy alias `api-fleets.test`, `api-auth.test`, `api-booking.test`, `api-inventory.test`, `api-payment.test`, `api-pricing.test`, `api-review.test`, `api-search.test`, `api-user.test`, and `api-gateway.test`). Access the public domains without a port; Nginx listens on port 80 and routes internally to Fleet (`8081`), gateway (`3000`), and Vite (`5173`). The admin frontend is served at `rentgo.test`. From elevated PowerShell run or rerun `.\setup-dev-hosts.ps1` when domains change, then `.\dev.ps1` to start or reuse the services and reload Nginx. Use `.\stop-dev.ps1 -Service fleet`, `gateway`, `frontend`, or `nginx` to stop one service; `.\stop-dev.ps1 -Service all` stops all services. Run `.\dev.ps1` again to start them. Fleet database migrations run before the service windows start.

Protobuf source and generated Go code for the fleet models live under `model/fleet/v1` and `model/gen/go/fleet/v1`.
