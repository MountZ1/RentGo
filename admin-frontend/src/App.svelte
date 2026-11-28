<script lang="ts">
  import { onMount } from "svelte";
  import { Button } from "./lib/components/ui/button";

  type Resource = "garages" | "fleets" | "service-schedules";
  type Field = {
    key: string;
    label: string;
    type?: string;
    required?: boolean;
    options?: string[];
  };
  type RecordItem = Record<string, unknown>;

  const resources: { key: Resource; label: string }[] = [
    { key: "fleets", label: "Fleets" },
    { key: "garages", label: "Garages" },
    { key: "service-schedules", label: "Service schedules" },
  ];

  const fields: Record<Resource, Field[]> = {
    garages: [
      { key: "name", label: "Name", required: true },
      { key: "code", label: "Code (optional; generated if blank)" },
      { key: "province", label: "Province", required: true },
      { key: "city", label: "City", required: true },
      { key: "address", label: "Address", required: true },
      { key: "postal_code", label: "Postal code", required: true },
      { key: "latitude", label: "Latitude", type: "number" },
      { key: "longitude", label: "Longitude", type: "number" },
      { key: "status", label: "Status", options: ["active", "inactive"], required: true },
      { key: "phone", label: "Phone" },
      { key: "email", label: "Email", type: "email" },
    ],
    fleets: [
      { key: "plate_number", label: "Plate number", required: true },
      { key: "brand", label: "Brand", required: true },
      { key: "model", label: "Model", required: true },
      { key: "year", label: "Year", type: "number", required: true },
      { key: "type", label: "Type", options: ["car", "motorbike"], required: true },
      { key: "seat_capacity", label: "Seat capacity", type: "number", required: true },
      { key: "garage_id", label: "Garage ID", type: "number", required: true },
      { key: "status", label: "Status", options: ["active", "inactive", "maintenance"], required: true },
      { key: "odometer_km", label: "Odometer (km)", type: "number", required: true },
      { key: "next_service_km", label: "Next service (km)", type: "number", required: true },
      { key: "photos", label: "Photos (comma-separated URLs)" },
      { key: "description", label: "Description" },
    ],
    "service-schedules": [
      { key: "fleet_id", label: "Fleet ID", type: "number", required: true },
      { key: "type", label: "Type", options: ["routine", "repair", "inspection"], required: true },
      { key: "status", label: "Status", options: ["scheduled", "in_progress", "completed", "cancelled"], required: true },
      { key: "schedule_date", label: "Schedule date", type: "date" },
      { key: "current_km", label: "Current (km)", type: "number", required: true },
      { key: "service_in_date", label: "Service in", type: "date" },
      { key: "service_out_date", label: "Service out", type: "date" },
      { key: "cost", label: "Cost", type: "number", required: true },
      { key: "workshop_name", label: "Workshop" },
      { key: "notes", label: "Notes" },
      { key: "created_by", label: "Created by user ID", type: "number", required: true },
    ],
  };

  const apiBase = (import.meta.env.VITE_API_BASE_URL ?? "http://api-gateway.test/api/v1").replace(/\/$/, "");
  let active: Resource = "fleets";
  let rows: Record<Resource, RecordItem[]> = {
    garages: [],
    fleets: [],
    "service-schedules": [],
  };
  let form: Record<string, string> = {};
  let editingID: number | null = null;
  let formOpen = false;
  let busy = false;
  let errorMessage = "";
  let successMessage = "";

  onMount(() => {
    void refresh();
  });

  async function request(path: string, init?: RequestInit): Promise<unknown> {
    const response = await fetch(`${apiBase}${path}`, {
      ...init,
      headers: {
        "Content-Type": "application/json",
        ...init?.headers,
      },
    });
    if (!response.ok) {
      const body = await response.json().catch(() => ({})) as { error?: string };
      throw new Error(body.error ?? `Request failed (${response.status})`);
    }
    return response.status === 204 ? undefined : response.json();
  }

  async function refresh() {
    busy = true;
    errorMessage = "";
    try {
      const next = await Promise.all(resources.map(async ({ key }) => [
        key,
        await request(`/${key}`) as RecordItem[],
      ] as const));
      rows = Object.fromEntries(next) as Record<Resource, RecordItem[]>;
    } catch (error) {
      errorMessage = error instanceof Error ? error.message : "Could not load fleet data";
    } finally {
      busy = false;
    }
  }

  function selectResource(resource: Resource) {
    active = resource;
    formOpen = false;
    successMessage = "";
  }

  function openCreate() {
    form = Object.fromEntries(fields[active].map(({ key, options }) => [
      key,
      key === "status" ? (active === "service-schedules" ? "scheduled" : "active") : options?.[0] ?? "",
    ]));
    editingID = null;
    formOpen = true;
    errorMessage = "";
  }

  function openEdit(row: RecordItem) {
    form = Object.fromEntries(fields[active].map(({ key, type }) => {
      const value = row[key];
      if (key === "photos" && Array.isArray(value)) return [key, value.join(", ")];
      if (type === "date" && typeof value === "string") return [key, value.slice(0, 10)];
      return [key, value == null ? "" : String(value)];
    }));
    editingID = Number(row.id);
    formOpen = true;
    errorMessage = "";
  }

  function makePayload(): Record<string, unknown> {
    return Object.fromEntries(fields[active].map(({ key, type }) => {
      const value = form[key]?.trim() ?? "";
      if (type === "number") return [key, value === "" ? null : Number(value)];
      if (type === "date") {
        return [key, value === "" ? null : new Date(`${value}T00:00:00Z`).toISOString()];
      }
      if (key === "photos") {
        return [key, value === "" ? [] : value.split(",").map((photo) => photo.trim()).filter(Boolean)];
      }
      if ((key === "latitude" || key === "longitude" || key === "email") && value === "") {
        return [key, null];
      }
      return [key, value];
    }));
  }

  async function save(event: SubmitEvent) {
    event.preventDefault();
    busy = true;
    errorMessage = "";
    successMessage = "";
    try {
      const method = editingID === null ? "POST" : "PUT";
      const path = editingID === null ? `/${active}` : `/${active}/${editingID}`;
      await request(path, { method, body: JSON.stringify(makePayload()) });
      formOpen = false;
      successMessage = editingID === null ? "Record created." : "Record updated.";
      await refresh();
    } catch (error) {
      errorMessage = error instanceof Error ? error.message : "Could not save record";
    } finally {
      busy = false;
    }
  }

  async function remove(row: RecordItem) {
    if (!window.confirm(`Delete record #${row.id}?`)) return;
    busy = true;
    errorMessage = "";
    successMessage = "";
    try {
      await request(`/${active}/${row.id}`, { method: "DELETE" });
      successMessage = "Record deleted.";
      await refresh();
    } catch (error) {
      errorMessage = error instanceof Error ? error.message : "Could not delete record";
    } finally {
      busy = false;
    }
  }

  function display(value: unknown): string {
    if (value == null || value === "") return "—";
    if (Array.isArray(value)) return value.join(", ") || "—";
    if (typeof value === "object") return JSON.stringify(value);
    return String(value);
  }
