# RentGo API gateway

Use `http://api-gateway.test/api/v1` for the public gateway API and `http://api-fleet.test/api/v1` for the Fleet API directly; neither URL needs a port. Nginx listens on port `80`, forwarding to the gateway's internal port `3000` and Fleet's internal port `8081`. The gateway forwards Fleet requests through `http://api-fleet.test`.

Configure `PORT` and `FLEET_SERVICE_URL` in the environment or `.env`, then run `bun install` and `bun run dev`. The gateway exposes `/health` and returns `502` when the fleet service is unavailable.
