# API Sitemap — stellar-ip-ranges

[Vercel routing](vercel.json) sends `/badips` and single-name IP and domain feeds to the read-only AWS origin at the same path. Only published snapshots are available. A missing or unpublished feed returns 404. Keep firewalls on `https://ip.stellar.tech`.

Reserved names remain on [the Go handler](api/index.go), including `/url/json`, `/ip/ipv4` and `/url/orion`. The Go handler also retains the bare prefixes and multi-segment filters. The Stellar/Orion, Crowdstrike, and Rapid7 routes accept slash-separated **filter tokens** parsed by `FilterScopes` in [lib/match.go](lib/match.go).

---

## Route prefixes

| Prefix | Handler | Source |
|---|---|---|
| `/rapid7*` | `Rapid7Handler` | [lib/handlers.go:80](lib/handlers.go#L80) |
| `/crowdstrike*` | `CrowdstrikeHandler` | [lib/handlers.go:53](lib/handlers.go#L53) |
| `/geofeed*` | `GeofeedHandler` | [lib/handlers.go:38](lib/handlers.go#L38) |
| `/badips` | Published Bad IPs feed |
| `/ip/<slug>` | Published IP feed, except reserved names |
| `/url/<slug>` | Published domain feed, except reserved names |
| `/*` (everything else) | `BaseHandler` — Stellar/Orion data | [lib/handlers.go:11](lib/handlers.go#L11) |

---

## Filter tokens

Defined in [constants/path.go](constants/path.go). Tokens can appear in any order, separated by `/`.

| Token | Effect |
|---|---|
| `json` | Return JSON instead of plain text |
| `ipv4` | IPv4 ranges only |
| `ipv6` | IPv6 ranges only |
| `dual` | Both IPv4 and IPv6 (default when neither is specified) |
| `url` | Return domains instead of IPs |
| `stellar` | Scope filter — Stellar Corp only *(BaseHandler only)* |
| `orion` | Scope filter — Stellar Orion only *(BaseHandler only)* |

---

## Effective endpoints

### Base (`/*`) — Stellar + Orion ranges

| URL | Returns |
|---|---|
| `/` | All IPv4 + IPv6 (text) |
| `/json` | All IPv4 + IPv6 (JSON) |
| `/ipv4` | IPv4 only (text) |
| `/ipv6` | IPv6 only (text) |
| `/dual` | Both families (text) |
| `/url` | Domains list (text) |
| `/stellar` | Stellar Corp scope, both families |
| `/orion` | Orion scope, both families |
| `/stellar/ipv6/json` | Example — Stellar Corp IPv6 as JSON |
| `/orion/url/json` | Example — Orion domains as JSON |

Any combination of tokens is valid.

### Crowdstrike (`/crowdstrike*`)

Scope filters (`stellar`, `orion`) are ignored — Crowdstrike data is a single dataset.

| URL | Returns |
|---|---|
| `/crowdstrike` | CS IPv4 + IPv6 (text) |
| `/crowdstrike/json` | CS IPv4 + IPv6 (JSON) |
| `/crowdstrike/ipv4` | CS IPv4 only |
| `/crowdstrike/ipv6` | CS IPv6 only |
| `/crowdstrike/dual` | Both families |
| `/crowdstrike/url` | CS domains |
| Append `/json` to any of the above | JSON variant |

### Rapid7 (`/rapid7*`)

Mirrors Crowdstrike.

| URL | Returns |
|---|---|
| `/rapid7` | R7 IPv4 + IPv6 (text) |
| `/rapid7/json` | R7 IPv4 + IPv6 (JSON) |
| `/rapid7/ipv4` | R7 IPv4 only |
| `/rapid7/ipv6` | R7 IPv6 only |
| `/rapid7/dual` | Both families |
| `/rapid7/url` | R7 domains |
| Append `/json` to any of the above | JSON variant |

### Plain-text lists

These five managed paths return plain text with one entry per line. Use the staff portal to save, review and publish edits. Publishing a new feed creates a live URL under `/ip/` or `/url/` without a code change. Valid names contain up to 64 lowercase letters and digits separated by optional single hyphens. Keep the reserved names in the rewrite aligned with the portal.

The Go lists are retained as a pre-migration snapshot. Before reverting a rewrite, compare its Go list against the current publication to avoid reintroducing stale entries.

| URL | Returns |
|---|---|
| `/ip/gotoassist` | GoToAssist IPv4 addresses and CIDR ranges |
| `/url/gotoassist` | GoToAssist domain patterns and hostnames |
| `/ip/ninja` | NinjaOne Remote IPv4 addresses for NC-1 through NC-8 in `us-west-2` |
| `/url/ninja` | NinjaOne wildcard domains and Remote hostnames for NC-1 through NC-8 in `us-west-2` |
| `/badips` | IPv4 blocklist |

### Geofeed (`/geofeed*`)

See [lib/handlers.go:38](lib/handlers.go#L38). Does not accept filter tokens — only suffix variants.

| URL | Returns |
|---|---|
| `/geofeed` | CSV body served as `text/plain` |
| `/geofeed.csv` | CSV download (`stellar-geofeed.csv`) |
| `/geofeed.txt` | Same CSV as `.txt` download |

---

## Response contract

- **Text** — newline-joined CIDRs/domains via `List.Text()`
- **JSON** — `{ "ipv4": [...], "ipv6": [...], "url": [...] }`; only keys for requested types are included ([lib/match.go:146](lib/match.go#L146))
- **No match in the Go handler** — `400` with `"no matching parameters"` (text) or `{"error": "no matching parameters"}` (JSON)
- **CORS** — `*` for all origins, all standard methods ([api/index.go:17-21](api/index.go#L17-L21))
