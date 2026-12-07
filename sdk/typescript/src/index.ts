export interface HavenOptions {
  baseUrl?: string;
  token: string;
  timeoutMs?: number;
}

export interface Match {
  type: string;
  value: string;
  start: number;
  end: number;
  confidence: number;
  country?: string;
}

export interface TokenizeResult {
  token: string;
  field: string;
  type: string;
  masked: string;
  created: boolean;
  subject_ref?: string;
}

export interface DetectResult {
  matches: Match[];
  count: number;
}

export interface TextMatch extends Match {
  token: string;
  masked: string;
  created: boolean;
}

export interface TokenizeTextResult {
  text: string;
  matches: TextMatch[];
  count: number;
}

export interface RevealResult {
  value: string;
  field: string;
  mask: string;
  decision: string;
}

export interface ValueRecord {
  id: string;
  token: string;
  field: string;
  subject_ref?: string;
  masked: string;
  created_at: string;
  erased_at?: string;
}

export interface Policy {
  id: string;
  name: string;
  roles: string[];
  actions: string[];
  fields?: string[];
  purposes?: string[];
  mask?: string;
  max_per_hour?: number;
  time_start?: string;
  time_end?: string;
  timezone?: string;
  networks?: string[];
}

export interface APIKeyRecord {
  id: string;
  tenant_id: string;
  name: string;
  role: string;
  created_at: string;
  revoked_at?: string;
}

export interface Decision {
  allow: boolean;
  mask: string;
  reason: string;
  rule_id?: string;
}

export interface AuditEvent {
  id: string;
  seq: number;
  ts: string;
  actor: string;
  action: string;
  subject_ref?: string;
  token?: string;
  decision: string;
  reason?: string;
  ip?: string;
  metadata?: string;
}

export class HavenError extends Error {
  readonly status: number;
  readonly body: unknown;

  constructor(status: number, message: string, body: unknown) {
    super(message);
    this.name = "HavenError";
    this.status = status;
    this.body = body;
  }
}

export class HavenClient {
  readonly baseUrl: string;
  private readonly token: string;
  private readonly timeoutMs: number;

  constructor(opts: HavenOptions) {
    this.baseUrl = (opts.baseUrl ?? "http://127.0.0.1:8080").replace(/\/+$/, "");
    this.token = opts.token;
    this.timeoutMs = opts.timeoutMs ?? 30_000;
  }

  private async request<T>(method: string, path: string, body?: unknown): Promise<T> {
    const res = await fetch(this.baseUrl + path, {
      method,
      headers: {
        "Authorization": `Bearer ${this.token}`,
        ...(body === undefined ? {} : { "Content-Type": "application/json" }),
      },
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: AbortSignal.timeout(this.timeoutMs),
    });
    const text = await res.text();
    let data: unknown = null;
    if (text) {
      try {
        data = JSON.parse(text);
      } catch {
        data = text;
      }
    }
    if (!res.ok) {
      const msg =
        data && typeof data === "object" && "error" in data
          ? String((data as { error: unknown }).error)
          : `Haven request failed (${res.status})`;
      throw new HavenError(res.status, msg, data);
    }
    return data as T;
  }

  detect(text: string, country?: string): Promise<DetectResult> {
    return this.request("POST", "/v1/detect", { text, country });
  }

  tokenize(
    value: string,
    field: string,
    opts: { subjectRef?: string; country?: string } = {},
  ): Promise<TokenizeResult> {
    return this.request("POST", "/v1/tokenize", {
      value,
      field,
      subject_ref: opts.subjectRef,
      country: opts.country,
    });
  }

  tokenizeText(
    text: string,
    opts: { subjectRef?: string; country?: string } = {},
  ): Promise<TokenizeTextResult> {
    return this.request("POST", "/v1/tokenize/text", {
      text,
      subject_ref: opts.subjectRef,
      country: opts.country,
    });
  }

  reveal(token: string, purpose: string): Promise<RevealResult> {
    return this.request("POST", "/v1/detokenize", { token, purpose });
  }

  values(subjectRef?: string): Promise<{ values: ValueRecord[]; count: number }> {
    const q = subjectRef ? `?subject_ref=${encodeURIComponent(subjectRef)}` : "";
    return this.request("GET", `/v1/values${q}`);
  }

  subject(ref: string) {
    return this.request("GET", `/v1/subjects/${encodeURIComponent(ref)}`);
  }

  eraseSubject(ref: string) {
    return this.request("POST", `/v1/subjects/${encodeURIComponent(ref)}/erase`);
  }

  audit(limit = 100): Promise<{ events: AuditEvent[]; count: number }> {
    return this.request("GET", `/v1/audit?limit=${limit}`);
  }

  verifyAudit() {
    return this.request("GET", "/v1/audit/verify");
  }

  checkpoint() {
    return this.request("POST", "/v1/audit/checkpoint");
  }

  policies(): Promise<{ policies: Policy[] }> {
    return this.request("GET", "/v1/policies");
  }

  createPolicy(policy: Partial<Policy>): Promise<Policy> {
    return this.request("POST", "/v1/policies", policy);
  }

  deletePolicy(id: string): Promise<void> {
    return this.request("DELETE", `/v1/policies/${encodeURIComponent(id)}`);
  }

  simulate(req: {
    action?: string;
    field?: string;
    role?: string;
    purpose?: string;
    ip?: string;
  }): Promise<Decision> {
    return this.request("POST", "/v1/policies/simulate", req);
  }

  keys(): Promise<{ keys: APIKeyRecord[]; count: number }> {
    return this.request("GET", "/v1/keys");
  }

  createKey(name: string, role = "member"): Promise<{ key: string; id: string; role: string }> {
    return this.request("POST", "/v1/keys", { name, role });
  }

  revokeKey(id: string): Promise<{ ok: boolean; id: string }> {
    return this.request("DELETE", `/v1/keys/${encodeURIComponent(id)}`);
  }

  redactLogs(
    lines: string[],
    opts: { subjectRef?: string; country?: string } = {},
  ): Promise<{ lines: string[]; count: number; line_count: number }> {
    return this.request("POST", "/v1/logs/redact", {
      lines,
      subject_ref: opts.subjectRef,
      country: opts.country,
    });
  }

  createFlow(req: { name: string; source: string; destination: string; status?: string }) {
    return this.request("POST", "/v1/flows", req);
  }

  aiChat(body: Record<string, unknown>) {
    return this.request("POST", "/v1/chat/completions", body);
  }

  async *aiChatStream(body: Record<string, unknown>): AsyncGenerator<string> {
    const res = await fetch(this.baseUrl + "/v1/chat/completions", {
      method: "POST",
      headers: {
        "Authorization": `Bearer ${this.token}`,
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ ...body, stream: true }),
      signal: AbortSignal.timeout(this.timeoutMs),
    });
    if (!res.ok || !res.body) {
      throw new HavenError(res.status, await res.text(), null);
    }
    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let buf = "";
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      buf += decoder.decode(value, { stream: true });
      let idx: number;
      while ((idx = buf.indexOf("\n\n")) >= 0) {
        const block = buf.slice(0, idx);
        buf = buf.slice(idx + 2);
        for (const line of block.split("\n")) {
          if (!line.startsWith("data:")) continue;
          const data = line.slice(5).trim();
          if (data === "[DONE]") return;
          try {
            const json = JSON.parse(data);
            const delta = json?.choices?.[0]?.delta?.content;
            if (typeof delta === "string" && delta) yield delta;
          } catch {
            // Ignore keep-alives and non-JSON frames.
          }
        }
      }
    }
  }
}

export default HavenClient;
