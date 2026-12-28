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
      disk_hw: "Диск",
      kernel: "ядро {v}",
      unified_mem: "общая с видео",
      gpu_shared: "{n} под видео",
      ram_visible: "установлено {inst}, системе видно {vis} ГБ",
      ram_more: "Подробнее о памяти",
      ram_busy: "Запрос пароля…",
      disk_nvme: "NVMe",
      disk_sata: "SATA SSD",
      disk_hdd: "HDD",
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
      disk_hw: "Disk",
      kernel: "kernel {v}",
      unified_mem: "shared with graphics",
      gpu_shared: "{n} for graphics",
      ram_visible: "installed {inst}, {vis} GB visible to the OS",
      ram_more: "Memory details",
      ram_busy: "Asking for a password…",
      disk_nvme: "NVMe",
      disk_sata: "SATA SSD",
      disk_hdd: "HDD",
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
  var readingMem = false;
  var hwEpoch = 0;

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

  function gbText(n) {
    var v = Number(n);
    if (!isFinite(v)) return "";
    var text = Math.abs(v - Math.round(v)) < 0.05 ? fmt(Math.round(v)) : fmtDigits(v, 1);
    return text + " " + t().gb;
  }

  function diskKind(code) {
    var d = t();
    if (code === "nvme") return d.disk_nvme;
    if (code === "sata_ssd") return d.disk_sata;
    if (code === "hdd") return d.disk_hdd;
    return "";
  }

  function groupMods(mods) {
    var out = [];
    for (var i = 0; i < mods.length; i++) {
      var m = mods[i];
      var size = Number(m.size_gb) || 0;
      var type = m.type || "";
      var mhz = Number(m.mhz) || 0;
      var found = null;
      for (var j = 0; j < out.length; j++) {
        if (out[j].size === size && out[j].type === type && out[j].mhz === mhz) found = out[j];
      }
      if (found) found.count++;
      else out.push({ count: 1, size: size, type: type, mhz: mhz });
    }
    return out;
  }

  function ramParts() {
    var d = t();
    if (!info) return { main: "…", sub: "", tip: "", extra: "" };
    var main = info.ram_gb ? gbText(info.ram_gb) : (info.pending ? "…" : "");
    var mods = info.ram_modules || [];
    if (info.unified) {
      main = info.ram_gb ? gbText(info.ram_gb) : main;
      if (info.ram_type) main += " " + info.ram_type;
      main += ", " + d.unified_mem;
    } else if (mods.length) {
      var groups = groupMods(mods);
      if (groups.length === 1) {
        var g = groups[0];
        main = g.count > 1 ? fmt(g.count) + " × " + gbText(g.size) : gbText(g.size);
        if (g.type) main += " " + g.type;
        if (g.mhz) main += "-" + g.mhz;
      } else {
        main = mods.map(function (m) {
          var s = gbText(m.size_gb);
          if (m.type) s += " " + m.type;
          if (m.mhz) s += "-" + m.mhz;
          return s;
        }).join(" + ");
      }
    } else if (info.ram_type) {
      main = (info.ram_gb ? gbText(info.ram_gb) + " " : "") + info.ram_type;
      if (info.ram_mhz) main += "-" + info.ram_mhz;
    }
    var sub = "";
    if (!info.unified && info.installed_gb && info.ram_gb && Math.abs(Number(info.installed_gb) - Number(info.ram_gb)) >= 0.75) {
      sub = fill(d.ram_visible, { inst: gbText(info.installed_gb), vis: fmt(info.ram_gb) });
    }
    var extra = "";
    if (info.memory_more) {
      extra = '<button type="button" class="ram-more" id="ram-more"' + (readingMem ? " disabled" : "") + ">" +
        escapeHTML(readingMem ? d.ram_busy : d.ram_more) + "</button>";
    }
    var vendors = mods.map(function (m) { return m.vendor || ""; }).filter(Boolean);
    var tip = main;
    if (sub) tip += " · " + sub;
    if (vendors.length) tip += " · " + vendors.join(", ");
    return { main: main, sub: sub, tip: tip, extra: extra };
  }

  function osParts() {
    if (!info) return { main: "…", sub: "", tip: "" };
    var d = t();
    var main = info.os_name || info.os || (info.pending ? "…" : "");
    var bits = [];
    if (info.kernel) bits.push(fill(d.kernel, { v: info.kernel }));
    else if (info.os_version) bits.push(info.os_version);
    if (info.arch) bits.push(info.arch);
    var sub = bits.join(" · ");
    return { main: main, sub: sub, tip: [main, sub].filter(Boolean).join(" · ") };
  }

  function renderSpecs() {
    var d = t();
    el("machine-title").textContent = d.machine;
    var cpu = info && info.cpu ? info.cpu : (info && info.pending ? "…" : d.unknown_cpu);
    var gpu = info && info.gpu ? info.gpu : (info && info.pending ? "…" : d.unknown_gpu);
    var gpuSub = "";
    if (info && Number(info.gpu_shared_gb) > 0 && !info.unified) {
      gpuSub = fill(d.gpu_shared, { n: gbText(info.gpu_shared_gb) });
    }
    var ram = ramParts();
    var os = osParts();
    var html =
      fact(d.cpu, cpu, "", cpu) +
      fact(d.threads, threadsValue(), "", threadsValue()) +
      fact(d.ram, ram.main, ram.sub, ram.tip, ram.extra) +
      fact(d.os, os.main, os.sub, os.tip);
    if (info && (info.disk_model || info.disk_type)) {
      var kind = diskKind(info.disk_type);
      var diskMain = info.disk_model || kind;
      var diskSub = info.disk_model && kind ? kind : "";
      html += fact(d.disk_hw, diskMain, diskSub, [diskMain, diskSub].filter(Boolean).join(" · "));
    }
    html += fact(d.gpu, gpu, gpuSub, [gpu, gpuSub].filter(Boolean).join(" · "));
    var freq = freqValue();
    if (freq) html += fact(d.mhz, freq, "", freq);
    el("specs").innerHTML = html;
    var more = el("ram-more");
    if (more) more.addEventListener("click", onMemory);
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

  function fact(k, main, sub, tip, extra) {
    var v = '<span class="v1">' + escapeHTML(main || "") + "</span>";
    if (sub) v += '<span class="v2">' + escapeHTML(sub) + "</span>";
    if (extra) v += extra;
    var title = tip ? ' title="' + escapeHTML(tip) + '"' : "";
    return '<div class="fact"><span class="k">' + escapeHTML(k) + '</span><span class="v"' + title + ">" + v + "</span></div>";
  }

  function onMemory() {
    if (readingMem) return;
    if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.ReadMemory) return;
    readingMem = true;
    render();
    window.go.main.App.ReadMemory().then(function (view) {
      readingMem = false;
      if (view) {
        hwEpoch++;
        info = view;
      }
      render();
    }).catch(function () {
      readingMem = false;
      render();
    });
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
      window.runtime.EventsOn("system", function (view) {
        if (!view) return;
        hwEpoch++;
        info = view;
        if (state === "loading") state = "idle";
        render();
      });
      window.runtime.EventsOn("bench-error", function (payload) {
        state = "fail";
        sending = false;
        var code = payload && payload.code;
        fail = (code && t()[code]) || t().bench_fail;
        if (payload && payload.detail) fail += " " + payload.detail;
        render();
      });
    }
    var epoch = hwEpoch;
    var sys = window.go.main.App.System();
    var prefs = window.go.main.App.Prefs ? window.go.main.App.Prefs() : Promise.resolve(null);
    Promise.all([sys, prefs]).then(function (pair) {
      if (hwEpoch === epoch) info = pair[0];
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
