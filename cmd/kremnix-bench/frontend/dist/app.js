(function () {
  var dict = {
    ru: {
      machine: "Компьютер",
      hint: "Тест займёт около минуты. Закрой тяжёлые программы, а ноутбук лучше подключи к зарядке — так результат будет точнее.",
      fine: "Результат анонимно попадёт в общий рейтинг kremnix.com.",
      skip: "Не отправлять результат",
      start: "Старт",
      measuring: "Идёт замер…",
      sending: "Отправляем…",
      repeat: "Повторить",
      retry: "Отправить ещё раз",
      copy: "Скопировать ссылку",
      copied: "Ссылка скопирована",
      open: "Открыть на сайте",
      kept: "Результат остался на этом компьютере.",
      battery: "Ноутбук работает от батареи — результат будет ниже. Подключи зарядку.",
      vm: "Похоже, тест запущен в виртуальной машине — результат не попадёт в среднее по процессору.",
      cpu: "Процессор",
      threads: "Потоки",
      ram: "Память",
      os: "Система",
      gpu: "Видеокарта",
      mhz: "Частота",
      unknown_cpu: "не определён",
      unknown_gpu: "не определена",
      gb: "ГБ",
      ghz: "ГГц",
      mhz_unit: "МГц",
      one: "Один поток",
      all: "Все потоки",
      memory: "Оперативная память",
      disk: "Диск",
      seq_read: "Чтение больших файлов",
      seq_write: "Запись больших файлов",
      small_files: "Работа с мелкими файлами",
      small_tip: "отвечает за скорость запуска системы и программ",
      gbps: "ГБ/с",
      mbs: "МБ/с",
      disk_fail: "Не удалось проверить диск",
      more: "Подробнее",
      direct_yes: "Прямой ввод-вывод: да",
      direct_no: "Прямой ввод-вывод: нет",
      iter: "итер/с",
      iops: "IOPS",
      bench_fail: "Не удалось закончить замер.",
      both: "на уровне {name}, быстрее {pct}% компьютеров",
      similar: "на уровне {name}",
      faster: "быстрее {pct}% компьютеров",
      cpu_rank: "в рейтинге",
      grade_excellent: "Отлично",
      grade_good: "Нормально",
      grade_weak: "Слабо",
      phases: {
        warmup: "Прогрев",
        st: "Один поток",
        mt: "Все потоки",
        mem: "Память",
        disk_write: "Запись на диск",
        disk_read: "Чтение с диска",
        disk_rand: "Мелкие файлы"
      }
    },
    en: {
      machine: "Computer",
      hint: "The test takes about a minute. Close heavy programs, and plug a laptop into power — the score will be more accurate.",
      fine: "The result is added anonymously to the kremnix.com ranking.",
      skip: "Don't send the result",
      start: "Start",
      measuring: "Measuring…",
      sending: "Sending…",
      repeat: "Run again",
      retry: "Send again",
      copy: "Copy link",
      copied: "Link copied",
      open: "Open on the site",
      kept: "The result stayed on this computer.",
      battery: "The laptop is on battery — the score will be lower. Plug in the charger.",
      vm: "This looks like a virtual machine — the result won't count toward the CPU average.",
      cpu: "CPU",
      threads: "Threads",
      ram: "Memory",
      os: "System",
      gpu: "GPU",
      mhz: "Frequency",
      unknown_cpu: "unknown",
      unknown_gpu: "unknown",
      gb: "GB",
      ghz: "GHz",
      mhz_unit: "MHz",
      one: "Single thread",
      all: "All threads",
      memory: "Memory",
      disk: "Disk",
      seq_read: "Large-file read",
      seq_write: "Large-file write",
      small_files: "Small files",
      small_tip: "This is how quickly the system and programs start.",
      gbps: "GB/s",
      mbs: "MB/s",
      disk_fail: "Could not check the disk",
      more: "Details",
      direct_yes: "Direct I/O: yes",
      direct_no: "Direct I/O: no",
      iter: "iter/s",
      iops: "IOPS",
      bench_fail: "The run did not finish.",
      both: "on par with {name}, faster than {pct}% of computers",
      similar: "on par with {name}",
      faster: "faster than {pct}% of computers",
      cpu_rank: "in the ranking",
      grade_excellent: "Excellent",
      grade_good: "Okay",
      grade_weak: "Poor",
      phases: {
        warmup: "Warm-up",
        st: "Single thread",
        mt: "All threads",
        mem: "Memory",
        disk_write: "Disk write",
        disk_read: "Disk read",
        disk_rand: "Small files"
      }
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
  var skip = false;
  var gen = 0;
  var copiedUntil = 0;

  try {
    var saved = localStorage.getItem("kremnix-bench-lang");
    if (saved === "en" || saved === "ru") lang = saved;
  } catch (e) {}

  function t() { return dict[lang] || dict.ru; }
  function el(id) { return document.getElementById(id); }
  function locale() { return lang === "en" ? "en-US" : "ru-RU"; }

  function fmt(n) {
    try { return new Intl.NumberFormat(locale()).format(n); }
    catch (e) { return String(n); }
  }

  function fmtDigits(n, d) {
    try {
      return new Intl.NumberFormat(locale(), {
        minimumFractionDigits: d,
        maximumFractionDigits: d
      }).format(n);
    } catch (e) {
      return Number(n).toFixed(d);
    }
  }

  function fmtKx(n) { return fmtDigits(n, 2) + " KX"; }

  function fmtPct(n) {
    var v = Number(n);
    if (Math.abs(v - Math.round(v)) < 0.05) return fmt(Math.round(v));
    return fmtDigits(v, 1);
  }

  function escapeHTML(s) {
    return String(s)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function fill(template, map) {
    return String(template).replace(/\{(\w+)\}/g, function (_, k) {
      return map[k] == null ? "" : String(map[k]);
    });
  }

  function gradeInfo(code) {
    var d = t();
    if (code === "excellent") return { cls: "excellent", text: d.grade_excellent };
    if (code === "good") return { cls: "good", text: d.grade_good };
    if (code === "weak") return { cls: "weak", text: d.grade_weak };
    return null;
  }

  function gradeHTML(code) {
    var g = gradeInfo(code);
    if (!g) return "";
    return '<span class="grade ' + g.cls + '">' + escapeHTML(g.text) + "</span>";
  }

  function threadsValue() {
    if (!info) return "…";
    var v = String(info.threads);
    if (info.p_cores > 0 && info.e_cores > 0) {
      v += " · " + info.p_cores + "P + " + info.e_cores + "E";
    }
    return v;
  }

  function freqValue() {
    var d = t();
    if (!info || !info.max_mhz) return "";
    if (info.max_mhz >= 1000) return fmtDigits(info.max_mhz / 1000, 1) + " " + d.ghz;
    return fmt(info.max_mhz) + " " + d.mhz_unit;
  }

  function renderSpecs() {
    var d = t();
    el("machine-title").textContent = d.machine;
    var cpu = info && info.cpu ? info.cpu : d.unknown_cpu;
    var gpu = info && info.gpu ? info.gpu : d.unknown_gpu;
    var ram = info ? fmt(info.ram_gb) + " " + d.gb : "…";
    var os = info ? (info.os + " " + info.arch) : "…";
    var html =
      fact(d.cpu, cpu) +
      fact(d.threads, threadsValue()) +
      fact(d.ram, ram) +
      fact(d.os, os) +
      fact(d.gpu, gpu);
    var freq = freqValue();
    if (freq) html += fact(d.mhz, freq);
    el("specs").innerHTML = html;
    var note = el("vm-note");
    if (info && info.is_vm) {
      note.hidden = false;
      note.textContent = d.vm;
    } else {
      note.hidden = true;
      note.textContent = "";
    }
    var batt = el("battery");
    if (info && info.on_battery) {
      batt.hidden = false;
      batt.textContent = d.battery;
    } else {
      batt.hidden = true;
      batt.textContent = "";
    }
  }

  function fact(k, v) {
    return '<div class="fact"><span class="k">' + escapeHTML(k) + '</span><span class="v">' + escapeHTML(v) + "</span></div>";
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

  function activeGrades() {
    var ram = scores ? scores.ram_grade : "";
    var disk = scores ? scores.disk_grade : "";
    if (server && server.ok && !server.skipped) {
      if (server.ram_grade) ram = server.ram_grade;
      if (server.disk_grade) disk = server.disk_grade;
    }
    return { ram: ram, disk: disk };
  }

  function kxText(value) {
    if (server && server.ok && !server.skipped && Number(value) > 0) return fmtKx(value);
    if (sending) return "…";
    return "—";
  }

  function renderTiles() {
    var d = t();
    if (!scores) {
      el("tiles").innerHTML = "";
      el("raw").innerHTML = "";
      return;
    }
    var g = activeGrades();
    var st = '<div class="tile"><div class="tile-h"><span>' + escapeHTML(d.one) + "</span></div><b class=\"num\">" + escapeHTML(kxText(server && server.kx_st)) + "</b></div>";
    var mt = '<div class="tile"><div class="tile-h"><span>' + escapeHTML(d.all) + "</span></div><b class=\"num\">" + escapeHTML(kxText(server && server.kx_mt)) + "</b></div>";
    var ram =
      '<div class="tile"><div class="tile-h"><span>' + escapeHTML(d.memory) + "</span>" + gradeHTML(g.ram) + "</div>" +
      '<b class="num">' + escapeHTML(fmtDigits(Number(scores.mem) / 1000, 1) + " " + d.gbps) + "</b></div>";
    var disk;
    if (scores.has_disk) {
      var small = Number(scores.disk_rand4k) * 4 / 1024;
      disk =
        '<div class="tile"><div class="tile-h"><span>' + escapeHTML(d.disk) + "</span>" + gradeHTML(g.disk) + "</div>" +
        diskLine(d.seq_read, fmt(scores.disk_seq_read) + " " + d.mbs, "") +
        diskLine(d.seq_write, fmt(scores.disk_seq_write) + " " + d.mbs, "") +
        diskLine(d.small_files, fmtDigits(small, 1) + " " + d.mbs, d.small_tip) +
        "</div>";
    } else {
      disk =
        '<div class="tile"><div class="tile-h"><span>' + escapeHTML(d.disk) + "</span></div>" +
        '<p class="miss">' + escapeHTML(d.disk_fail) + "</p></div>";
    }
    el("tiles").innerHTML = st + mt + ram + disk;
    renderRaw();
  }

  function diskLine(label, value, tip) {
    var name = tip
      ? '<span class="tip" title="' + escapeHTML(tip) + '">' + escapeHTML(label) + "</span>"
      : "<span>" + escapeHTML(label) + "</span>";
    return '<div class="disk-line">' + name + "<b>" + escapeHTML(value) + "</b></div>";
  }

  function renderRaw() {
    var d = t();
    var rows = [
      [d.one, fmt(scores.st) + " " + d.iter],
      [d.all, fmt(scores.mt) + " " + d.iter],
      [d.memory, fmt(scores.mem) + " " + d.mbs]
    ];
    if (scores.has_disk) {
      rows.push([d.seq_read, fmt(scores.disk_seq_read) + " " + d.mbs]);
      rows.push([d.seq_write, fmt(scores.disk_seq_write) + " " + d.mbs]);
      rows.push([d.small_files, fmt(scores.disk_rand4k) + " " + d.iops]);
      rows.push(["", scores.direct ? d.direct_yes : d.direct_no]);
    }
    if (scores.disk_err) rows.push([d.disk, scores.disk_err]);
    if (scores.warnings) {
      for (var i = 0; i < scores.warnings.length; i++) rows.push(["", scores.warnings[i]]);
    }
    el("raw").innerHTML = rows.map(function (row) {
      if (!row[0]) return "<div>" + escapeHTML(row[1]) + "</div>";
      return "<div>" + escapeHTML(row[0]) + " <b>" + escapeHTML(row[1]) + "</b></div>";
    }).join("");
  }

  function compareText() {
    if (!server || server.skipped) return "";
    var d = t();
    var name = server.similar_cpu || "";
    var hasPct = !!server.has_percentile;
    if (name && hasPct) return fill(d.both, { name: name, pct: fmtPct(server.percentile) });
    if (name) return fill(d.similar, { name: name });
    if (hasPct) return fill(d.faster, { pct: fmtPct(server.percentile) });
    return "";
  }

  function renderServer() {
    var d = t();
    var hero = el("hero");
    var status = el("status");
    var url = el("share-url");
    var cpuBox = el("cpu-line");
    cpuBox.innerHTML = "";
    if (server && server.ok && !server.skipped && Number(server.kx) > 0) {
      hero.hidden = false;
      el("kx").textContent = fmtKx(server.kx);
      var line = compareText();
      el("compare").hidden = !line;
      el("compare").textContent = line;
    } else if (sending) {
      hero.hidden = false;
      el("kx").textContent = "…";
      el("compare").hidden = true;
    } else {
      hero.hidden = true;
    }
    if (server && (server.cpu_slug || server.cpu_name)) {
      var label = server.cpu_name || server.cpu_slug;
      if (Number(server.cpu_score) > 0) {
        label += " — " + fmtKx(server.cpu_score) + " " + d.cpu_rank;
      }
      if (server.cpu_slug) {
        cpuBox.innerHTML = '<button type="button" class="cpu-link" id="cpu-link">' + escapeHTML(label) + "</button>";
        el("cpu-link").addEventListener("click", function () {
          openLink("https://kremnix.com/cpu/" + server.cpu_slug);
        });
      } else {
        cpuBox.innerHTML = '<p class="cpu-plain">' + escapeHTML(label) + "</p>";
      }
    }
    var message = "";
    var cls = "status";
    if (sending) {
      message = d.sending;
    } else if (server && server.skipped) {
      message = d.kept;
      cls += " quiet";
    } else if (server && server.message) {
      message = server.message;
      if (!server.ok || server.status === "rejected") cls += " bad";
    } else if (fail) {
      message = fail;
      cls += " bad";
    }
    status.className = cls;
    status.hidden = !message;
    status.textContent = message;
    if (server && server.share_url && server.ok) {
      url.hidden = false;
      url.textContent = server.share_url;
    } else {
      url.hidden = true;
      url.textContent = "";
    }
  }

  function renderDock() {
    var d = t();
    var html = "";
    if (state === "idle" || state === "loading") {
      html = '<button type="button" class="primary" id="start"' + (state === "idle" ? "" : " disabled") + ">" + escapeHTML(d.start) + "</button>";
    } else if (state === "run") {
      html = '<button type="button" class="primary" disabled>' + escapeHTML(d.measuring) + "</button>";
    } else {
      var failed = server && !server.ok && !sending;
      var link = server && server.ok && server.share_url && !server.skipped;
      if (failed) {
        html += '<button type="button" class="primary" id="retry">' + escapeHTML(d.retry) + "</button>";
      }
      if (link) {
        var copyLabel = Date.now() < copiedUntil ? d.copied : d.copy;
        html += '<button type="button" class="primary" id="copy">' + escapeHTML(copyLabel) + "</button>";
        html += '<button type="button" class="ghost" id="open">' + escapeHTML(d.open) + "</button>";
      }
      if (!failed && !link && state === "results" && !sending) {
        html += '<button type="button" class="primary" id="repeat">' + escapeHTML(d.repeat) + "</button>";
      } else {
        html += '<button type="button" class="ghost" id="repeat">' + escapeHTML(d.repeat) + "</button>";
      }
    }
    el("dock").innerHTML = html;
    bindDock();
  }

  function bindDock() {
    var start = el("start");
    if (start) start.addEventListener("click", onStart);
    var repeat = el("repeat");
    if (repeat) repeat.addEventListener("click", onRepeat);
    var retry = el("retry");
    if (retry) retry.addEventListener("click", onRetry);
    var copy = el("copy");
    if (copy) copy.addEventListener("click", onCopy);
    var open = el("open");
    if (open) open.addEventListener("click", function () {
      if (server && server.share_url) openLink(server.share_url);
    });
  }

  function render() {
    var d = t();
    document.documentElement.lang = lang;
    document.querySelectorAll(".lang button").forEach(function (btn) {
      btn.classList.toggle("on", btn.getAttribute("data-lang") === lang);
    });
    el("hint").textContent = d.hint;
    el("fine").textContent = d.fine;
    el("skip-label").textContent = d.skip;
    el("skip").checked = skip;
    el("more-label").textContent = d.more;
    el("ver").textContent = info && info.version ? "v" + info.version : "";
    renderSpecs();
    var showIdle = state === "idle" || state === "loading";
    el("idle").hidden = !showIdle;
    el("run").hidden = state !== "run";
    el("results").hidden = state !== "results" && state !== "fail";
    if (state === "run") {
      var pct = total > 0 ? Math.max(8, Math.min(100, Math.round((step / total) * 100))) : 8;
      el("fill").style.width = pct + "%";
      el("phase").textContent = d.phases[phase] || phase;
      renderSteps();
    }
    if (state === "results" || state === "fail") {
      renderTiles();
      renderServer();
    }
    renderDock();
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
    window.open(url, "_blank", "noopener");
  }

  function onStart() {
    if (state !== "idle") return;
    gen++;
    state = "run";
    phase = "warmup";
    step = 0;
    scores = null;
    server = null;
    fail = "";
    sending = false;
    copiedUntil = 0;
    render();
    window.go.main.App.RunBench().catch(function (err) {
      state = "fail";
      fail = (err && err.message) || t().bench_fail;
      render();
    });
  }

  function onRepeat() {
    gen++;
    state = "idle";
    scores = null;
    server = null;
    fail = "";
    sending = false;
    phase = "";
    copiedUntil = 0;
    el("fill").style.width = "0%";
    el("more").open = false;
    render();
  }

  function submit(mine) {
    sending = true;
    render();
    window.go.main.App.Submit(lang).then(function (view) {
      if (mine !== gen) return;
      sending = false;
      server = view || { ok: false, message: t().bench_fail };
      render();
    }).catch(function (err) {
      if (mine !== gen) return;
      sending = false;
      server = { ok: false, message: (err && err.message) || t().bench_fail };
      render();
    });
  }

  function onRetry() {
    if (sending) return;
    submit(gen);
  }

  function onCopy() {
    if (!server || !server.share_url) return;
    var url = server.share_url;
    var mark = function () {
      copiedUntil = Date.now() + 1400;
      render();
      setTimeout(function () {
        if (Date.now() >= copiedUntil) render();
      }, 1500);
    };
    var fallback = function () {
      if (navigator.clipboard && navigator.clipboard.writeText) {
        navigator.clipboard.writeText(url).then(mark).catch(function () {});
      }
    };
    if (window.go && window.go.main && window.go.main.App && window.go.main.App.CopyText) {
      Promise.resolve(window.go.main.App.CopyText(url)).then(mark).catch(fallback);
      return;
    }
    fallback();
  }

  document.querySelectorAll(".lang button").forEach(function (btn) {
    btn.addEventListener("click", function () {
      setLang(btn.getAttribute("data-lang"));
    });
  });

  el("skip").addEventListener("change", function () {
    skip = el("skip").checked;
    if (window.go && window.go.main && window.go.main.App && window.go.main.App.SetSkipSubmit) {
      window.go.main.App.SetSkipSubmit(skip);
    }
  });

  window.addEventListener("dragover", function (e) { e.preventDefault(); });
  window.addEventListener("drop", function (e) { e.preventDefault(); });

  function onResult(view) {
    var mine = gen;
    scores = view;
    state = "results";
    fail = "";
    el("fill").style.width = "100%";
    if (skip) {
      sending = false;
      server = { ok: true, skipped: true };
      render();
      return;
    }
    server = null;
    submit(mine);
  }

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
      window.runtime.EventsOn("result", onResult);
      window.runtime.EventsOn("bench-error", function (payload) {
        state = "fail";
        sending = false;
        var code = payload && payload.code;
        fail = (code && t()[code]) || t().bench_fail;
        if (payload && payload.detail) fail += " " + payload.detail;
        render();
      });
    }
    var sys = window.go.main.App.System();
    var prefs = window.go.main.App.Prefs ? window.go.main.App.Prefs() : Promise.resolve(null);
    Promise.all([sys, prefs]).then(function (pair) {
      info = pair[0];
      if (pair[1] && pair[1].skip_submit) skip = true;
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
