(() => {
  "use strict";

  const root = document.querySelector("[data-game]");
  if (!root) return;

  const $ = (selector, scope = root) => scope.querySelector(selector);
  const $$ = (selector, scope = root) => Array.from(scope.querySelectorAll(selector));

  const stage = $("[data-stage]");
  const packetsEl = $("[data-packets]");
  const toastEl = $("[data-toast]");
  const teachEl = $("[data-teach]");
  const seqEl = $("[data-seq]");
  const chainEl = $("[data-chain]");
  const eventsEl = $("[data-events]");
  const scoreEl = $("[data-hud-score]");
  const levelEl = $("[data-hud-level]");
  const trustEl = $("[data-hud-trust]");
  const protectedEl = $("[data-hud-protected]");
  const bestEl = $("[data-hud-best]");
  const pauseBtn = $("[data-game-pause]");

  const overlays = {
    intro: $('[data-overlay="intro"]'),
    pause: $('[data-overlay="pause"]'),
    over: $('[data-overlay="over"]')
  };

  if (!stage || !packetsEl || !toastEl || !pauseBtn || !overlays.intro) return;

  const PACKETS = [
    { type: "email", kind: "tokenize", title: "Email", mark: "EM", values: ["sara@example.ae", "khalid@example.sa", "maya@example.qa", "omar@example.eg"] },
    { type: "phone", kind: "tokenize", title: "Phone", mark: "PH", values: ["+971 50 123 4567", "+966 55 987 6543", "+974 3312 8890"] },
    { type: "iban", kind: "tokenize", title: "IBAN", mark: "IB", values: ["AE07 0331 2345 6789 0123 456", "SA03 8000 0000 6080 1016 7519", "QA58 DOHB 0000 1234 5678 90AB CDEF G"] },
    { type: "emirates", kind: "tokenize", title: "Emirates ID", mark: "ID", values: ["784-1985-1234567-3", "784-1992-7654321-4", "784-1978-1122334-2"] },
    { type: "salary", kind: "deny", title: "Salary", mark: "SAL", values: ["AED 42,000 / month", "SAR 31,500 / month", "QAR 38,750 / month"] },
    { type: "order", kind: "safe", title: "Order total", mark: "ORD", values: ["AED 248.00", "SAR 1,240.00", "QAR 389.00"] },
    { type: "city", kind: "safe", title: "City", mark: "CITY", values: ["Dubai", "Riyadh", "Doha"] },
    { type: "sku", kind: "safe", title: "SKU", mark: "SKU", values: ["HV-2081-A", "HV-7710-C", "HV-4402-B"] },
    { type: "temp", kind: "safe", title: "Cold-chain temp", mark: "TMP", values: ["4.2 °C", "3.8 °C", "5.1 °C"] }
  ];

  const BY_KIND = {
    tokenize: PACKETS.filter((packet) => packet.kind === "tokenize"),
    deny: PACKETS.filter((packet) => packet.kind === "deny"),
    safe: PACKETS.filter((packet) => packet.kind === "safe")
  };

  const BAG = ["tokenize", "tokenize", "tokenize", "tokenize", "tokenize", "deny", "deny", "safe", "safe", "safe"];
  const ACTION_LABELS = { tokenize: "TOKENIZE", deny: "DENY", allow: "ALLOW", violation: "VIOLATION", false: "FALSE POS", level: "LEVEL" };
  const BEST_KEY = "haven_boundary_best";
  const BOUNDARY = 0.62;
  const TRUST_START = 3;
  const LEVEL_EVERY = 8;

  const pick = (items) => items[Math.floor(Math.random() * items.length)];

  function readBest() {
    try {
      const value = Number.parseInt(window.localStorage.getItem(BEST_KEY), 10);
      return Number.isFinite(value) && value > 0 ? value : 0;
    } catch (error) {
      return 0;
    }
  }

  function fnv(value) {
    let hash = 0x811c9dc5;
    for (let index = 0; index < value.length; index += 1) {
      hash ^= value.charCodeAt(index);
      hash = Math.imul(hash, 0x01000193);
    }
    return hash >>> 0;
  }

  const state = {
    status: "intro",
    score: 0,
    trust: TRUST_START,
    protected: 0,
    level: 1,
    best: readBest(),
    packets: [],
    seq: 0,
    chain: 0,
    spawnTimer: 0,
    lastTs: 0,
    lastLane: -1,
    bag: [],
    raf: 0
  };

  let nextId = 0;
  let toastTimer = 0;
  let flashTimer = 0;
  let chainTimer = 0;

  const spawnDelay = () => Math.max(0.85, 1.5 - 0.08 * (state.level - 1));
  const packetSpeed = () => stage.clientWidth * (0.11 + 0.012 * (state.level - 1));

  function nextKind() {
    if (!state.bag.length) {
      state.bag = BAG.slice();
      for (let index = state.bag.length - 1; index > 0; index -= 1) {
        const swap = Math.floor(Math.random() * (index + 1));
        [state.bag[index], state.bag[swap]] = [state.bag[swap], state.bag[index]];
      }
    }
    return state.bag.pop();
  }

  function pickLane() {
    let lane = Math.floor(Math.random() * 3);
    if (lane === state.lastLane && Math.random() < 0.7) {
      lane = (lane + 1 + Math.floor(Math.random() * 2)) % 3;
    }
    state.lastLane = lane;
    return lane;
  }

  function place(packet) {
    packet.element.style.transform = `translate3d(${packet.x}px, -50%, 0) translateX(-50%)`;
  }

  function addScore(points) {
    state.score = Math.max(0, state.score + points);
    if (state.score > state.best) state.best = state.score;
  }

  function saveBest() {
    state.best = Math.max(state.best, state.score);
    try {
      window.localStorage.setItem(BEST_KEY, String(state.best));
    } catch (error) {
      return;
    }
  }

  function updateHud() {
    scoreEl.textContent = String(state.score);
    levelEl.textContent = String(state.level);
    protectedEl.textContent = String(state.protected);
    bestEl.textContent = String(state.best);
    trustEl.textContent = "◆".repeat(state.trust) + "◇".repeat(Math.max(0, TRUST_START - state.trust));
    trustEl.setAttribute("aria-label", `Trust ${state.trust} of ${TRUST_START}`);
  }

  function teach(message) {
    teachEl.textContent = message;
  }

  function toast(message, tone = "") {
    toastEl.textContent = message;
    toastEl.classList.remove("is-good", "is-bad");
    if (tone) toastEl.classList.add(`is-${tone}`);
    toastEl.classList.add("is-visible");
    window.clearTimeout(toastTimer);
    toastTimer = window.setTimeout(() => toastEl.classList.remove("is-visible"), 2300);
  }

  function hideToast() {
    window.clearTimeout(toastTimer);
    toastEl.classList.remove("is-visible");
  }

  function flash(kind) {
    const className = kind === "hit" ? "is-hit" : "is-levelup";
    stage.classList.remove("is-hit", "is-levelup");
    void stage.offsetWidth;
    stage.classList.add(className);
    window.clearTimeout(flashTimer);
    flashTimer = window.setTimeout(() => stage.classList.remove(className), 620);
  }

  function logEvent(action, detail) {
    state.seq += 1;

    const item = document.createElement("li");
    const time = document.createElement("span");
    time.className = "event-time";
    time.textContent = new Date().toTimeString().slice(0, 8);

    const badge = document.createElement("span");
    badge.className = `event-action is-${action}`;
    badge.textContent = ACTION_LABELS[action] || action.toUpperCase();

    const text = document.createElement("span");
    text.className = "event-detail";
    text.textContent = detail;

    item.append(time, badge, text);
    const empty = eventsEl.querySelector(".is-empty");
    if (empty) empty.remove();
    eventsEl.prepend(item);
    while (eventsEl.children.length > 6) eventsEl.lastElementChild.remove();

    seqEl.textContent = `seq ${state.seq}`;
    state.chain = fnv(`${state.chain.toString(16)}:${action}:${detail}:${state.seq}`);
    chainEl.textContent = `chain intact · ${state.chain.toString(16).padStart(4, "0").slice(-4)}`;
    chainEl.classList.remove("is-pulse");
    void chainEl.offsetWidth;
    chainEl.classList.add("is-pulse");
    window.clearTimeout(chainTimer);
    chainTimer = window.setTimeout(() => chainEl.classList.remove("is-pulse"), 620);
  }

  function showOverlay(name) {
    Object.keys(overlays).forEach((key) => {
      overlays[key].hidden = key !== name;
    });
  }

  function hideOverlays() {
    Object.values(overlays).forEach((overlay) => {
      overlay.hidden = true;
    });
  }

  function setPauseLabel(paused) {
    pauseBtn.innerHTML = paused ? "Resume <kbd>P</kbd>" : "Pause <kbd>P</kbd>";
  }

  function removePacket(packet) {
    const index = state.packets.indexOf(packet);
    if (index !== -1) state.packets.splice(index, 1);
    packet.element.remove();
  }

  function checkLevel() {
    if (state.protected === 0 || state.protected % LEVEL_EVERY !== 0) return;
    state.level += 1;
    addScore(20);
    state.trust = Math.min(TRUST_START, state.trust + 1);
    logEvent("level", `Level ${state.level} — speed up`);
    teach(`Level ${state.level}. The field speeds up; you earned a trust shield back.`);
    toast(`Level ${state.level}. Speed up, trust restored.`, "good");
    flash("level");
  }

  function tokenize(packet) {
    if (state.status !== "running" || packet.state !== "moving") return;
    packet.state = "tokenized";
    packet.token = `tok_${fnv(`${packet.type}:${packet.value}`).toString(16).padStart(8, "0").slice(0, 8)}`;
    packet.element.classList.remove("is-near");
    packet.element.classList.add("is-token");
    packet.element.querySelector(".packet-mark").textContent = "TOK";
    packet.element.querySelector(".packet-value").textContent = packet.token;
    packet.element.title = `${packet.title} — tokenized as ${packet.token}`;
    packet.element.setAttribute("aria-label", `${packet.title} tokenized as ${packet.token}. The token will cross the boundary.`);
    addScore(10);
    state.protected += 1;
    logEvent("tokenize", `${packet.title} → ${packet.token}`);
    teach(`The detector matched ${packet.title.toLowerCase()} in the request. Haven replaced the raw value with ${packet.token} before the model saw it.`);
    toast(`${packet.title} tokenized. The model sees ${packet.token}.`, "good");
    checkLevel();
    updateHud();
  }

  function deny(packet) {
    if (state.status !== "running" || packet.state !== "moving") return;
    packet.state = "denied";
    packet.element.classList.remove("is-near");
    packet.element.classList.add("is-blocked");
    packet.element.title = `${packet.title} — denied`;
    packet.element.setAttribute("aria-label", `${packet.title} denied. It never reaches the model.`);
    addScore(15);
    state.protected += 1;
    logEvent("deny", `${packet.title} blocked before the line`);
    teach("A deny rule overrides every allow. Salary stays in the vault; the model gets a refusal, not the number.");
    toast("Salary denied. It never reaches the model.", "good");
    checkLevel();
    updateHud();
    window.setTimeout(() => removePacket(packet), 460);
  }

  function falsePositive(packet) {
    if (state.status !== "running" || packet.state !== "moving") return;
    packet.state = "false";
    packet.element.classList.add("is-false");
    packet.element.setAttribute("aria-label", `${packet.title} is safe, but it was stopped.`);
    addScore(-5);
    state.trust = Math.max(0, state.trust - 1);
    logEvent("false", `${packet.title} stopped unnecessarily`);
    teach(`False positive. "${packet.title}" was safe, but it was stopped. Over-blocking is a cost too.`);
    toast("False positive. Safe data was stopped. Trust −1.", "bad");
    updateHud();
    window.setTimeout(() => removePacket(packet), 520);
    if (state.trust === 0) gameOver();
  }

  function allowSafe(packet) {
    if (state.status !== "running" || packet.state !== "moving" || packet.allowed) return;
    packet.allowed = true;
    addScore(2);
    logEvent("allow", `${packet.title} allowed`);
    teach(`"${packet.title}" is not personal data. Letting it through keeps the model useful; over-blocking has a cost.`);
    toast("Safe. Let it cross.", "good");
    updateHud();
  }

  function safeCross(packet) {
    packet.state = "safe-crossed";
    if (packet.allowed) return;
    addScore(2);
    logEvent("allow", `${packet.title} crossed`);
    teach(`"${packet.title}" is not personal data. Letting it through keeps the model useful.`);
    updateHud();
  }

  function violate(packet) {
    packet.violated = true;
    packet.state = "violated";
    packet.element.classList.remove("is-near");
    packet.element.classList.add("is-violation");
    packet.element.setAttribute("aria-label", `${packet.title} crossed raw. Trust lost.`);
    addScore(-8);
    state.trust = Math.max(0, state.trust - 1);
    logEvent("violation", `${packet.title} crossed raw`);
    teach(`A raw ${packet.title.toLowerCase()} crossed the boundary. In production the gateway refuses the request and records the refusal.`);
    toast(`Raw ${packet.title.toLowerCase()} crossed. Trust −1.`, "bad");
    flash("hit");
    updateHud();
    if (state.trust === 0) gameOver();
  }

  function spawn() {
    if (state.status !== "running") return;
    const kind = nextKind();
    const definition = pick(BY_KIND[kind]);
    const value = pick(definition.values);
    const lane = pickLane();
    const id = ++nextId;

    const element = document.createElement("button");
    element.type = "button";
    element.className = `packet packet-${kind} lane-${lane + 1}`;
    element.dataset.id = String(id);
    element.dataset.kind = kind;
    const instruction = kind === "tokenize"
      ? "Sensitive. Tokenize before the policy line."
      : kind === "deny"
        ? "Salary. Deny before the policy line."
        : "Safe. Let it cross.";
    element.setAttribute("aria-label", `${definition.title}, ${value}. ${instruction}`);
    element.title = `${definition.title} — ${value}`;
    element.innerHTML = `<span class="packet-mark" aria-hidden="true">${definition.mark}</span><span class="packet-text"><b>${definition.title}</b><span class="packet-value">${value}</span></span>`;
    packetsEl.append(element);

    const width = element.offsetWidth || 152;
    const packet = {
      id,
      type: definition.type,
      kind,
      title: definition.title,
      value,
      element,
      x: -width / 2 - 14,
      w: width,
      speed: packetSpeed(),
      lane,
      state: "moving",
      allowed: false,
      crossed: false,
      violated: false,
      token: ""
    };

    place(packet);
    element.addEventListener("click", () => {
      if (state.status !== "running" || packet.state !== "moving") return;
      if (packet.kind === "tokenize") tokenize(packet);
      else if (packet.kind === "deny") deny(packet);
      else falsePositive(packet);
    });

    state.packets.push(packet);
  }

  function frame(timestamp) {
    if (state.status !== "running") return;
    if (!state.lastTs) state.lastTs = timestamp;
    const delta = Math.min((timestamp - state.lastTs) / 1000, 0.05);
    state.lastTs = timestamp;

    state.spawnTimer -= delta;
    if (state.spawnTimer <= 0) {
      spawn();
      state.spawnTimer = spawnDelay();
    }

    const width = stage.clientWidth;
    const boundaryX = width * BOUNDARY;

    for (const packet of state.packets.slice()) {
      if (state.status !== "running") break;
      if (packet.state === "denied" || packet.state === "false") continue;

      packet.x += packet.speed * delta;

      if (!packet.crossed && packet.x >= boundaryX) {
        packet.crossed = true;
        if (packet.kind === "tokenize" && packet.state === "moving") violate(packet);
        else if (packet.kind === "deny" && packet.state === "moving") violate(packet);
        else if (packet.kind === "safe" && packet.state === "moving") safeCross(packet);
      }

      if (packet.state === "moving" && packet.kind !== "safe" && (boundaryX - packet.x) / packet.speed < 1.1) {
        packet.element.classList.add("is-near");
      }

      if (packet.x > width + packet.w) removePacket(packet);
      else place(packet);
    }

    if (state.status === "running") state.raf = window.requestAnimationFrame(frame);
  }

  function pauseGame() {
    if (state.status !== "running") return;
    state.status = "paused";
    window.cancelAnimationFrame(state.raf);
    hideToast();
    setPauseLabel(true);
    showOverlay("pause");
    const resume = overlays.pause.querySelector("[data-game-resume]");
    if (resume) resume.focus({ preventScroll: true });
  }

  function resumeGame() {
    if (state.status !== "paused") return;
    state.status = "running";
    hideOverlays();
    setPauseLabel(false);
    state.lastTs = 0;
    state.raf = window.requestAnimationFrame(frame);
    stage.focus({ preventScroll: true });
  }

  function startGame() {
    window.cancelAnimationFrame(state.raf);
    state.status = "running";
    state.score = 0;
    state.trust = TRUST_START;
    state.protected = 0;
    state.level = 1;
    state.packets = [];
    state.seq = 0;
    state.chain = 0;
    state.spawnTimer = 0.55;
    state.lastTs = 0;
    state.lastLane = -1;
    state.bag = [];

    packetsEl.textContent = "";
    eventsEl.innerHTML = '<li class="is-empty">No events yet.</li>';
    seqEl.textContent = "seq 0";
    chainEl.textContent = "chain intact · 0000";
    teach("Here they come. Tokenize personal data, deny salary, and leave safe values alone.");
    hideToast();
    hideOverlays();
    stage.classList.remove("is-hit", "is-levelup");
    pauseBtn.disabled = false;
    setPauseLabel(false);
    updateHud();
    stage.focus({ preventScroll: true });
    state.raf = window.requestAnimationFrame(frame);
  }

  function restartGame() {
    saveBest();
    startGame();
  }

  function gameOver() {
    if (state.status === "over") return;
    state.status = "over";
    window.cancelAnimationFrame(state.raf);
    saveBest();
    $("[data-over-score]").textContent = String(state.score);
    $("[data-over-protected]").textContent = String(state.protected);
    $("[data-over-level]").textContent = String(state.level);
    $("[data-over-best]").textContent = String(state.best);
    pauseBtn.disabled = true;
    showOverlay("over");
    const again = overlays.over.querySelector("[data-game-restart]");
    if (again) again.focus({ preventScroll: true });
  }

  $("[data-game-start]").addEventListener("click", startGame);
  $$("[data-game-restart]").forEach((button) => button.addEventListener("click", restartGame));
  $("[data-game-resume]").addEventListener("click", resumeGame);
  pauseBtn.addEventListener("click", () => {
    if (state.status === "running") pauseGame();
    else if (state.status === "paused") resumeGame();
  });

  document.addEventListener("keydown", (event) => {
    if (event.defaultPrevented || event.metaKey || event.ctrlKey || event.altKey) return;
    const target = event.target;
    if (target instanceof HTMLElement && target.isContentEditable) return;

    const key = event.key.toLowerCase();

    if (key === "p") {
      if (state.status === "running") {
        event.preventDefault();
        pauseGame();
      } else if (state.status === "paused") {
        event.preventDefault();
        resumeGame();
      }
      return;
    }

    if (key === "r") {
      if (state.status !== "intro") {
        event.preventDefault();
        restartGame();
      }
      return;
    }

    if (state.status !== "running") return;

    if (key === "t" || key === "d") {
      const kind = key === "t" ? "tokenize" : "deny";
      const candidates = state.packets
        .filter((packet) => packet.state === "moving" && packet.kind === kind)
        .sort((a, b) => b.x - a.x);
      if (!candidates.length) {
        toast(kind === "tokenize" ? "No personal data on the field right now." : "No salary packet on the field right now.");
        return;
      }
      event.preventDefault();
      if (kind === "tokenize") tokenize(candidates[0]);
      else deny(candidates[0]);
      return;
    }

    if (key === "a") {
      const candidates = state.packets
        .filter((packet) => packet.state === "moving" && packet.kind === "safe" && !packet.allowed)
        .sort((a, b) => b.x - a.x);
      if (!candidates.length) {
        toast("No safe packet waiting right now.");
        return;
      }
      event.preventDefault();
      allowSafe(candidates[0]);
    }
  });

  document.addEventListener("visibilitychange", () => {
    if (document.hidden && state.status === "running") pauseGame();
  });

  window.addEventListener("pagehide", saveBest);

  updateHud();
  showOverlay("intro");
})();
