/* Interactive console demo. Seeds a realistic vault in memory and answers the
   same /v1 routes the real console calls. No server, no network, no real data. */
(function () {
  "use strict";

  var PACKS = {"AE":{"code":"AE","name":"United Arab Emirates","law":"UAE Personal Data Protection Law (Decree-Law 45 of 2021)","timezone":"Asia/Dubai","currency":"AED","types":["emirates_id","iban","phone","email","name","address","credit_card","amount","date_of_birth"]},"AU":{"code":"AU","name":"Australia","law":"Privacy Act 1988 and Australian Privacy Principles","timezone":"Australia/Sydney","currency":"AUD","types":["phone","email","name","address","credit_card","amount","date_of_birth"]},"BR":{"code":"BR","name":"Brazil","law":"Lei Geral de Protecao de Dados (LGPD)","timezone":"America/Sao_Paulo","currency":"BRL","types":["cpf","phone","email","name","address","credit_card","amount","date_of_birth"]},"CA":{"code":"CA","name":"Canada","law":"PIPEDA and provincial privacy laws","timezone":"America/Toronto","currency":"CAD","types":["phone","email","name","address","credit_card","amount","date_of_birth"]},"DE":{"code":"DE","name":"Germany","law":"EU GDPR","timezone":"Europe/Berlin","currency":"EUR","types":["iban","phone","email","name","address","credit_card","amount","date_of_birth"]},"EG":{"code":"EG","name":"Egypt","law":"Egypt Personal Data Protection Law (Law 151 of 2020)","timezone":"Africa/Cairo","currency":"EGP","types":["egypt_id","iban","phone","email","name","address","credit_card","amount","date_of_birth"]},"FR":{"code":"FR","name":"France","law":"EU GDPR","timezone":"Europe/Paris","currency":"EUR","types":["iban","phone","email","name","address","credit_card","amount","date_of_birth"]},"GB":{"code":"GB","name":"United Kingdom","law":"UK GDPR and Data Protection Act 2018","timezone":"Europe/London","currency":"GBP","types":["uk_nino","iban","phone","email","name","address","credit_card","amount","date_of_birth"]},"GH":{"code":"GH","name":"Ghana","law":"Ghana Data Protection Act 2012 (Act 843)","timezone":"Africa/Accra","currency":"GHS","types":["phone","email","name","address","credit_card","amount","date_of_birth"]},"IE":{"code":"IE","name":"Ireland","law":"EU GDPR","timezone":"Europe/Dublin","currency":"EUR","types":["iban","phone","email","name","address","credit_card","amount","date_of_birth"]},"IN":{"code":"IN","name":"India","law":"Digital Personal Data Protection Act 2023","timezone":"Asia/Kolkata","currency":"INR","types":["aadhaar","phone","email","name","address","credit_card","amount","date_of_birth"]},"KE":{"code":"KE","name":"Kenya","law":"Kenya Data Protection Act 2019","timezone":"Africa/Nairobi","currency":"KES","types":["phone","email","name","address","credit_card","amount","date_of_birth"]},"NG":{"code":"NG","name":"Nigeria","law":"Nigeria Data Protection Act 2023","timezone":"Africa/Lagos","currency":"NGN","types":["phone","email","name","address","credit_card","amount","date_of_birth"]},"NL":{"code":"NL","name":"Netherlands","law":"EU GDPR","timezone":"Europe/Amsterdam","currency":"EUR","types":["iban","phone","email","name","address","credit_card","amount","date_of_birth"]},"QA":{"code":"QA","name":"Qatar","law":"Qatar Personal Data Privacy Protection Law (Law 13 of 2016)","timezone":"Asia/Qatar","currency":"QAR","types":["qatar_id","iban","phone","email","name","address","credit_card","amount","date_of_birth"]},"SA":{"code":"SA","name":"Saudi Arabia","law":"Saudi Personal Data Protection Law (SDAIA)","timezone":"Asia/Riyadh","currency":"SAR","types":["saudi_id","iban","phone","email","name","address","credit_card","amount","date_of_birth"]},"SG":{"code":"SG","name":"Singapore","law":"Personal Data Protection Act 2012","timezone":"Asia/Singapore","currency":"SGD","types":["phone","email","name","address","credit_card","amount","date_of_birth"]},"US":{"code":"US","name":"United States","law":"State privacy laws and sector rules (HIPAA, GLBA, CCPA/CPRA)","timezone":"America/New_York","currency":"USD","types":["us_ssn","phone","email","name","address","credit_card","amount","date_of_birth"]},"ZA":{"code":"ZA","name":"South Africa","law":"Protection of Personal Information Act 2013 (POPIA)","timezone":"Africa/Johannesburg","currency":"ZAR","types":["phone","email","name","address","credit_card","amount","date_of_birth"]}};

  var now = Date.now();
  var iso = function (msAgo) { return new Date(now - msAgo).toISOString(); };

  var values = [
    { token: "tok_name_d_8f2a", field: "name", masked: "S••• A•• M•••••••", subject_ref: "cust_1042", value: "Sara Al Mansoori", created_at: iso(1000 * 60 * 38) },
    { token: "tok_email_d_7f3k", field: "email", masked: "s•••@example.ae", subject_ref: "cust_1042", value: "sara@example.ae", created_at: iso(1000 * 60 * 37) },
    { token: "tok_phone_d_2c9e", field: "phone", masked: "+971 50 ••• 4567", subject_ref: "cust_1042", value: "+971 50 123 4567", created_at: iso(1000 * 60 * 36) },
    { token: "tok_emirates_id_d_91b4", field: "emirates_id", masked: "784-••••-•••••••-3", subject_ref: "cust_1042", value: "784-1985-1234567-3", created_at: iso(1000 * 60 * 35) },
    { token: "tok_iban_d_44a0", field: "iban", masked: "AE07 •••• •••• 456", subject_ref: "cust_2088", value: "AE07 0331 2345 6789 0123 456", created_at: iso(1000 * 60 * 60 * 5) },
    { token: "tok_card_d_5b1c", field: "credit_card", masked: "•••• •••• •••• 1111", subject_ref: "cust_2088", value: "4111 1111 1111 1111", created_at: iso(1000 * 60 * 60 * 26) }
  ];

  var policies = [
    { id: "pol_support", name: "Support agents", effect: "allow", actions: ["reveal"], roles: ["owner", "support"], fields: ["email", "phone", "name", "emirates_id"], mask: "none", max_per_hour: 20, networks: [], time_start: "", time_end: "", timezone: "Asia/Dubai" },
    { id: "pol_finance", name: "Finance desk", effect: "allow", actions: ["reveal"], roles: ["owner", "finance"], fields: ["iban", "credit_card"], mask: "last4", max_per_hour: 10, networks: [], time_start: "", time_end: "", timezone: "Asia/Dubai" },
    { id: "pol_salary", name: "Salary stays sealed", effect: "deny", actions: ["reveal"], roles: [], fields: ["salary"], mask: "full", max_per_hour: 0, networks: [], time_start: "", time_end: "", timezone: "Asia/Dubai" },
    { id: "pol_export", name: "Export window", effect: "allow", actions: ["export"], roles: ["owner"], fields: [], mask: "none", max_per_hour: 0, networks: [], time_start: "09:00", time_end: "18:00", timezone: "Asia/Dubai" }
  ];

  var flows = [
    { name: "OpenAI production", source: "haven-gateway", destination: "api.openai.com", status: "allowed", last_seen: iso(1000 * 60 * 12) },
    { name: "Anthropic support", source: "haven-gateway", destination: "api.anthropic.com", status: "allowed", last_seen: iso(1000 * 60 * 47) },
    { name: "SIEM export", source: "log-redactor", destination: "siem.dubai.internal", status: "tokenized", last_seen: iso(1000 * 60 * 90) },
    { name: "Warehouse sync", source: "dsr-export", destination: "warehouse.dubai.internal", status: "allowed", last_seen: iso(1000 * 60 * 60 * 6) },
    { name: "Legacy CRM", source: "vault", destination: "crm.legacy.internal", status: "blocked", last_seen: iso(1000 * 60 * 60 * 22) }
  ];

  var audit = [];
  var seq = 0;
  function hashHex(text) {
    var h1 = 0x811c9dc5, h2 = 0x1000193;
    for (var i = 0; i < text.length; i++) {
      h1 ^= text.charCodeAt(i); h1 = Math.imul(h1, 16777619);
      h2 = Math.imul(h2 ^ text.charCodeAt(i), 2246822519);
    }
    var a = (h1 >>> 0).toString(16).padStart(8, "0");
    var b = (h2 >>> 0).toString(16).padStart(8, "0");
    return (a + b + a + b + a + b + a + b).slice(0, 64);
  }
  function addAudit(action, decision, token, reason) {
    seq += 1;
    var ts = new Date().toISOString();
    var event = {
      seq: seq, ts: ts, actor: "owner@demo", action: action, decision: decision,
      token: token || "", reason: reason || "", hash: hashHex(seq + action + ts + (token || ""))
    };
    audit.unshift(event);
    return event;
  }

  [
    ["tokenize", "allow", "tok_email_d_7f3k", "console"],
    ["reveal", "allow", "tok_email_d_7f3k", "ticket_8842"],
    ["gateway", "allow", "tok_name_d_8f2a", "openai"],
    ["policy.create", "allow", "pol_finance", "owner"],
    ["reveal", "deny", "tok_salary_d_11aa", "no allow policy"],
    ["checkpoint", "allow", "", "signed"],
    ["log.redact", "allow", "", "batch 240 lines"],
    ["reveal", "allow", "tok_iban_d_44a0", "finance"],
    ["dsr.export", "allow", "cust_1042", "subject access"],
    ["erase", "allow", "tok_phone_d_2c9e", "subject request"]
  ].forEach(function (row, index) {
    seq += 1;
    var ts = iso(1000 * 60 * (18 + index * 47));
    audit.push({
      seq: seq, ts: ts, actor: index % 3 === 0 ? "support@demo" : "owner@demo",
      action: row[0], decision: row[1], token: row[2], reason: row[3],
      hash: hashHex(seq + row[0] + ts + row[2])
    });
  });
  audit.reverse();

  var reveals = 3;
  var refusals = 1;

  function luhn(digits) {
    var sum = 0, alternate = false;
    for (var i = digits.length - 1; i >= 0; i--) {
      var n = parseInt(digits.charAt(i), 10);
      if (alternate) { n *= 2; if (n > 9) n -= 9; }
      sum += n; alternate = !alternate;
    }
    return digits.length > 0 && sum % 10 === 0;
  }

  var NAMES = ["Sara Al Mansoori", "Sarah Al Mansoori", "Noura Ahmed", "نورة أحمد", "Ahmed Al Wasl"];

  function collect(text, type, re, validate, confidence, country) {
    var out = [], match;
    re.lastIndex = 0;
    while ((match = re.exec(text)) !== null) {
      var value = match[0];
      if (validate && !validate(value)) continue;
      out.push({ type: type, value: value, start: match.index, end: match.index + value.length, confidence: confidence, country: country || "" });
      if (match.index === re.lastIndex) re.lastIndex++;
    }
    return out;
  }

  function detect(text) {
    text = String(text || "");
    var found = [];
    found = found.concat(collect(text, "emirates_id", /\b784[-\s]?\d{4}[-\s]?\d{7}[-\s]?\d\b/g, function (v) { return luhn(v.replace(/\D/g, "")); }, 0.99, "AE"));
    found = found.concat(collect(text, "iban", /\b[A-Z]{2}\d{2}[A-Z0-9]{11,30}\b/g, function (v) { return v.replace(/\s/g, "").length >= 15; }, 0.97, "AE"));
    found = found.concat(collect(text, "credit_card", /\b(?:\d[ -]?){13,19}\b/g, function (v) { var d = v.replace(/\D/g, ""); return d.length >= 13 && d.length <= 19 && luhn(d); }, 0.95, ""));
    found = found.concat(collect(text, "email", /[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}/g, null, 0.99, ""));
    found = found.concat(collect(text, "date_of_birth", /\b(?:19|20)\d{2}-\d{2}-\d{2}\b/g, null, 0.86, ""));
    found = found.concat(collect(text, "amount", /\b(?:AED|USD|EUR|GBP|SAR|QAR)\s?\d[\d,]*(?:\.\d{2})?\b/g, null, 0.82, "AE"));
    found = found.concat(collect(text, "phone", /(?:\+?\d[\d\s().-]{7,}\d)/g, function (v) { var d = v.replace(/\D/g, ""); return d.length >= 8 && d.length <= 15; }, 0.84, "AE"));
    NAMES.forEach(function (name) {
      var index = text.indexOf(name);
      while (index !== -1) {
        found.push({ type: "name", value: name, start: index, end: index + name.length, confidence: 0.91, country: "" });
        index = text.indexOf(name, index + name.length);
      }
    });

    var priority = { emirates_id: 100, iban: 95, credit_card: 90, email: 85, phone: 80, date_of_birth: 75, amount: 70, name: 60 };
    found.sort(function (a, b) {
      if (a.start !== b.start) return a.start - b.start;
      return (priority[b.type] || 0) - (priority[a.type] || 0);
    });
    var clean = [], lastEnd = -1;
    found.forEach(function (m) {
      if (m.start < lastEnd) return;
      clean.push(m); lastEnd = m.end;
    });
    return clean;
  }

  function maskValue(type, value) {
    var digits = String(value).replace(/\D/g, "");
    switch (type) {
      case "email": { var parts = String(value).split("@"); return parts[0].slice(0, 1) + "•••@" + (parts[1] || ""); }
      case "phone": return String(value).replace(/\d(?=\d{4})/g, "•");
      case "credit_card": return "•••• •••• •••• " + digits.slice(-4);
      case "iban": return String(value).slice(0, 4) + " •••• •••• " + digits.slice(-4);
      case "emirates_id": return String(value).slice(0, 4) + "-••••-•••••••-" + String(value).slice(-1);
      case "name": return String(value).split(/\s+/).map(function (w) { return w.charAt(0) + "•••"; }).join(" ");
      case "date_of_birth": return String(value).slice(0, 4) + "-••-••";
      case "amount": return String(value).replace(/\d/g, "•");
      default: return "••••";
    }
  }

  function tokenFor(type, value) {
    var h = 0x811c9dc5;
    for (var i = 0; i < value.length; i++) { h ^= value.charCodeAt(i); h = Math.imul(h, 16777619); }
    return "tok_" + type + "_d_" + (h >>> 0).toString(36).slice(0, 4).padStart(4, "0");
  }

  function addValue(type, value, subject) {
    var token = tokenFor(type, value);
    var existing = values.find(function (v) { return v.token === token; });
    if (existing) {
      if (subject) existing.subject_ref = subject;
      return existing;
    }
    var row = {
      token: token, field: type, masked: maskValue(type, value),
      subject_ref: subject || "", value: value, created_at: new Date().toISOString()
    };
    values.unshift(row);
    return row;
  }

  function tokenizeText(text, subject) {
    var matches = detect(text);
    var out = text;
    for (var i = matches.length - 1; i >= 0; i--) {
      var m = matches[i];
      var row = addValue(m.type, m.value, subject);
      out = out.slice(0, m.start) + row.token + out.slice(m.end);
      m.token = row.token;
      m.masked = row.masked;
    }
    return { text: out, matches: matches };
  }

  function policyMatches(policy, field, action, role) {
    var actions = policy.actions || [], roles = policy.roles || [], fields = policy.fields || [];
    if (actions.length && actions.indexOf(action) === -1) return false;
    if (roles.length && roles.indexOf(role) === -1) return false;
    if (fields.length && fields.indexOf(field) === -1) return false;
    return true;
  }

  function decide(field, action) {
    var role = "owner", allow = null;
    for (var i = 0; i < policies.length; i++) {
      var policy = policies[i];
      if (!policyMatches(policy, field, action, role)) continue;
      if (policy.effect === "deny") return { allowed: false, policy: policy, reason: "deny policy: " + policy.name };
      if (!allow) allow = policy;
    }
    if (!allow) return { allowed: false, policy: null, reason: "no allow policy for " + field };
    return { allowed: true, policy: allow, mask: allow.mask || "none" };
  }

  function applyMask(value, type, mask) {
    if (mask === "none") return value;
    if (mask === "full") return "••••••••";
    if (mask === "last4") return "•••• " + String(value).replace(/\s/g, "").slice(-4);
    if (mask === "email") return maskValue("email", value);
    if (mask === "first2last2") {
      var raw = String(value);
      return raw.slice(0, 2) + "••••" + raw.slice(-2);
    }
    return maskValue(type, value);
  }

  function stats() {
    return {
      values: values.length, reveals: reveals, refusals: refusals,
      events: audit.length, policies: policies.length, flows: flows.length
    };
  }

  function json(data, status) {
    return new Response(JSON.stringify(data), {
      status: status || 200,
      headers: { "content-type": "application/json" }
    });
  }

  function parseBody(init) {
    try { return init && init.body ? JSON.parse(init.body) : {}; } catch (e) { return {}; }
  }

  function route(path, search, init, method) {
    var body = parseBody(init);

    if (path === "/v1/me") {
      return json({
        org: "Haven Demo", tenant: { name: "Dubai sandbox", id: "demo-ae" },
        vault_id: "vault_demo_ae", country: "AE", version: "0.1.0",
        pack: PACKS.AE, key: { name: "demo-owner", role: "owner" }
      });
    }
    if (path === "/v1/stats") return json(stats());
    if (path === "/v1/packs") return json({ packs: PACKS });
    if (path === "/v1/flows") return json({ flows: flows });
    if (path === "/v1/values" && method === "GET") {
      var subject = search.get("subject_ref") || "";
      var rows = subject ? values.filter(function (v) { return v.subject_ref === subject; }) : values;
      return json({ values: rows });
    }
    if (path === "/v1/policies" && method === "GET") return json({ policies: policies });
    if (path === "/v1/policies" && method === "POST") {
      var policy = {
        id: "pol_" + Math.random().toString(36).slice(2, 8),
        name: body.name || "policy", effect: body.effect || "allow",
        actions: body.actions || [], roles: body.roles || [], fields: body.fields || [],
        mask: body.mask || "none", max_per_hour: body.max_per_hour || 0,
        networks: body.networks || [], time_start: body.time_start || "",
        time_end: body.time_end || "", timezone: body.timezone || ""
      };
      policies.push(policy);
      addAudit("policy.create", "allow", policy.id, policy.name);
      return json(policy);
    }
    if (path.indexOf("/v1/policies/") === 0 && method === "DELETE") {
      var id = decodeURIComponent(path.split("/").pop());
      policies = policies.filter(function (p) { return p.id !== id; });
      addAudit("policy.delete", "allow", id, "owner");
      return json({ ok: true });
    }
    if (path === "/v1/audit" && method === "GET") {
      var limit = parseInt(search.get("limit") || "200", 10);
      return json({ events: audit.slice(0, limit) });
    }
    if (path === "/v1/audit/verify") {
      addAudit("audit.verify", "allow", "", "chain intact");
      return json({ ok: true, message: "Hash chain intact", count: audit.length });
    }
    if (path === "/v1/audit/checkpoint" && method === "POST") {
      addAudit("checkpoint", "allow", "", "signed");
      var last = audit[0] || { seq: 0, hash: hashHex("empty") };
      return json({
        seq: last.seq, hash: last.hash,
        signature: "hmac-sha256:" + hashHex("checkpoint" + last.seq).slice(0, 32),
        ts: new Date().toISOString()
      });
    }
    if (path === "/v1/detect" && method === "POST") {
      var matches = detect(body.text || "");
      return json({ matches: matches, count: matches.length });
    }
    if (path === "/v1/tokenize" && method === "POST") {
      if (!body.value) return json({ error: "value is required" }, 400);
      var row = addValue(body.field || "email", body.value, body.subject_ref);
      addAudit("tokenize", "allow", row.token, body.subject_ref || "console");
      return json({ token: row.token, type: row.field, masked: row.masked });
    }
    if (path === "/v1/tokenize/text" && method === "POST") {
      var result = tokenizeText(body.text || "", body.subject_ref);
      addAudit("tokenize.text", "allow", "", result.matches.length + " matches");
      return json({ text: result.text, matches: result.matches, count: result.matches.length });
    }
    if (path === "/v1/detokenize" && method === "POST") {
      var target = values.find(function (v) { return v.token === body.token; });
      if (!target) { refusals += 1; addAudit("reveal", "deny", body.token || "", "unknown token"); return json({ error: "token not found" }, 404); }
      var decision = decide(target.field, "reveal");
      if (!decision.allowed) {
        refusals += 1;
        addAudit("reveal", "deny", target.token, decision.reason);
        return json({ error: "denied by policy: " + decision.reason }, 403);
      }
      reveals += 1;
      addAudit("reveal", "allow", target.token, body.purpose || "console");
      return json({ value: applyMask(target.value, target.field, decision.mask), mask: decision.mask });
    }
    if (path === "/v1/values/erase" && method === "POST") {
      var before = values.length;
      values = values.filter(function (v) { return v.token !== body.token; });
      addAudit("erase", "allow", body.token || "", "subject request");
      return json({ erased: before !== values.length });
    }
    if (path === "/v1/chat/completions" && method === "POST") {
      var prompt = body.messages && body.messages[0] ? body.messages[0].content : "";
      var safe = tokenizeText(prompt, "gateway_demo");
      addAudit("gateway", "allow", "", safe.matches.length + " tokenized");
      var content = "The provider received " + safe.matches.length + " tokenized reference" +
        (safe.matches.length === 1 ? "" : "s") + " and no raw identifiers.\n\n" +
        safe.text + "\n\nThis response was generated locally by the Haven demo. Add a provider key to a real deployment for live model output.";
      return json({
        id: "chatcmpl_demo", object: "chat.completion", model: body.model || "gpt-4o-mini",
        choices: [{ index: 0, message: { role: "assistant", content: content }, finish_reason: "stop" }],
        usage: { prompt_tokens: 0, completion_tokens: 0, total_tokens: 0 }
      });
    }
    if (path === "/v1/export" && method === "GET") {
      return json({
        exported_at: new Date().toISOString(), vault: "vault_demo_ae",
        values: values.map(function (v) { return { token: v.token, field: v.field, masked: v.masked, subject_ref: v.subject_ref, created_at: v.created_at }; }),
        policies: policies, flows: flows, audit: audit
      });
    }
    return json({ error: "not found in demo: " + path }, 404);
  }

  var realFetch = window.fetch ? window.fetch.bind(window) : null;
  window.fetch = function (input, init) {
    var url = typeof input === "string" ? input : input.url;
    var parsed = new URL(url, window.location.href);
    if (parsed.pathname.indexOf("/v1/") !== 0) {
      if (realFetch) return realFetch(input, init);
      return Promise.reject(new Error("network unavailable"));
    }
    var method = (init && init.method) || "GET";
    var delay = 90 + Math.floor(Math.random() * 120);
    return new Promise(function (resolve) {
      setTimeout(function () {
        resolve(route(parsed.pathname, parsed.searchParams, init, method));
      }, delay);
    });
  };

  function renderChart() {
    var chart = document.getElementById("demo-chart");
    if (!chart) return;
    var data = [12, 18, 9, 24, 31, 22, 38];
    var total = data.reduce(function (a, b) { return a + b; }, 0);
    var max = Math.max.apply(null, data);
    var labels = [];
    for (var i = 6; i >= 0; i--) {
      var d = new Date(now - i * 86400000);
      labels.push(d.toLocaleDateString("en", { weekday: "short" }));
    }
    chart.setAttribute("aria-label", "Bar chart of protected values per day for the last seven days. Total " + total + " values.");
    chart.innerHTML = data.map(function (count, index) {
      var height = Math.max(4, Math.round((count / max) * 100));
      return '<div class="bar" tabindex="0" role="img" aria-label="' + labels[index] + ': ' + count + ' protected values" title="' + labels[index] + ' · ' + count + ' values">' +
        '<span style="height:' + height + '%"></span><b>' + labels[index] + '</b></div>';
    }).join("");
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", renderChart);
  } else {
    renderChart();
  }
})();