</script>

<svelte:head>
  <title>RentGo Fleet Management</title>
  <meta name="description" content="Manage garages, rental fleets, and vehicle service schedules." />
</svelte:head>

<main class="mx-auto min-h-screen max-w-7xl px-5 py-8 sm:px-8">
  <header class="mb-8 flex flex-wrap items-end justify-between gap-4">
    <div>
      <p class="mb-2 text-sm font-semibold uppercase tracking-[0.18em] text-primary">RentGo operations</p>
      <h1 class="text-3xl font-semibold tracking-tight sm:text-4xl">Fleet management</h1>
      <p class="mt-2 text-sm text-muted-foreground">Manage vehicles, garage locations, and service schedules.</p>
    </div>
    <Button onclick={refresh} variant="outline" disabled={busy}>Refresh data</Button>
  </header>

  <nav class="mb-6 flex flex-wrap gap-2" aria-label="Fleet resources">
    {#each resources as resource (resource.key)}
      <Button
        onclick={() => selectResource(resource.key)}
        variant={active === resource.key ? "default" : "outline"}
      >
        {resource.label}
        <span class="ml-1 rounded-full bg-background/20 px-2 py-0.5 text-xs">{rows[resource.key].length}</span>
      </Button>
    {/each}
  </nav>

  {#if errorMessage}
    <div class="mb-4 rounded-lg border border-destructive/40 bg-destructive/10 px-4 py-3 text-sm text-destructive" role="alert">
      {errorMessage}
    </div>
  {/if}
  {#if successMessage}
    <div class="mb-4 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-700" role="status">
      {successMessage}
    </div>
  {/if}

  <section class="overflow-hidden rounded-xl border bg-card shadow-sm">
    <div class="flex flex-wrap items-center justify-between gap-3 border-b px-5 py-4">
      <div>
        <h2 class="text-lg font-semibold">{resources.find((item) => item.key === active)?.label}</h2>
        <p class="text-sm text-muted-foreground">{rows[active].length} records</p>
      </div>
      <Button onclick={openCreate}>Add record</Button>
    </div>

    {#if formOpen}
      <form class="border-b bg-muted/30 p-5" onsubmit={save}>
        <div class="mb-4 flex items-center justify-between gap-3">
          <h3 class="font-semibold">{editingID === null ? "Create" : "Edit"} {resources.find((item) => item.key === active)?.label}</h3>
          <Button type="button" variant="ghost" size="sm" onclick={() => (formOpen = false)}>Cancel</Button>
        </div>
        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {#each fields[active] as field (field.key)}
            <label class="grid gap-1.5 text-sm font-medium">
              <span>{field.label}{field.required ? " *" : ""}</span>
              {#if field.options}
                <select
                  class="h-10 rounded-md border bg-background px-3 font-normal"
                  required={field.required ?? false}
                  value={form[field.key] ?? ""}
                  oninput={(event) => (form[field.key] = event.currentTarget.value)}
                >
                  {#each field.options as option (option)}
                    <option value={option}>{option}</option>
                  {/each}
                </select>
              {:else}
                <input
                  class="h-10 rounded-md border bg-background px-3 font-normal"
                  type={field.type ?? "text"}
                  required={field.required ?? false}
                  step={field.type === "number" ? "any" : undefined}
                  value={form[field.key] ?? ""}
                  oninput={(event) => (form[field.key] = event.currentTarget.value)}
                />
              {/if}
            </label>
          {/each}
        </div>
        <div class="mt-5 flex gap-2">
          <Button type="submit" disabled={busy}>{busy ? "Saving..." : "Save record"}</Button>
          <Button type="button" variant="outline" onclick={() => (formOpen = false)}>Cancel</Button>
        </div>
      </form>
    {/if}

    {#if busy && rows[active].length === 0}
      <p class="px-5 py-12 text-center text-sm text-muted-foreground">Loading records...</p>
    {:else if rows[active].length === 0}
      <p class="px-5 py-12 text-center text-sm text-muted-foreground">No records yet. Add one to get started.</p>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full min-w-[760px] text-left text-sm">
          <thead class="bg-muted/50 text-xs uppercase tracking-wide text-muted-foreground">
            <tr>
              <th class="px-4 py-3">ID</th>
              {#each fields[active] as field (field.key)}
                <th class="px-4 py-3">{field.label}</th>
              {/each}
              <th class="px-4 py-3 text-right">Actions</th>
            </tr>
          </thead>
          <tbody>
            {#each rows[active] as row (row.id)}
              <tr class="border-t hover:bg-muted/30">
                <td class="px-4 py-3 font-mono text-xs">{row.id}</td>
                {#each fields[active] as field (field.key)}
                  <td class="max-w-56 truncate px-4 py-3" title={display(row[field.key])}>{display(row[field.key])}</td>
                {/each}
                <td class="px-4 py-3">
                  <div class="flex justify-end gap-2">
                    <Button size="sm" variant="outline" onclick={() => openEdit(row)}>Edit</Button>
                    <Button size="sm" variant="destructive" onclick={() => remove(row)} disabled={busy}>Delete</Button>
                  </div>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </section>
</main>
