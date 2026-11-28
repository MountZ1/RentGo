<script lang="ts">
  import { page } from "$app/state";
  import { onMount } from "svelte";
  import {
    Bell,
    CarFront,
    ChevronDown,
    ChevronRight,
    Database,
    LayoutDashboard,
    LogOut,
    Plus,
    RefreshCw,
    Warehouse,
    Wrench,
  } from "@lucide/svelte";
  import type { Component } from "svelte";
  import { Badge } from "./lib/components/ui/badge";
  import * as Breadcrumb from "./lib/components/ui/breadcrumb";
  import { Button } from "./lib/components/ui/button";
  import * as Card from "./lib/components/ui/card";
  import * as DropdownMenu from "./lib/components/ui/dropdown-menu";
  import { Input } from "./lib/components/ui/input";
  import { Label } from "./lib/components/ui/label";
  import * as Select from "./lib/components/ui/select";
  import { Separator } from "./lib/components/ui/separator";
  import * as Sidebar from "./lib/components/ui/sidebar";
  import * as Table from "./lib/components/ui/table";
  import { Textarea } from "./lib/components/ui/textarea";

  type Resource = "garages" | "fleets" | "service-schedules";
  type PageMode = "dashboard" | "list" | "create" | "edit";
  type Field = {
    key: string;
    label: string;
    type?: string;
    required?: boolean;
    options?: string[];
  };
  type RecordItem = Record<string, unknown>;
  type MenuChild = { label: string; path: string; resource: Resource };
  type MenuItem = {
    label: string;
    icon: Component;
    path?: string;
    children?: MenuChild[];
  };
  type Route = { mode: PageMode; resource?: Resource; id?: number };

  const menuItems: MenuItem[] = [
    { label: "Dashboard", icon: LayoutDashboard, path: "/auth" },
    {
      label: "Master Data",
      icon: Database,
      children: [{ label: "Garages", path: "/auth/master-data/garages", resource: "garages" }],
    },
    {
      label: "Fleets",
      icon: CarFront,
      children: [
        { label: "Fleet", path: "/auth/fleets", resource: "fleets" },
        {
          label: "Service Schedules",
          path: "/auth/fleets/service-schedules",
          resource: "service-schedules",
        },
      ],
    },
  ];

  const resources: { key: Resource; label: string; singular: string }[] = [
    { key: "garages", label: "Garages", singular: "Garage" },
    { key: "fleets", label: "Fleets", singular: "Fleet" },
    { key: "service-schedules", label: "Service Schedules", singular: "Service Schedule" },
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
  const resourcePaths: Record<Resource, string> = {
    garages: "/auth/master-data/garages",
    fleets: "/auth/fleets",
    "service-schedules": "/auth/fleets/service-schedules",
  };
  const initialPath = page.url.pathname;
  const initialRoute = resolveRoute(initialPath);
  let active: Resource = initialRoute?.resource ?? "garages";
  let pathname = initialPath;
  let pageMode: PageMode = initialRoute?.mode ?? "dashboard";
  let isSignedOut = initialPath === "/login";
  let sidebarOpen = true;
  let expandedGroups: Record<string, boolean> = {};
  let rows: Record<Resource, RecordItem[]> = {
    garages: [],
    fleets: [],
    "service-schedules": [],
  };
  let form: Record<string, string> = initialRoute?.mode === "create" ? createFormValues() : {};
  let editingID: number | null = initialRoute?.id ?? null;
  let busy = false;
  let errorMessage = "";
  let successMessage = "";

  const activeResource = () => resources.find(({ key }) => key === active);
  const activeMenuChild = () =>
    menuItems.flatMap((item) => item.children ?? []).find((child) => child.resource === active);
  const pageTitle = () => {
    if (pageMode === "dashboard") return "Dashboard";
    if (pageMode === "create") return `Add ${activeResource()?.singular}`;
    if (pageMode === "edit") return `Edit ${activeResource()?.singular}`;
    return activeMenuChild()?.label ?? activeResource()?.label ?? "";
  };
  const parentMenuLabel = () => active === "garages" ? "Master Data" : "Fleets";

  onMount(async () => {
    if (window.location.pathname === "/login") {
      isSignedOut = true;
      return;
    }
    applyRoute(window.location.pathname, true);
    await refresh();
    if (pageMode === "edit") loadEditForm();
  });

  function resolveRoute(path: string): Route | null {
    if (path === "/auth") return { mode: "dashboard" };
    for (const resource of Object.keys(resourcePaths) as Resource[]) {
      const base = resourcePaths[resource];
      if (path === base) return { mode: "list", resource };
      if (path === `${base}/new`) return { mode: "create", resource };
      const editMatch = path.match(new RegExp(`^${base}/(\\d+)/edit$`));
      if (editMatch) return { mode: "edit", resource, id: Number(editMatch[1]) };
    }
    return null;
  }

  function applyRoute(path: string, replaceInvalid = false) {
    let route = resolveRoute(path);
    if (!route) {
      route = { mode: "dashboard" };
      path = "/auth";
      if (replaceInvalid) window.history.replaceState({}, "", path);
    }
    pathname = path;
    pageMode = route.mode;
    if (route.resource) active = route.resource;
    editingID = route.id ?? null;
    form = route.mode === "create" ? createFormValues() : {};
    errorMessage = "";
    successMessage = "";
    if (route.mode === "edit") loadEditForm();
  }

  function handlePopState() {
    if (window.location.pathname === "/login") {
      isSignedOut = true;
      pathname = "/login";
      return;
    }
    isSignedOut = false;
    applyRoute(window.location.pathname, true);
  }

  function navigate(path: string) {
    window.history.pushState({}, "", path);
    applyRoute(path);
  }

  function toggleGroup(label: string) {
    expandedGroups = { ...expandedGroups, [label]: !(expandedGroups[label] ?? true) };
  }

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

  function createFormValues(): Record<string, string> {
    return Object.fromEntries(fields[active].map(({ key, options }) => [
      key,
      key === "status" ? (active === "service-schedules" ? "scheduled" : "active") : options?.[0] ?? "",
    ]));
  }

  function selectResource(resource: Resource) {
    navigate(resourcePaths[resource]);
  }

  function openCreate() {
    navigate(`${resourcePaths[active]}/new`);
  }

  function openEdit(row: RecordItem) {
    navigate(`${resourcePaths[active]}/${row.id}/edit`);
  }

  function loadEditForm() {
    if (pageMode !== "edit" || editingID === null) return;
    const row = rows[active].find((item) => Number(item.id) === editingID);
    if (!row) {
      errorMessage = `${activeResource()?.singular} #${editingID} was not found.`;
      return;
    }
    form = Object.fromEntries(fields[active].map(({ key, type }) => {
      const value = row[key];
      if (key === "photos" && Array.isArray(value)) return [key, value.join(", ")];
      if (type === "date" && typeof value === "string") return [key, value.slice(0, 10)];
      return [key, value == null ? "" : String(value)];
    }));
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
    const missingField = fields[active].find(({ key, required }) => required && !form[key]?.trim());
    if (missingField) {
      errorMessage = `${missingField.label} is required.`;
      return;
    }
    busy = true;
    errorMessage = "";
    successMessage = "";
    try {
      const isEditing = pageMode === "edit" && editingID !== null;
      const path = isEditing ? `/${active}/${editingID}` : `/${active}`;
      await request(path, { method: isEditing ? "PUT" : "POST", body: JSON.stringify(makePayload()) });
      navigate(resourcePaths[active]);
      successMessage = isEditing ? "Record updated." : "Record created.";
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

  function statusVariant(value: unknown): "default" | "secondary" | "destructive" | "outline" {
    if (value === "active" || value === "completed") return "default";
    if (value === "maintenance" || value === "in_progress") return "secondary";
    if (value === "inactive" || value === "cancelled") return "outline";
    return "secondary";
  }

  function logout() {
    for (const key of ["access_token", "auth_token", "rentgo_access_token"]) {
      localStorage.removeItem(key);
      sessionStorage.removeItem(key);
    }
    window.history.pushState({}, "", "/login");
    pathname = "/login";
    isSignedOut = true;
  }

  function display(value: unknown): string {
    if (value == null || value === "") return "—";
    if (Array.isArray(value)) return value.join(", ") || "—";
    if (typeof value === "object") return JSON.stringify(value);
    return String(value);
  }
</script>

<svelte:window onpopstate={handlePopState} />

<svelte:head>
  <title>{pageTitle()} | RentGo Admin</title>
  <meta name="description" content="Manage RentGo garages, fleets, and vehicle service schedules." />
</svelte:head>

{#if isSignedOut}
  <main class="signed-out-screen">
    <Card.Root class="w-full max-w-md">
      <Card.Header>
        <Card.Title>You have been signed out</Card.Title>
        <Card.Description>Your local session tokens have been cleared. Sign-in is not configured in this frontend yet.</Card.Description>
      </Card.Header>
    </Card.Root>
  </main>
{:else}
  <Sidebar.Provider bind:open={sidebarOpen} class="admin-shell">
    <Sidebar.Root collapsible="icon" class="rentgo-sidebar">
      <Sidebar.Header class="sidebar-brand">
        <a href="/auth" class="brand-link" onclick={(event) => { event.preventDefault(); navigate("/auth"); }}>
          <span class="brand-mark">R</span>
          <span class="brand-copy group-data-[collapsible=icon]:hidden"><strong>RentGo</strong><small>ADMIN CONSOLE</small></span>
        </a>
      </Sidebar.Header>

      <Sidebar.Content>
        <Sidebar.Group>
          <Sidebar.GroupLabel>WORKSPACE</Sidebar.GroupLabel>
          <Sidebar.Menu>
            {#each menuItems as item (item.label)}
              {@const Icon = item.icon}
              <Sidebar.MenuItem>
                {#if item.path}
                  <Sidebar.MenuButton
                    isActive={pathname === item.path}
                    tooltipContent={item.label}
                    onclick={() => navigate(item.path!)}
                  >
                    <Icon /><span>{item.label}</span>
                  </Sidebar.MenuButton>
                {:else}
                  <Sidebar.MenuButton
                    isActive={pageMode !== "dashboard" && item.children?.some((child) => child.resource === active)}
                    tooltipContent={item.label}
                    aria-expanded={expandedGroups[item.label] ?? true}
                    onclick={() => toggleGroup(item.label)}
                  >
                    <Icon /><span>{item.label}</span>
                    {#if (expandedGroups[item.label] ?? true)}<ChevronDown class="ml-auto" size={15} />{:else}<ChevronRight class="ml-auto" size={15} />{/if}
                  </Sidebar.MenuButton>
                  {#if (expandedGroups[item.label] ?? true)}
                    <Sidebar.MenuSub>
                      {#each item.children ?? [] as child (child.path)}
                        <Sidebar.MenuSubItem>
                          <Sidebar.MenuSubButton
                            href={child.path}
                            isActive={pageMode !== "dashboard" && active === child.resource}
                            aria-current={pageMode !== "dashboard" && active === child.resource ? "page" : undefined}
                            onclick={(event) => { event.preventDefault(); selectResource(child.resource); }}
                          >
                            {child.label}
                          </Sidebar.MenuSubButton>
                        </Sidebar.MenuSubItem>
                      {/each}
                    </Sidebar.MenuSub>
                  {/if}
                {/if}
              </Sidebar.MenuItem>
            {/each}
          </Sidebar.Menu>
        </Sidebar.Group>
      </Sidebar.Content>

      <Sidebar.Footer>
        <Sidebar.Menu>
          <Sidebar.MenuItem>
            <Sidebar.MenuButton size="lg" tooltipContent="Administrator">
              <span class="user-avatar">AD</span>
              <span class="user-details group-data-[collapsible=icon]:hidden"><strong>Administrator</strong><small>Workspace admin</small></span>
            </Sidebar.MenuButton>
          </Sidebar.MenuItem>
        </Sidebar.Menu>
      </Sidebar.Footer>
    </Sidebar.Root>

    <Sidebar.Inset class="main-column">
      <header class="topbar">
        <div class="topbar-left">
          <Sidebar.Trigger class="sidebar-topbar-trigger" aria-label="Toggle sidebar" />
          <div class="topbar-heading">
            <h1 class="topbar-title">{pageTitle()}</h1>
            <Breadcrumb.Root>
              <Breadcrumb.List>
                <Breadcrumb.Item>
                  <Breadcrumb.Link href="/auth" onclick={(event) => { event.preventDefault(); navigate("/auth"); }}>Home</Breadcrumb.Link>
                </Breadcrumb.Item>
                {#if pageMode !== "dashboard"}
                  <Breadcrumb.Separator />
                  <Breadcrumb.Item>
                    <span>{parentMenuLabel()}</span>
                  </Breadcrumb.Item>
                  <Breadcrumb.Separator />
                  <Breadcrumb.Item>
                    {#if pageMode === "list"}
                      <Breadcrumb.Page>{activeMenuChild()?.label}</Breadcrumb.Page>
                    {:else}
                      <Breadcrumb.Link href={resourcePaths[active]} onclick={(event) => { event.preventDefault(); navigate(resourcePaths[active]); }}>
                        {activeMenuChild()?.label}
                      </Breadcrumb.Link>
                    {/if}
                  </Breadcrumb.Item>
                  {#if pageMode !== "list"}
                    <Breadcrumb.Separator />
                    <Breadcrumb.Item><Breadcrumb.Page>{pageTitle()}</Breadcrumb.Page></Breadcrumb.Item>
                  {/if}
                {:else}
                  <Breadcrumb.Separator />
                  <Breadcrumb.Item><Breadcrumb.Page>Dashboard</Breadcrumb.Page></Breadcrumb.Item>
                {/if}
              </Breadcrumb.List>
            </Breadcrumb.Root>
          </div>
        </div>
        <div class="topbar-actions">
          <Button class="icon-action" variant="ghost" size="icon-sm" aria-label="Notifications"><Bell size={18} /></Button>
          <Separator orientation="vertical" class="topbar-divider" />
          <DropdownMenu.Root>
            <DropdownMenu.Trigger class="profile-trigger">
              <span class="user-avatar small">AD</span><span class="topbar-username">Admin</span><ChevronDown size={14} />
            </DropdownMenu.Trigger>
            <DropdownMenu.Content align="end" class="w-56">
              <DropdownMenu.Label class="profile-menu-label">
                <span class="user-avatar small">AD</span><span><strong>Administrator</strong><small>Workspace admin</small></span>
              </DropdownMenu.Label>
              <DropdownMenu.Separator />
              <DropdownMenu.Item variant="destructive" onSelect={logout}><LogOut size={16} />Logout</DropdownMenu.Item>
            </DropdownMenu.Content>
          </DropdownMenu.Root>
        </div>
      </header>

      <div class="page-content">
        {#if errorMessage}<p class="form-error" role="alert">{errorMessage}</p>{/if}
        {#if successMessage}<p class="form-success" role="status">{successMessage}</p>{/if}

        {#if pageMode === "dashboard"}
          <div class="dashboard-grid">
            {#each resources as resource (resource.key)}
              {@const Icon = resource.key === "garages" ? Warehouse : resource.key === "fleets" ? CarFront : Wrench}
              <button class="dashboard-link" onclick={() => selectResource(resource.key)}>
                <Card.Root>
                  <Card.Header>
                    <Icon size={19} class="dashboard-icon" />
                    <Card.Title>{resource.label}</Card.Title>
                  </Card.Header>
                  <Card.Content><span class="dashboard-count">{rows[resource.key].length}</span><span class="dashboard-open">Open <ChevronRight size={14} /></span></Card.Content>
                </Card.Root>
              </button>
            {/each}
          </div>
        {:else if pageMode === "list"}
          <div class="list-toolbar">
            <Button variant="outline" onclick={refresh} disabled={busy}>
              <RefreshCw size={15} class={busy ? "spin" : ""} /> Refresh
            </Button>
            <Button onclick={openCreate}><Plus size={16} /> Add {activeResource()?.singular}</Button>
          </div>
          <Card.Root class="table-card">
            <Card.Content class="table-card-content">
              {#if busy && rows[active].length === 0}
                <div class="table-state">Loading records...</div>
              {:else if rows[active].length === 0}
                <div class="table-state">
                  <p>No {activeResource()?.label.toLowerCase()} found.</p>
                </div>
              {:else}
                <Table.Root>
                  <Table.Header>
                    <Table.Row>
                      <Table.Head>ID</Table.Head>
                      {#each fields[active] as field (field.key)}<Table.Head>{field.label}</Table.Head>{/each}
                      <Table.Head class="text-right">Actions</Table.Head>
                    </Table.Row>
                  </Table.Header>
                  <Table.Body>
                    {#each rows[active] as row (row.id)}
                      <Table.Row>
                        <Table.Cell class="font-mono text-xs text-muted-foreground">#{row.id}</Table.Cell>
                        {#each fields[active] as field (field.key)}
                          <Table.Cell class="max-w-64 truncate" title={display(row[field.key])}>
                            {#if field.key === "status"}
                              <Badge variant={statusVariant(row[field.key])}>{display(row[field.key])}</Badge>
                            {:else}
                              {display(row[field.key])}
                            {/if}
                          </Table.Cell>
                        {/each}
                        <Table.Cell class="text-right">
                          <div class="row-actions">
                            <Button size="sm" variant="outline" onclick={() => openEdit(row)}>Edit</Button>
                            <Button size="sm" variant="destructive" onclick={() => remove(row)} disabled={busy}>Delete</Button>
                          </div>
                        </Table.Cell>
                      </Table.Row>
                    {/each}
                  </Table.Body>
                </Table.Root>
              {/if}
            </Card.Content>
          </Card.Root>
        {:else}
          <div class="form-page-heading">
            <h1>{pageTitle()}</h1>
            <p>{pageMode === "create" ? `Enter the details for this ${activeResource()?.singular.toLowerCase()}.` : `Update the details for this ${activeResource()?.singular.toLowerCase()}.`}</p>
          </div>
          <Card.Root class="form-card">
            <form onsubmit={save}>
              <Card.Content class="form-card-content">
                <div class="form-grid">
                  {#each fields[active] as field (field.key)}
                    {@const inputId = `${active}-${field.key}`}
                    <div class="form-field">
                      <Label for={inputId}>{field.label}{field.required ? " *" : ""}</Label>
                      {#if field.options}
                        <Select.Root
                          type="single"
                          value={form[field.key] ?? ""}
                          onValueChange={(value) => { if (typeof value === "string") form = { ...form, [field.key]: value }; }}
                        >
                          <Select.Trigger id={inputId} class="w-full" aria-required={field.required ?? false}>
                            <Select.Value placeholder={`Select ${field.label.toLowerCase()}`} />
                          </Select.Trigger>
                          <Select.Content>
                            {#each field.options as option (option)}
                              <Select.Item value={option} label={option}>{option}</Select.Item>
                            {/each}
                          </Select.Content>
                        </Select.Root>
                      {:else if ["description", "notes", "photos"].includes(field.key)}
                        <Textarea
                          id={inputId}
                          value={form[field.key] ?? ""}
                          required={field.required ?? false}
                          placeholder={field.key === "photos" ? "Enter comma-separated photo URLs" : undefined}
                          oninput={(event) => (form = { ...form, [field.key]: event.currentTarget.value })}
                        />
                      {:else}
                        <Input
                          id={inputId}
                          type={field.type ?? "text"}
                          value={form[field.key] ?? ""}
                          required={field.required ?? false}
                          step={field.type === "number" ? "any" : undefined}
                          oninput={(event) => (form = { ...form, [field.key]: event.currentTarget.value })}
                        />
                      {/if}
                    </div>
                  {/each}
                </div>
              </Card.Content>
              <Separator />
              <Card.Footer class="form-footer">
                <Button type="submit" disabled={busy}>{busy ? "Saving..." : pageMode === "create" ? "Create" : "Save changes"}</Button>
                <Button type="button" variant="outline" onclick={() => navigate(resourcePaths[active])}>Cancel</Button>
              </Card.Footer>
            </form>
          </Card.Root>
        {/if}
      </div>
    </Sidebar.Inset>
  </Sidebar.Provider>
{/if}
