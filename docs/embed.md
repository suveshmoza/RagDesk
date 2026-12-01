# Embed the chat widget

Customers add RagDesk to their own site with **one script tag**. There is no npm package to install for the common case.

## Operator steps

1. Sign in as an admin → **Embed**.
2. Add each customer-site origin to the allowlist (`https://docs.example.com`).
3. Create a token and click **Copy install snippet**.
4. Paste the snippet before `</body>` on that site.

The script URL is always your RagDesk host (`https://your-ragdesk.example/embed.js`). The floating bubble loads an iframe of `/embed` and asks via `POST /api/v1/public/queries` with the embed token.

## Snippet shape

```html
<!-- RagDesk chat widget -->
<script
  src="https://your-ragdesk.example/embed.js"
  data-token="rdk_…"
  data-mode="bubble"
  data-position="bottom-right"
  async
></script>
```

| Attribute       | Default        | Purpose                                           |
| --------------- | -------------- | ------------------------------------------------- |
| `data-token`    | required       | Embed token (`rdk_…`)                             |
| `data-mode`     | `bubble`       | `bubble` = launcher; `inline` = always-open panel |
| `data-position` | `bottom-right` | `bottom-right` or `bottom-left`                   |
| `data-target`   | —              | CSS selector for `inline` mode                    |
| `data-height`   | `560`          | Panel height in `inline` mode                     |
| `data-title`    | `Ask RagDesk`  | Accessible name                                   |

Host pages can call `RagDeskEmbed.open()`, `.close()`, or `.toggle()` after the script loads.

## Local preview

1. Allowlist includes `http://localhost:3000`.
2. After creating a token, click **Preview** (opens `/widget-demo.html?token=…`).

## Security notes

- Tokens are hashed at rest; the raw value is shown once.
- Org comes from the token only — never from a browser-supplied `org_id`.
- Parent origin must match the allowlist (`X-Embed-Parent-Origin`).
- Revoke a token in Admin → Embed to cut off a leaked script immediately.
