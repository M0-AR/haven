# haven-sdk (Python)

Zero-dependency Python client for the Haven data residency vault. Python 3.9+.

```bash
pip install ./sdk/python
# or from PyPI once published: pip install haven-sdk
```

```python
from haven import HavenClient, HavenError

haven = HavenClient(token="boot_...", base_url="http://127.0.0.1:8080")

found = haven.detect("Email sarah@example.com from Dubai")
print([m["type"] for m in found["matches"]])

redacted = haven.tokenize_text("Email sarah@example.com", subject_ref="cust_1042")
print(redacted["text"])  # Email tok_email_d_...

revealed = haven.reveal(redacted["matches"][0]["token"], "support_ticket_1042")
```

## Data subjects

```python
record = haven.subject("cust_1042")
export = haven.subject("cust_1042")  # use the HTTP export endpoint for a file
haven.erase_subject("cust_1042")
```

## Logs

```python
result = haven.redact_logs(
    ["user sarah@example.com called +971 50 123 4567"],
    subject_ref="cust_1042",
)
print(result["lines"][0])
```

## AI gateway

```python
completion = haven.ai_chat({
    "model": "gpt-4o-mini",
    "messages": [{"role": "user", "content": "Summarize this ticket for sarah@example.com"}],
})

for delta in haven.ai_chat_stream({
    "model": "gpt-4o-mini",
    "messages": [{"role": "user", "content": "Summarize this ticket for sarah@example.com"}],
}):
    print(delta, end="")
```

## Methods

`detect`, `tokenize`, `tokenize_text`, `reveal`, `values`, `subject`, `erase_subject`, `audit`, `verify_audit`, `checkpoint`, `policies`, `create_policy`, `delete_policy`, `simulate`, `redact_logs`, `create_flow`, `keys`, `create_key`, `revoke_key`, `ai_chat`, `ai_chat_stream`.

## Notes

- `start` / `end` offsets are **UTF-8 byte offsets**.
- Non-2xx responses raise `HavenError` with `status` and `body`.
- Default timeout is 30 seconds.

## Build

```bash
python3 -m build
```
