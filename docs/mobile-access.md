# Mobile Access — Setup Guide

*Forge Terminal offers two ways to reach your workshop from a phone,
tablet, or laptop under one **Connection Setup** flow. This document
walks through each option and explains when to pick what.*

> The Cloudflare tunnels (Named Tunnel and Quick Tunnel) were removed.
> Use Tailscale to reach Forge from outside your network.

## The two access modes

| Mode | Stability | Setup effort | Best for |
|---|---|---|---|
| **Tailscale Funnel** | 🟢 Stable Magic DNS name | Install Tailscale + enable Funnel | Reaching Forge from anywhere |
| **LAN** | 🟢 Only on your Wi-Fi | Zero | Same network as the machine |

Forge exposes a health-ranked list of both at `GET /api/tunnel/options`.

## Recommended: Tailscale

If you run Tailscale on your workshop machine and the companion device:

1. `tailscale up` on the host.
2. `tailscale funnel --bg --https=443 http://localhost:8333` (or
   whichever port Forge is bound to).
3. Forge auto-detects the `Self.DNSName` and surfaces it under
   **Connection Setup → Tailscale**.

Tailscale Funnel is free for personal use with caps on total data. For
a Forge Terminal doing occasional companion notifications, you'll never
hit them.

## Fallback: LAN

When Tailscale isn't available, Forge prints the LAN URL in the startup
banner and the dashboard. Use it when your phone is on the same Wi-Fi as
the workshop machine.

## Switching between modes

The frontend Connection Setup card shows **every** mode with a live
health state. To override the ranker's pick:

1. Open **Advanced settings → Connection mode** in the Forge Companion card.
2. Click **Make default** next to a mode.
3. Forge writes your choice to `~/.forge/tunnel/preference.json` and
   future sessions honour it unless that mode drops out of
   `Healthy`/`Configured`.

To clear your preference and go back to auto-pick, click **Clear
preference**.

## The companion deep-link QR

The QR code on the Forge dashboard encodes a deep link like:

```
https://mypc.tail1234.ts.net/companion/#forge=https%3A%2F%2Fmypc.tail1234.ts.net&token=xyz
```

The `#` makes the rest a hash fragment — the token **never** reaches
the server as part of the URL path, so it won't appear in access logs
or proxy traces. Refreshing the companion in a browser keeps you
logged in; no re-scan needed.

## API reference

| Endpoint | Method | Purpose |
|---|---|---|
| `/api/tunnel/options` | GET | Ranked list of all modes + active + preference |
| `/api/tunnel/select` | POST | `{mode}` persist or clear user preference (`tailscale`, `lan`, or `""`) |
| `/api/tunnel/start` | POST | Enable Tailscale Funnel on Forge's port |
| `/api/tunnel/stop` | POST | Reset Tailscale Funnel |
| `/api/tunnel/status` | GET | Whether the funnel is running and its URL |

All endpoints require the server-wide auth token (same rules as every
other `/api/*` route).
