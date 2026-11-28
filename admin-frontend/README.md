# RentGo fleet management UI

SvelteKit admin UI using Svelte 5 and shadcn-svelte components. It provides create, read, update, and delete screens for garages, fleets, and service schedules.

The UI defaults to `http://api-gateway.test/api/v1` and is served at `http://rentgo.test` through the reverse proxy; override the API URL with `VITE_API_BASE_URL`. Run `npm run dev` for local development, `npm run check` for type checks, and `npm run build` for a production build.
