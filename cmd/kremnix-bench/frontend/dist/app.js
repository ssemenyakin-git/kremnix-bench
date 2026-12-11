(function () {
  var dict = {
    ru: {
      hint: "Сначала посмотрите конфигурацию. Замер займёт около минуты: один поток, все потоки, память и диск. Результат уходит на сервер только по кнопке.",
      start: "Старт",
      cpu: "Процессор",
      threads: "Потоки",
      ram: "Память",
      os: "Система",
      gpu: "Видеокарта",
      cores: "Ядра",
      mhz: "Частота",
      unknown_cpu: "не определён",
      unknown_gpu: "не определена",
      gb: "ГБ",
      mhz_unit: "МГц",
      results: "Результаты",
      submit: "Отправить результат на kremnix.com",
      sending: "Отправка…",
      repeat: "Повторить",
      bench_fail: "Не удалось получить st, mt и mem. Отправка отменена.",
      direct_yes: "Прямой ввод-вывод: да",
      direct_no: "Прямой ввод-вывод: нет",
      cache_warn: "Прямой ввод-вывод недоступен: скорость диска может включать кэш операционной системы.",
      disk_fail: "Тест диска не выполнен",
      unit: "единица счёта — кремниксы (KX)",
      kx_one: "кремниксы · один поток",
      kx_all: "кремниксы · все потоки",
      kx_total: "общий итог",
      cpu_rank: "в рейтинге",
      phases: {
        warmup: "Прогрев",
        st: "Один поток",
        mt: "Все потоки",
        mem: "Память",
        disk_write: "Запись на диск",
        disk_read: "Чтение с диска",
        disk_rand: "Случайное чтение 4K"
      },
      rows: {
        st: "Один поток",
        mt: "Все потоки",
        mem: "Память",
        disk_seq_read: "Последовательное чтение",
        disk_seq_write: "Последовательная запись",
        disk_rand4k: "Случайное чтение 4K"
      },
      units: { st: "итер/с", mt: "итер/с", mem: "МБ/с", disk_seq_read: "МБ/с", disk_seq_write: "МБ/с", disk_rand4k: "IOPS" }
    },
    en: {
      hint: "Check the machine first. The run takes about a minute: one thread, all threads, memory and disk. Nothing is uploaded until you press the button.",
      start: "Start",
      cpu: "CPU",
      threads: "Threads",
      ram: "Memory",
      os: "System",
      gpu: "GPU",
      cores: "Cores",
      mhz: "Frequency",
      unknown_cpu: "unknown",
      unknown_gpu: "unknown",
      gb: "GB",
      mhz_unit: "MHz",
      results: "Results",
      submit: "Send the result to kremnix.com",
      sending: "Sending…",
      repeat: "Run again",
      bench_fail: "Could not produce st, mt and mem. Upload cancelled.",
      direct_yes: "Direct I/O: yes",
      direct_no: "Direct I/O: no",
      cache_warn: "Direct I/O is unavailable: disk scores may include the OS cache.",
      disk_fail: "Disk test failed",
      unit: "score unit — kremnix points (KX)",
      kx_one: "kremnix · single thread",
      kx_all: "kremnix · all threads",
      kx_total: "overall score",
      cpu_rank: "in the ranking",
      phases: {
        warmup: "Warm-up",
        st: "Single thread",
        mt: "All threads",
        mem: "Memory",
        disk_write: "Disk write",
        disk_read: "Disk read",
        disk_rand: "Random 4K read"
      },
      rows: {
        st: "Single thread",
        mt: "All threads",
        mem: "Memory",
        disk_seq_read: "Sequential read",
        disk_seq_write: "Sequential write",
        disk_rand4k: "Random 4K read"
      },
      units: { st: "iter/s", mt: "iter/s", mem: "MB/s", disk_seq_read: "MB/s", disk_seq_write: "MB/s", disk_rand4k: "IOPS" }
    }
  };

  var PHASES = ["warmup", "st", "mt", "mem", "disk_write", "disk_read", "disk_rand"];
  var lang = "ru";
  var info = null;
  var state = "loading";
  var phase = "";
  var step = 0;
  var total = 7;
  var scores = null;
  var server = null;
  var fail = "";
  var sending = false;

  try {
    var saved = localStorage.getItem("kremnix-bench-lang");
    if (saved === "en" || saved === "ru") lang = saved;
  } catch (e) {}

  function t() { return dict[lang] || dict.ru; }

  function fmt(n) {
    try {
      return new Intl.NumberFormat(lang === "en" ? "en-US" : "ru-RU").format(n);
    } catch (e) {
      return String(n);
    }
  }

  function el(id) { return document.getElementById(id); }

  function renderSpecs() {
    var d = t();
    var cpu = info && info.cpu ? info.cpu : d.unknown_cpu;
    var gpu = info && info.gpu ? info.gpu : d.unknown_gpu;
    var threads = info ? info.threads : "…";
    var ram = info ? fmt(info.ram_gb) + " " + d.gb : "…";
    var os = info ? info.os + " " + info.arch : "…";
    var extra = "";
    if (info && info.p_cores > 0 && info.e_cores > 0) {
      extra += '<div class="spec"><span class="k">' + d.cores + '</span><span class="v">' + info.p_cores + "P + " + info.e_cores + "E</span></div>";
    }
    if (info && info.max_mhz > 0) {
      extra += '<div class="spec"><span class="k">' + d.mhz + '</span><span class="v">' + fmt(info.max_mhz) + " " + d.mhz_unit + "</span></div>";
    }
    el("specs").innerHTML =
      '<div class="specs">' +
      '<div class="spec wide"><span class="k">' + d.cpu + '</span><span class="v">' + escapeHTML(cpu) + "</span></div>" +
      '<div class="spec"><span class="k">' + d.threads + '</span><span class="v">' + threads + "</span></div>" +
      '<div class="spec"><span class="k">' + d.ram + '</span><span class="v">' + ram + "</span></div>" +
      extra +
      '<div class="spec"><span class="k">' + d.os + '</span><span class="v">' + escapeHTML(os) + "</span></div>" +
      '<div class="spec"><span class="k">' + d.gpu + '</span><span class="v">' + escapeHTML(gpu) + "</span></div>" +
      "</div>";
  }

  function escapeHTML(s) {
    return String(s)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function renderSteps() {
    var d = t();
    var html = "";
    for (var i = 0; i < PHASES.length; i++) {
      var name = PHASES[i];
      var cls = "";
      if (state === "run") {
        if (name === phase) cls = "now";
        else if (PHASES.indexOf(phase) > i) cls = "done";
      }
      html += '<li class="' + cls + '">' + escapeHTML(d.phases[name] || name) + "</li>";
    }
    el("steps").innerHTML = html;
  }

  function renderScores() {
    var d = t();
    if (!scores) {
      el("rows").innerHTML = "";
      el("disk-note").hidden = true;
      el("warnings").hidden = true;
      el("warnings").innerHTML = "";
      return;
    }
    var items = [
      ["st", scores.st],
      ["mt", scores.mt],
      ["mem", scores.mem]
    ];
    if (scores.has_disk) {
      items.push(["disk_seq_read", scores.disk_seq_read]);
      items.push(["disk_seq_write", scores.disk_seq_write]);
      items.push(["disk_rand4k", scores.disk_rand4k]);
    }
    var html = "";
    for (var i = 0; i < items.length; i++) {
      var key = items[i][0];
      html += '<div class="row"><span>' + escapeHTML(d.rows[key]) + "</span><b>" + fmt(items[i][1]) + " " + escapeHTML(d.units[key]) + "</b></div>";
    }
    el("rows").innerHTML = html;
    var note = el("disk-note");
    if (scores.has_disk) {
      note.hidden = false;
      note.textContent = scores.direct ? d.direct_yes : d.cache_warn;
    } else if (scores.disk_err) {
      note.hidden = false;
      note.textContent = d.disk_fail + ": " + scores.disk_err;
    } else {
      note.hidden = true;
    }
    var list = el("warnings");
    if (scores.warnings && scores.warnings.length) {
      list.hidden = false;
      list.innerHTML = scores.warnings.map(function (w) {
        return "<li>" + escapeHTML(w) + "</li>";
      }).join("");
    } else {
      list.hidden = true;
      list.innerHTML = "";
    }
  }

  function renderServer() {
    var box = el("server");
    var err = el("error");
    if (server && server.ok) {
      err.hidden = true;
      box.hidden = false;
      box.className = "server" + (server.status === "rejected" ? " bad" : "");
      var d = t();
      var link = "";
      if (server.share_url) {
        link = '<button type="button" class="share" id="share">' + escapeHTML(server.share_url) + "</button>";
      }
      var total = "";
      if (server.kx && Number(server.kx) > 0) {
        total =
          '<div class="kx-total"><strong>' + fmt(round2(server.kx)) + " KX</strong><em>— " + escapeHTML(d.kx_total) + "</em></div>";
      }
      var cpuLine = "";
      var cpuSlug = server.cpu_slug || "";
      if (cpuSlug || server.cpu_name) {
        var cpuName = server.cpu_name || cpuSlug;
        var cpuLabel = cpuName;
        if (server.cpu_score && Number(server.cpu_score) > 0) {
          cpuLabel = cpuName + " — " + fmt(round2(server.cpu_score)) + " KX " + d.cpu_rank;
        }
        if (cpuSlug) {
          cpuLine = '<button type="button" class="cpu-link" id="cpu-link">' + escapeHTML(cpuLabel) + "</button>";
        } else {
          cpuLine = '<p class="slug">' + escapeHTML(cpuLabel) + "</p>";
        }
      }
      box.innerHTML =
        '<p class="status">' + escapeHTML(server.message || "") + "</p>" +
        total +
        '<div class="kx"><div><strong>' + fmt(round2(server.kx_st)) + " KX</strong><em>" + escapeHTML(d.kx_one) + "</em></div>" +
        "<div><strong>" + fmt(round2(server.kx_mt)) + " KX</strong><em>" + escapeHTML(d.kx_all) + "</em></div></div>" +
        link + cpuLine;
      var share = el("share");
      if (share) {
        share.addEventListener("click", function () {
          openLink(server.share_url);
        });
      }
      var cpu = el("cpu-link");
      if (cpu && cpuSlug) {
        cpu.addEventListener("click", function () {
          openLink("https://kremnix.com/cpu/" + cpuSlug);
        });
      }
    } else if (server && server.message) {
      box.hidden = true;
      err.hidden = false;
      err.textContent = server.message;
    } else if (fail) {
      box.hidden = true;
      err.hidden = false;
      err.textContent = fail;
    } else {
      box.hidden = true;
      err.hidden = true;
    }
  }

  function round2(n) {
    return Math.round(Number(n) * 100) / 100;
  }

  function render() {
    var d = t();
    document.documentElement.lang = lang;
    document.querySelectorAll(".lang button").forEach(function (btn) {
      btn.classList.toggle("on", btn.getAttribute("data-lang") === lang);
    });
    el("hint").textContent = d.hint;
    el("start").textContent = d.start;
    el("results-title").textContent = d.results;
    el("submit").textContent = sending ? d.sending : d.submit;
    el("repeat").textContent = d.repeat;
    el("unit").textContent = d.unit;
    el("ver").textContent = info && info.version ? "v" + info.version : "";
    renderSpecs();
    var idle = state === "idle" || state === "loading";
    el("idle").hidden = !idle;
    el("run").hidden = state !== "run";
    el("results").hidden = state !== "results" && state !== "fail";
    el("start").disabled = state !== "idle";
    el("submit").hidden = state !== "results";
    el("submit").disabled = sending || !scores;
    if (state === "run") {
      var pct = total > 0 ? Math.max(6, Math.min(96, Math.round(((step - 1) / total) * 100))) : 6;
      el("fill").style.width = pct + "%";
      el("phase").textContent = d.phases[phase] || phase;
      renderSteps();
    }
    if (state === "results" || state === "fail") {
      renderScores();
      renderServer();
    }
  }

  function setLang(next) {
    lang = next === "en" ? "en" : "ru";
    try { localStorage.setItem("kremnix-bench-lang", lang); } catch (e) {}
    render();
  }

  function openLink(url) {
    if (window.go && window.go.main && window.go.main.App && window.go.main.App.OpenLink) {
      window.go.main.App.OpenLink(url);
      return;
    }
    window.open(url, "_blank");
  }

  document.querySelectorAll(".lang button").forEach(function (btn) {
    btn.addEventListener("click", function () {
      setLang(btn.getAttribute("data-lang"));
    });
  });

  el("start").addEventListener("click", function () {
    if (state !== "idle") return;
    state = "run";
    phase = "warmup";
    step = 1;
    scores = null;
    server = null;
    fail = "";
    render();
    window.go.main.App.RunBench().catch(function (err) {
      state = "fail";
      fail = (err && err.message) || t().bench_fail;
      render();
    });
  });

  el("submit").addEventListener("click", function () {
    if (sending || state !== "results") return;
    sending = true;
    render();
    window.go.main.App.Submit(lang).then(function (view) {
      sending = false;
      server = view || { message: t().bench_fail };
      render();
    }).catch(function (err) {
      sending = false;
      server = { ok: false, message: (err && err.message) || t().bench_fail };
      render();
    });
  });

  el("repeat").addEventListener("click", function () {
    state = "idle";
    scores = null;
    server = null;
    fail = "";
    sending = false;
    phase = "";
    el("fill").style.width = "0%";
    render();
  });

  window.addEventListener("dragover", function (e) { e.preventDefault(); });
  window.addEventListener("drop", function (e) { e.preventDefault(); });

  function boot() {
    if (!window.go || !window.go.main || !window.go.main.App) {
      setTimeout(boot, 40);
      return;
    }
    if (window.runtime && window.runtime.EventsOn) {
      window.runtime.EventsOn("progress", function (ev) {
        if (!ev) return;
        state = "run";
        phase = ev.phase || phase;
        step = ev.step || step;
        total = ev.total || total;
        render();
      });
      window.runtime.EventsOn("result", function (view) {
        scores = view;
        state = "results";
        el("fill").style.width = "100%";
        render();
      });
      window.runtime.EventsOn("bench-error", function (payload) {
        state = "fail";
        var code = payload && payload.code;
        fail = (code && t()[code]) || t().bench_fail;
        if (payload && payload.detail) fail += " " + payload.detail;
        render();
      });
    }
    window.go.main.App.System().then(function (view) {
      info = view;
      state = "idle";
      render();
    }).catch(function (err) {
      state = "fail";
      fail = (err && err.message) || t().bench_fail;
      render();
    });
  }

  render();
  boot();
})();
