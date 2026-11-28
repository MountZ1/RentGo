# RentGo fleet management UI

Svelte 5 + Vite admin UI using shadcn-svelte components. It provides create, read, update, and delete screens for garages, fleets, and service schedules.

The UI defaults to `http://api-gateway.test/api/v1` and is served at `http://rentgo.test` through the gateway on port 80; override the API URL with `VITE_API_BASE_URL`. Run `npm run dev` for local development, `npm run check` for type checks, and `npm run build` for a production build.
