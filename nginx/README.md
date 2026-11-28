# Local Nginx reverse proxy

Nginx is the public HTTP entry point on port `80`. It routes by host:

| Domain | Internal service |
| --- | --- |
| `api-fleet.test` (alias: `api-fleets.test`) | Fleet Gin API, `127.0.0.1:8081` |
| `api-gateway.test` | Elysia gateway, `127.0.0.1:3000` |
| `rentgo.test` | Vite frontend, `127.0.0.1:5173` |

The root `dev.ps1` validates and starts this config after starting the application services. Make `nginx.exe` available on `PATH`, or set `NGINX_HOME` to its installation folder (for example, the Nginx folder included with Laragon). Nginx keeps its PID and logs under this folder's ignored `logs` directory; stop the project instance with `.\stop-nginx.ps1`. Add the `.test` domains with `setup-dev-hosts.ps1` from an elevated PowerShell window first.

The other API hostnames return `503` until their corresponding services and upstream ports are configured in `nginx.conf`.
