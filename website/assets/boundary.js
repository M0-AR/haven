const stage = document.querySelector("[data-boundary-stage]");
if (stage) {
  const canvas = stage.querySelector("[data-boundary-canvas]");
  const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const queue = [];
  let api = null;
  let bootPromise = null;

  const hasWebGL2 = () => {
    try {
      const test = document.createElement("canvas");
      return Boolean(window.WebGL2RenderingContext && test.getContext("webgl2"));
    } catch {
      return false;
    }
  };

  const boot = () => {
    if (bootPromise) return bootPromise;
    bootPromise = (async () => {
      if (!canvas || reduceMotion || !hasWebGL2()) return null;
      try {
        const THREE = await import("./vendor/three.module.js");
        api = init(THREE);
        return api;
      } catch {
        return null;
      }
    })();
    return bootPromise;
  };

  window.addEventListener("haven:boundary", (event) => {
    const type = event.detail && event.detail.type;
    if (!type) return;
    if (api) {
      api.send(type);
      return;
    }
    queue.push(type);
    boot().then(() => {
      if (!api) return;
      while (queue.length) api.send(queue.shift());
    });
  });

  if ("IntersectionObserver" in window) {
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          boot();
          observer.disconnect();
        }
      },
      { rootMargin: "320px 0px" }
    );
    observer.observe(stage);
  } else {
    boot();
  }

  function init(THREE) {
    const scene = new THREE.Scene();
    const camera = new THREE.PerspectiveCamera(42, 1, 0.1, 100);
    camera.position.set(0, 0, 5.4);

    const renderer = new THREE.WebGLRenderer({
      canvas,
      alpha: true,
      antialias: true,
      powerPreference: "low-power"
    });
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.5));
    renderer.setClearColor(0x000000, 0);
    renderer.outputColorSpace = THREE.SRGBColorSpace;

    const lime = new THREE.Color(0xdcff8c);
    const red = new THREE.Color(0xff6b6b);
    const safeColor = new THREE.Color(0x5b7f72);
    const rawColor = new THREE.Color(0xe5a984);
    const tokenColor = new THREE.Color(0xdcff8c);

    const grid = new THREE.GridHelper(6, 12, 0x1b6a56, 0x13241d);
    grid.position.set(0, -1.68, -0.6);
    grid.material.transparent = true;
    grid.material.opacity = 0.18;
    grid.material.depthWrite = false;
    scene.add(grid);

    const membrane = new THREE.Mesh(
      new THREE.PlaneGeometry(0.045, 3.35),
      new THREE.MeshBasicMaterial({
        color: lime,
        transparent: true,
        opacity: 0.26,
        blending: THREE.AdditiveBlending,
        side: THREE.DoubleSide,
        depthWrite: false
      })
    );
    scene.add(membrane);

    const halo = new THREE.Mesh(
      new THREE.PlaneGeometry(0.36, 3.35),
      new THREE.MeshBasicMaterial({
        color: lime,
        transparent: true,
        opacity: 0.05,
        blending: THREE.AdditiveBlending,
        side: THREE.DoubleSide,
        depthWrite: false
      })
    );
    scene.add(halo);

    const ringMaterial = new THREE.MeshBasicMaterial({
      color: lime,
      transparent: true,
      opacity: 0.14,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    });
    const ring1 = new THREE.Mesh(new THREE.TorusGeometry(0.64, 0.006, 8, 96), ringMaterial);
    ring1.position.z = -0.35;
    scene.add(ring1);
    const ring2 = new THREE.Mesh(
      new THREE.TorusGeometry(0.94, 0.004, 8, 96),
      ringMaterial.clone()
    );
    ring2.material.opacity = 0.06;
    ring2.position.z = -0.5;
    scene.add(ring2);

    const sprite = (() => {
      const textureCanvas = document.createElement("canvas");
      textureCanvas.width = 64;
      textureCanvas.height = 64;
      const context = textureCanvas.getContext("2d");
      const gradient = context.createRadialGradient(32, 32, 0, 32, 32, 32);
      gradient.addColorStop(0, "rgba(255,255,255,1)");
      gradient.addColorStop(0.32, "rgba(255,255,255,0.9)");
      gradient.addColorStop(1, "rgba(255,255,255,0)");
      context.fillStyle = gradient;
      context.fillRect(0, 0, 64, 64);
      const texture = new THREE.CanvasTexture(textureCanvas);
      texture.colorSpace = THREE.SRGBColorSpace;
      return texture;
    })();

    const COUNT = 240;
    const positions = new Float32Array(COUNT * 3);
    const colors = new Float32Array(COUNT * 3);
    const parts = new Array(COUNT);
    const geometry = new THREE.BufferGeometry();
    geometry.setAttribute("position", new THREE.BufferAttribute(positions, 3));
    geometry.setAttribute("color", new THREE.BufferAttribute(colors, 3));
    const colorAttr = geometry.attributes.color;

    const paint = (index, state) => {
      const color = state === "raw" ? rawColor : state === "token" ? tokenColor : safeColor;
      colors[index * 3] = color.r;
      colors[index * 3 + 1] = color.g;
      colors[index * 3 + 2] = color.b;
      colorAttr.needsUpdate = true;
    };

    const reset = (index, initial = false) => {
      const part = parts[index];
      part.x = initial ? -2.8 + Math.random() * 5.6 : -3.1 - Math.random() * 0.8;
      part.y = -1.35 + Math.random() * 2.7;
      part.z = -0.85 + Math.random() * 1.7;
      part.speed = 0.12 + Math.random() * 0.2;
      part.state = Math.random() < 0.3 ? "raw" : "safe";
      if (initial && part.x > 0 && part.state === "raw") part.state = "token";
      paint(index, part.state);
    };

    for (let i = 0; i < COUNT; i += 1) {
      parts[i] = { x: 0, y: 0, z: 0, speed: 0, state: "safe" };
      reset(i, true);
      positions[i * 3] = parts[i].x;
      positions[i * 3 + 1] = parts[i].y;
      positions[i * 3 + 2] = parts[i].z;
    }

    const points = new THREE.Points(
      geometry,
      new THREE.PointsMaterial({
        size: 0.095,
        map: sprite,
        transparent: true,
        opacity: 0.95,
        depthWrite: false,
        blending: THREE.AdditiveBlending,
        vertexColors: true,
        sizeAttenuation: true
      })
    );
    points.frustumCulled = false;
    scene.add(points);

    const blocked = new THREE.Mesh(
      new THREE.IcosahedronGeometry(0.11, 1),
      new THREE.MeshBasicMaterial({ color: 0xff8a7a })
    );
    const blockedWire = new THREE.Mesh(
      new THREE.IcosahedronGeometry(0.17, 1),
      new THREE.MeshBasicMaterial({
        color: 0xffb4a2,
        wireframe: true,
        transparent: true,
        opacity: 0.55
      })
    );
    blocked.add(blockedWire);
    blocked.visible = false;
    scene.add(blocked);

    let pointerX = 0;
    let pointerY = 0;
    let flash = 0;
    let blockedState = null;
    let blockedSpeed = 0;
    let cursor = 0;
    let elapsed = 0;
    let raf = 0;
    let running = false;
    let inView = true;
    const clock = new THREE.Clock();

    stage.addEventListener("pointermove", (event) => {
      const rect = stage.getBoundingClientRect();
      pointerX = ((event.clientX - rect.left) / rect.width) * 2 - 1;
      pointerY = ((event.clientY - rect.top) / rect.height) * 2 - 1;
    });
    stage.addEventListener("pointerleave", () => {
      pointerX = 0;
      pointerY = 0;
    });

    const resize = () => {
      const width = stage.clientWidth;
      const height = stage.clientHeight;
      if (!width || !height) return;
      renderer.setSize(width, height, false);
      camera.aspect = width / height;
      camera.updateProjectionMatrix();
    };
    const resizeObserver = new ResizeObserver(resize);
    resizeObserver.observe(stage);
    resize();

    const send = (type) => {
      if (type === "customer") {
        for (let k = 0; k < 3; k += 1) {
          const index = cursor % COUNT;
          cursor += 1;
          const part = parts[index];
          part.x = -3.0 - k * 0.12;
          part.y = 0.45 - k * 0.4;
          part.z = 0.15;
          part.speed = 0.62;
          part.state = "raw";
          paint(index, "raw");
        }
      } else if (type === "salary") {
        blocked.visible = true;
        blocked.position.set(-1.9, 0.1, 0.2);
        blockedState = "in";
        blockedSpeed = 0.9;
        flash = 1;
      }
    };

    const animate = () => {
      raf = requestAnimationFrame(animate);
      const delta = Math.min(clock.getDelta(), 0.05);
      elapsed += delta;

      flash = Math.max(0, flash - delta * 1.8);
      membrane.material.opacity = 0.2 + Math.sin(elapsed * 1.7) * 0.05 + flash * 0.55;
      membrane.material.color.copy(lime).lerp(red, flash);
      halo.material.opacity = 0.045 + flash * 0.18;
      halo.material.color.copy(lime).lerp(red, flash * 0.5);
      ring1.rotation.z += delta * 0.07;
      ring2.rotation.z -= delta * 0.05;

      for (let i = 0; i < COUNT; i += 1) {
        const part = parts[i];
        part.x += part.speed * delta;
        if (part.state === "raw" && part.x >= -0.02) {
          part.state = "token";
          part.x = 0.02;
          part.speed *= 0.92;
          paint(i, "token");
        }
        if (part.x > 3.15) reset(i);
        positions[i * 3] = part.x;
        positions[i * 3 + 1] = part.y;
        positions[i * 3 + 2] = part.z;
      }
      geometry.attributes.position.needsUpdate = true;

      if (blocked.visible) {
        if (blockedState === "in") {
          blocked.position.x += blockedSpeed * delta;
          blocked.rotation.y += delta * 2.5;
          blocked.rotation.x += delta * 1.2;
          if (blocked.position.x >= -0.06) {
            blockedState = "out";
            flash = 1;
          }
        } else if (blockedState === "out") {
          blocked.position.x -= blockedSpeed * 1.4 * delta;
          blocked.rotation.y -= delta * 3;
          if (blocked.position.x < -3.2) {
            blocked.visible = false;
            blockedState = null;
          }
        }
      }

      camera.position.x += (pointerX * 0.28 - camera.position.x) * Math.min(1, delta * 3);
      camera.position.y += (-pointerY * 0.16 - camera.position.y) * Math.min(1, delta * 3);
      camera.lookAt(0, 0, 0);
      renderer.render(scene, camera);
    };

    const setRunning = (on) => {
      if (on && !running) {
        running = true;
        clock.start();
        raf = requestAnimationFrame(animate);
      } else if (!on && running) {
        running = false;
        cancelAnimationFrame(raf);
        raf = 0;
      }
    };

    renderer.render(scene, camera);
    stage.classList.add("is-live");

    if ("IntersectionObserver" in window) {
      const visibilityObserver = new IntersectionObserver(
        (entries) => {
          inView = entries[0].isIntersecting;
          setRunning(inView && !document.hidden);
        },
        { threshold: 0.05 }
      );
      visibilityObserver.observe(stage);
    } else {
      setRunning(true);
    }

    document.addEventListener("visibilitychange", () => {
      setRunning(inView && !document.hidden);
    });

    canvas.addEventListener("webglcontextlost", (event) => {
      event.preventDefault();
      setRunning(false);
      stage.classList.remove("is-live");
    });

    setRunning(true);
    return { send };
  }
}
