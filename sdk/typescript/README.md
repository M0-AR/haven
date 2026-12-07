# @havenhq/sdk

Zero-dependency TypeScript client for the Haven data residency vault. Node 18+ (global `fetch`).

```bash
# Not yet published to npm. Install from this repo:
npm install ../sdk/typescript
```

```ts
import { HavenClient, HavenError } from "@havenhq/sdk";

const haven = new HavenClient({
  baseUrl: "http://127.0.0.1:8080",
  token: process.env.HAVEN_TOKEN!,
});

const found = await haven.detect("Email sarah@example.com from Dubai");
console.log(found.matches.map((m) => m.type));

const redacted = await haven.tokenizeText("Email sarah@example.com", {
  subjectRef: "cust_1042",
});
console.log(redacted.text); // Email tok_email_d_...

const revealed = await haven.reveal(redacted.matches[0].token, "support_ticket_1042");
```

## AI gateway

```ts
const completion = await haven.aiChat({
  model: "gpt-4o-mini",
  messages: [{ role: "user", content: "Summarize this ticket for sarah@example.com" }],
});

for await (const delta of haven.aiChatStream({
  model: "gpt-4o-mini",
  messages: [{ role: "user", content: "Summarize this ticket for sarah@example.com" }],
})) {
  process.stdout.write(delta);
}
```

## Methods

`detect`, `tokenize`, `tokenizeText`, `reveal`, `values`, `subject`, `eraseSubject`, `audit`, `verifyAudit`, `checkpoint`, `policies`, `createPolicy`, `deletePolicy`, `simulate`, `redactLogs`, `createFlow`, `keys`, `createKey`, `revokeKey`, `aiChat`, `aiChatStream`.

## Notes

- `Match.start` / `Match.end` are **UTF-8 byte offsets**. Use `Match.value` for display in JavaScript.
- All methods throw `HavenError` with `status` and parsed `body` on non-2xx responses.
- Default timeout is 30 seconds; configure with `timeoutMs`.

## Build

```bash
npm install
npm run build
```
