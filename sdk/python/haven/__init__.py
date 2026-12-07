"""Haven Python SDK: data residency vault + AI gateway."""

from __future__ import annotations

import json
import urllib.error
import urllib.parse
import urllib.request
from typing import Any, Dict, Iterable, Iterator, List, Optional


class HavenError(Exception):
    """Raised when the Haven API returns a non-2xx response."""

    def __init__(self, status: int, body: Any):
        self.status = status
        self.body = body
        if isinstance(body, dict):
            message = body.get("error") or str(body)
        else:
            message = str(body)
        super().__init__(f"Haven request failed ({status}): {message}")


class HavenClient:
    def __init__(
        self,
        token: str,
        base_url: str = "http://127.0.0.1:8080",
        timeout: float = 30.0,
    ):
        self.token = token
        self.base_url = base_url.rstrip("/")
        self.timeout = timeout

    def _request(self, method: str, path: str, payload: Optional[dict] = None) -> Any:
        data = None if payload is None else json.dumps(payload).encode("utf-8")
        headers = {"Authorization": f"Bearer {self.token}"}
        if data is not None:
            headers["Content-Type"] = "application/json"
        req = urllib.request.Request(
            self.base_url + path, data=data, headers=headers, method=method
        )
        try:
            with urllib.request.urlopen(req, timeout=self.timeout) as res:
                raw = res.read().decode("utf-8")
                return json.loads(raw) if raw else None
        except urllib.error.HTTPError as exc:
            raw = exc.read().decode("utf-8")
            try:
                body = json.loads(raw)
            except json.JSONDecodeError:
                body = raw
            raise HavenError(exc.code, body) from exc

    def detect(self, text: str, country: Optional[str] = None) -> Dict[str, Any]:
        return self._request("POST", "/v1/detect", {"text": text, "country": country})

    def tokenize(
        self,
        value: str,
        field: str,
        subject_ref: Optional[str] = None,
        country: Optional[str] = None,
    ) -> Dict[str, Any]:
        return self._request(
            "POST",
            "/v1/tokenize",
            {
                "value": value,
                "field": field,
                "subject_ref": subject_ref,
                "country": country,
            },
        )

    def tokenize_text(
        self,
        text: str,
        subject_ref: Optional[str] = None,
        country: Optional[str] = None,
    ) -> Dict[str, Any]:
        return self._request(
            "POST",
            "/v1/tokenize/text",
            {"text": text, "subject_ref": subject_ref, "country": country},
        )

    def reveal(self, token: str, purpose: str) -> Dict[str, Any]:
        return self._request("POST", "/v1/detokenize", {"token": token, "purpose": purpose})

    def values(self, subject_ref: Optional[str] = None) -> Dict[str, Any]:
        path = "/v1/values"
        if subject_ref:
            path += "?" + urllib.parse.urlencode({"subject_ref": subject_ref})
        return self._request("GET", path)

    def subject(self, ref: str) -> Dict[str, Any]:
        return self._request("GET", f"/v1/subjects/{urllib.parse.quote(ref, safe='')}")

    def erase_subject(self, ref: str) -> Dict[str, Any]:
        return self._request(
            "POST", f"/v1/subjects/{urllib.parse.quote(ref, safe='')}/erase"
        )

    def audit(self, limit: int = 100) -> Dict[str, Any]:
        return self._request("GET", f"/v1/audit?limit={int(limit)}")

    def verify_audit(self) -> Dict[str, Any]:
        return self._request("GET", "/v1/audit/verify")

    def checkpoint(self) -> Dict[str, Any]:
        return self._request("POST", "/v1/audit/checkpoint")

    def policies(self) -> Dict[str, Any]:
        return self._request("GET", "/v1/policies")

    def create_policy(self, policy: Dict[str, Any]) -> Dict[str, Any]:
        return self._request("POST", "/v1/policies", policy)

    def delete_policy(self, policy_id: str) -> Dict[str, Any]:
        return self._request(
            "DELETE", f"/v1/policies/{urllib.parse.quote(policy_id, safe='')}"
        )

    def simulate(
        self,
        action: str = "reveal",
        field: Optional[str] = None,
        role: Optional[str] = None,
        purpose: Optional[str] = None,
        ip: Optional[str] = None,
    ) -> Dict[str, Any]:
        return self._request(
            "POST",
            "/v1/policies/simulate",
            {
                "action": action,
                "field": field,
                "role": role,
                "purpose": purpose,
                "ip": ip,
            },
        )

    def keys(self) -> Dict[str, Any]:
        return self._request("GET", "/v1/keys")

    def create_key(self, name: str, role: str = "member") -> Dict[str, Any]:
        return self._request("POST", "/v1/keys", {"name": name, "role": role})

    def revoke_key(self, key_id: str) -> Dict[str, Any]:
        return self._request(
            "DELETE", f"/v1/keys/{urllib.parse.quote(key_id, safe='')}"
        )

    def redact_logs(
        self,
        lines: Iterable[str],
        subject_ref: Optional[str] = None,
        country: Optional[str] = None,
    ) -> Dict[str, Any]:
        return self._request(
            "POST",
            "/v1/logs/redact",
            {
                "lines": list(lines),
                "subject_ref": subject_ref,
                "country": country,
            },
        )

    def create_flow(
        self, name: str, source: str, destination: str, status: str = "unknown"
    ) -> Dict[str, Any]:
        return self._request(
            "POST",
            "/v1/flows",
            {
                "name": name,
                "source": source,
                "destination": destination,
                "status": status,
            },
        )

    def ai_chat(self, body: Dict[str, Any]) -> Dict[str, Any]:
        return self._request("POST", "/v1/chat/completions", body)

    def ai_chat_stream(self, body: Dict[str, Any]) -> Iterator[str]:
        payload = dict(body)
        payload["stream"] = True
        data = json.dumps(payload).encode("utf-8")
        req = urllib.request.Request(
            self.base_url + "/v1/chat/completions",
            data=data,
            headers={
                "Authorization": f"Bearer {self.token}",
                "Content-Type": "application/json",
            },
            method="POST",
        )
        try:
            with urllib.request.urlopen(req, timeout=self.timeout) as res:
                for raw in res:
                    line = raw.decode("utf-8").strip()
                    if not line.startswith("data:"):
                        continue
                    chunk = line[5:].strip()
                    if chunk == "[DONE]":
                        return
                    try:
                        event = json.loads(chunk)
                    except json.JSONDecodeError:
                        continue
                    delta = (
                        event.get("choices", [{}])[0].get("delta", {}).get("content")
                    )
                    if delta:
                        yield delta
        except urllib.error.HTTPError as exc:
            raw = exc.read().decode("utf-8")
            raise HavenError(exc.code, raw) from exc


__all__ = ["HavenClient", "HavenError"]
