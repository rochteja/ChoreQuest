# ChoreQuest

ChoreQuest is a self-hosted family dashboard for chores, points, rewards, shopping, to-dos, calendars, notes, and a chance wheel. It is designed for phones and shared touchscreens and can be installed as a progressive web app (PWA).

## Features

- **Chores and rewards:** assign chores to children, award points, and review reward claims.
- **Shopping:** multiple categorized lists, item editing, quantity controls, and a shopping mode.
- **To-dos:** priorities, due dates, editable items, and daily or weekly repeats.
- **Calendar:** all-day, timed, multi-day, and recurring events.
- **Notes:** Markdown preview, nested folders, tags, and search.
- **Chance wheel:** saved profiles with customizable options and colors.
- **Notifications:** per-device web push for due to-dos, calendar events, and shopping additions.
- **Themes:** choose Light, Dark, Ocean, Ocean Dark, Forest, or Forest Dark on each device.
- **Administration:** separate site and admin PINs, visible tabs, landing page, family message, backups, and database tools.

## Quick start with Docker Compose

Requirements: Docker with the Compose plugin. From the repository root, enter the `ChoreQuest` directory:

```sh
cd ChoreQuest
```

The supplied Compose file uses an **external** Docker network named `userbridge`. If it does not already exist, create it:

```sh
docker network create userbridge
```

Build the image and start the app:

```sh
docker build -t chorequest:latest .
docker compose up -d
```

The Compose file uses the local image with `pull_policy: never`; it has no `build` section, so `docker compose build` will not build the image. Open **http://localhost:8085** on the host, or use the host's address and port `8085` from another device on the network.

On a new database:

1. Unlock the app with the default **site PIN `0000`**.
2. Tap the person icon and enter the default **admin PIN `1234`**.
3. In **Admin → Settings**, change both PINs, then add children, chores, rewards, shopping lists, and categories as needed.

Use exactly four numeric digits for each PIN: the app's PIN pads submit after four digits. Do not expose a new installation with the default PINs. See [Access and security](#access-and-security).

The local HTTP address is useful for initial setup. For PWA push notifications, put the app behind an HTTPS reverse proxy with a certificate trusted by your devices.

## Manual build

Requirements: Go 1.22 or newer and a working C compiler for CGO and `go-sqlite3`. Run these commands from `ChoreQuest`:

```sh
CGO_ENABLED=1 go build -o chorequest .
TZ=America/Detroit DB_PATH=./chorequest.db ./chorequest
```

The server listens on port `8080` by default. The database directory must already exist and be writable. Templates and static assets are embedded in the compiled binary, so rebuild it after changing code or assets.

On Windows, with a compatible C compiler available on `PATH`, the equivalent PowerShell commands are:

```powershell
$env:CGO_ENABLED = "1"
go build -o chorequest.exe .
$env:TZ = "America/Detroit"
$env:DB_PATH = Join-Path (Get-Location) "chorequest.db"
.\chorequest.exe
```

## Configuration

| Variable | Application default | Compose value | Purpose |
|---|---|---|---|
| `PORT` | `8080` | `8080` | HTTP port inside the server/container. Compose maps host `8085` to container `8080`. |
| `DB_PATH` | `/data/chorequest.db` | `/data/chorequest.db` | SQLite database file. |
| `TZ` | System time zone | `America/Detroit` | Local time zone used by recurring chore and to-do resets. |

Change the host-side port in `compose.yaml` if `8085` is already in use. If changing the container `PORT`, also adjust the port mapping and the Dockerfile health check.

Push reminder times are fixed to **America/Detroit**, including daylight saving time, independently of `TZ`. Keeping `TZ=America/Detroit` aligns recurring resets with reminder dates.

## Using the app

### Chores and rewards

- **Chores:** each child's card shows assigned chores and points. Completing a chore awards its configured points.
- **Assignments:** choose one child, all children individually, or all children with the first completion winning.
- **Repeats:** daily chores reset at their configured time; weekly chores reset on their configured day and time. One-time chores deactivate after completion and can be reactivated by an administrator.
- **Rewards:** choose a child and claim an affordable reward. Points are deducted immediately; an administrator can approve the claim or deny it and refund the points.

