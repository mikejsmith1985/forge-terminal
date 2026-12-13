# Forge Companion

**Forge Companion** is a mobile app (PWA) that lets you view and control your Forge Terminal
sessions from any phone — no app store required, just scan a QR code.

---

## What you need

- **Forge Terminal v7.6.0+** running on your desktop
- **Tailscale** on your PC and your phone so your phone can reach your computer (free — see Step 1 below)
- **Mobile access turned on** (a free switch on the Forge Companion card in the sidebar)

---

## Quick Start — 5 easy steps

### Step 1 — Connect your phone to your PC

Both your PC and phone must be on the same Tailscale network (tailnet).

1. Open the Tailscale app on your PC and copy your machine's IP address — it looks like `100.x.x.x`.
2. Your Forge URL will be: `http://100.x.x.x:3005`

That's it. No extra software needed — skip to Step 2.

> **Tip:** If you have Tailscale MagicDNS enabled, you can also use your hostname:
> `http://your-machine-name:3005`

---

### Step 2 — Enable mobile access

Click the **Forge Companion** card in the Forge sidebar and click **Enable Mobile Access**.

---

### Step 3 — Paste your Forge URL

Paste the URL from Step 1 into the **"Your public Forge URL"** box in the card.

---

### Step 4 — Scan the QR code

Point your phone camera at the QR code that appears. It opens the Forge Companion app
automatically — no typing needed.

---

### Step 5 — Tap Connect

Tap **Connect** in the app. Your terminal sessions appear on screen. You're done! 🎉

---

## Add to home screen (recommended)

For the best experience, save it like a real app:

**iPhone (Safari):** Tap the Share button → **Add to Home Screen**  
**Android (Chrome):** Tap the menu (⋮) → **Add to Home Screen** or **Install App**

---

## Troubleshooting

**"Could not reach Forge" (Tailscale)** — Make sure both your PC and phone are on the same tailnet and Tailscale is running on both. Try opening `http://100.x.x.x:3005` in your phone's browser to confirm connectivity before scanning the QR.

**"Invalid token"** — Click the Forge Companion card in the sidebar and tap **Copy** next to the Mobile Token. Paste it manually in the app's token field.

**Blank screen after connecting** — Go back to the Sessions list and tap Refresh.

---

## Self-hosting the companion app

The companion is a single HTML file with no build step. Starting with Forge Terminal v7.6.15,
the companion is **bundled inside the Forge Terminal binary** and served automatically at
`http://<your-forge-url>/companion/` — no external hosting required.

To self-host on a separate server, copy `index.html`, `manifest.json`, and `sw.js` to any
static web host (GitHub Pages, Netlify, etc.) and enter that URL in the
**Advanced settings** section of the Forge Companion card.

---

## Security

- The mobile token only grants terminal read/write access — it cannot access your files or vault
- The token is stored in `~/.forge/mobile-token` on your desktop and in `localStorage` on your phone
- The QR deep-link passes credentials via URL fragment (`#token=...`) — never in HTTP requests