### Shopping

An administrator creates lists and categories. Open a list to add items, adjust quantities, check items off, or use the pencil button to edit an item's name, quantity, or category. Category buttons can add the typed item directly to a category. **Clear checked** deletes checked items.

**Shop Mode** shows unchecked items in a larger, full-screen layout. Tap an item to check it off. **Keep Awake** requests the device's Screen Wake Lock when supported.

### To-dos

Add a to-do with an optional due date and priority. To-dos are grouped by priority, with completed items in a separate section. Use the pencil button to edit an item's text, priority, due date, and repeat settings; the date badge also opens the due-date/repeat controls. Daily and weekly repeating items with future due dates are hidden until their due date. A completed repeating item with a due date is reset after its due date passes.

**Clear done** deletes completed to-dos, including completed items hidden from the current view.

### Calendar

Create and edit events with optional descriptions, child assignments, icons, and colors. Events can be all-day or timed, span multiple days, and repeat daily, weekly, or monthly at a chosen interval with an optional end date. Tap a calendar day to see its events.

### Notes and chance wheel

Notes support Markdown preview, comma-separated tags, search, and nested folder paths such as `Home/Recipes`. Save changes in the editor.

The Chance tab supports multiple wheel profiles. Edit options and colors, then select **Save Changes**. At least two nonempty options are needed to spin.

### Confirming deletion

Delete and clear controls pulse red on the first tap. Tap again within three seconds to confirm.

### Device theme

Tap the theme button in the header to choose Light, Dark, Ocean, Ocean Dark, Forest, or Forest Dark. The choice is stored in this browser's local storage, so each device or browser can use its own theme. Clearing browser data removes the choice. A browser without a saved choice initially uses the default set in **Admin → Settings**.

## Administration and access

The **site PIN** unlocks the regular app and its API; the **admin PIN** unlocks the admin panel and administrative API. Anyone with site access can use and modify regular app content, including shopping, to-dos, calendar events, notes, and wheel profiles. Use a trusted network and appropriate additional access controls; the PINs are not individual user accounts.

Site sessions last up to 30 days. Admin sessions are held in server memory and do not survive a server restart. Changing the site PIN does not automatically revoke existing site sessions.

The admin panel contains:

| Section | Purpose |
|---|---|
| Dashboard | Overview of children, chores, and pending claims. |
| Kids | Manage profiles, points, and transaction history. |
| Chores | Manage assignments, points, and reset schedules. |
| Rewards and Reward Claims | Manage rewards and approve or deny claims. |
| Shopping | Manage lists and categories. |
| Recurring | Review recurring chores and to-dos. |
| Database | Download an SQL backup or run SQL queries. |
| Settings | Change PINs, app name, the default theme for new devices, family message, visible tabs, and landing page. |

At least one tab must remain visible. If the selected landing page is hidden, the app opens the first visible tab. The family message is a toast shown when the app opens; it is separate from push notifications.

### Access and security

- Change both default PINs before others can reach the app. Keep them to four numeric digits for the on-screen keypads.
- The app serves HTTP itself; configure HTTPS at a reverse proxy for encrypted remote access and push notifications. The supplied Compose file publishes port `8085` on the host, so restrict network access as appropriate.
- The database and SQL backups contain family data and settings, including PINs. Protect access to them. Raw database backups also contain push credentials and session data.
- The Database query tool can modify or delete data. Back up first and use it only when you understand the SQL.

## Install the PWA

- **Android:** open the HTTPS app in a supported browser such as Chrome and use its install or **Add to Home screen** menu.
- **iPhone/iPad:** in Safari, use **Share → Add to Home Screen** and open the installed app.
- **Desktop:** use the browser's install control when available.

The service worker caches the app shell and static assets; API requests still require the server. Offline changes are not queued. After deployment, reopen or reload the PWA if it is still showing an older version.

## Push notifications

Push requires HTTPS, a supported browser/device, a running server, and permission on **each device**. On iPhone and iPad, use iOS/iPadOS 16.4 or newer and enable notifications from the installed Home Screen app.

1. Open ChoreQuest and unlock it with the site PIN.
2. Tap the bell in the header and grant notification permission.
3. Repeat on each device that should receive notifications. Tap the bell again to disable notifications on that device.

| Event | Notification |
|---|---|
| Incomplete to-do with a due date | 9:00 AM on the due date. |
| Timed calendar event | 15 minutes before its start. |
| All-day event, or timed event without a start time | 9:00 AM on its start date. |
| Shopping item added | Sent to subscribed devices other than the adding device. |

Times are in **America/Detroit**. The server retries failed deliveries and discards queued notifications after 24 hours; provider and device settings can delay delivery. An item checked off or an event changed before a pending reminder is delivered may no longer be eligible.

If notifications do not arrive, check device/browser notification permission, HTTPS, the bell on that device, server uptime, and server logs. The server needs outbound HTTPS access to the relevant Apple, Google, or Mozilla push service. After restoring an SQL backup to a fresh database, enable notifications again on each device.

## Data and backups

Compose stores SQLite data in the `chorequest_data` named volume mounted at `/data`. The volume persists across ordinary container rebuilds and restarts.

### SQL backup and restore

1. In **Admin → Database**, select **Download Backup** and store the SQL file securely.
2. To restore, first back up the target database. Start the target app once so it creates its tables, then open **Admin → Database**.
3. Paste the backup file into the query box and run it. The backup replaces the included tables' contents, including settings and PINs.

The SQL export excludes site sessions, push keys, subscriptions, and queued deliveries. On a fresh database, devices must enable push notifications again. The export can contain sensitive family data and PINs.

SQLite uses write-ahead logging. Do not rely on copying only the live `chorequest.db` file: recent committed data may be in the WAL. For a full database/volume backup, use a SQLite-consistent backup method that accounts for the database and WAL, and secure it because it includes push credentials.

## Updating and troubleshooting

From `ChoreQuest`, rebuild the image after pulling changes and recreate the service:

```sh
git pull
docker build -t chorequest:latest .
docker compose up -d
```

Useful checks:

```sh
docker compose ps
docker compose logs --tail=100 chorequest
```

- **Network not found:** create the external `userbridge` network or adjust the Compose network configuration.
- **App does not load:** verify the host port mapping, container logs, and site PIN. `http://localhost:8085/api/site/check` should return JSON when the server is reachable.
- **Container reports unhealthy:** the Dockerfile health check requests `/api/settings` without a site session, but that endpoint is site-PIN protected. It can therefore report unhealthy even when the app is reachable; check the app and logs separately.
- **Old PWA assets:** rebuild and redeploy the server, then reopen or reload the installed app.

## Development

Run tests and static checks from `ChoreQuest`:

```sh
go test ./...
go vet ./...
```

SQLite integration tests need CGO and a C compiler; without them, those tests are skipped. The Docker build includes GCC.

| Path | Contents |
|---|---|
| `main.go` | Embedded assets, HTTP routes, and background workers. |
| `internal/db/` | SQLite schema and reset logic. |
| `internal/handlers/` | API handlers, calendar expansion, backup, and push delivery. |
| `internal/middleware/` | Site/admin access checks and request logging. |
| `internal/models/` | Shared Go data structures. |
| `templates/index.html` | Application shell. |
| `static/js/`, `static/css/` | Browser-side features and styling. |
| `static/icons/` | SVG icon artwork and PNG install/notification icons. |
| `static/sw.js`, `static/manifest.json` | Service worker and PWA manifest. |
| `Dockerfile`, `compose.yaml` | Container build and deployment. |

The icon artwork is `static/icons/icon.svg`. When changing it, export opaque 192×192 and 512×512 PNGs, keep the artwork within the central maskable safe area, and update the icon URL versions and service-worker cache version.

The app uses Go's standard HTTP server, SQLite via `mattn/go-sqlite3`, `webpush-go`, and vanilla JavaScript/CSS. A bundled API reference is available at `/static/docs.html`, with its OpenAPI document at `/static/openapi.json`; it does not cover every current endpoint. See `main.go` for the complete route list. API routes require a site session except for site authentication; admin routes also require an admin session.

## License

MIT. No separate license file is currently included in this repository.
