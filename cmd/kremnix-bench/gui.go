//go:build gui

package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/ssemenyakin-git/kremnix-bench/internal/bench"
	"github.com/ssemenyakin-git/kremnix-bench/internal/config"
	"github.com/ssemenyakin-git/kremnix-bench/internal/grade"
	"github.com/ssemenyakin-git/kremnix-bench/internal/i18n"
	"github.com/ssemenyakin-git/kremnix-bench/internal/submit"
	"github.com/ssemenyakin-git/kremnix-bench/internal/sysinfo"
)

//go:embed all:frontend/dist
var assets embed.FS

// The window stays open until the user closes it. Nothing in the benchmark
// or the upload path calls runtime.Quit.

func runGUI() int {
	app := &App{}
	err := wails.Run(&options.App{
		Title:     "Kremnix Bench",
		Width:     1100,
		Height:    700,
		MinWidth:  960,
		MinHeight: 640,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 12, G: 14, B: 18, A: 255},
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
		Windows: &windows.Options{
			Theme: windows.Dark,
		},
		Mac: &mac.Options{
			Appearance: mac.NSAppearanceNameDarkAqua,
			About: &mac.AboutInfo{
				Title:   "Kremnix Bench",
				Message: "Kremnix Bench " + version,
			},
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	return 0
}

// App is the bound GUI API.
type App struct {
	ctx        context.Context
	mu         sync.Mutex
	running    bool
	sending    bool
	ready      bool
	readyCh    chan struct{}
	fastReady  bool
	fast       sysinfo.Info
	prefsReady bool
	prefs      config.File
	info       sysinfo.Info
	memHW      sysinfo.Hardware
	memOK      bool
	res        *bench.Result
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.readyCh = make(chan struct{})
	go func() {
		defer close(a.readyCh)
		info := sysinfo.CollectFast()
		func() {
			defer func() { recover() }()
			info = sysinfo.Collect()
		}()
		a.mu.Lock()
		if a.memOK {
			info.Apply(a.memHW)
		}
		a.info = info
		a.ready = true
		view := systemView(a.info)
		a.mu.Unlock()
		runtime.EventsEmit(ctx, "system", view)
	}()
}

// SystemView is the machine card shown before the run.
type SystemView struct {
	CPU         string              `json:"cpu"`
	Threads     int                 `json:"threads"`
	RAMGB       int                 `json:"ram_gb"`
	OS          string              `json:"os"`
	Arch        string              `json:"arch"`
	GPU         string              `json:"gpu"`
	GPUs        []string            `json:"gpus"`
	OnBattery   bool                `json:"on_battery"`
	IsVM        bool                `json:"is_vm"`
	PCores      int                 `json:"p_cores"`
	ECores      int                 `json:"e_cores"`
	MaxMHz      int                 `json:"max_mhz"`
	OSName      string              `json:"os_name"`
	OSVersion   string              `json:"os_version"`
	Kernel      string              `json:"kernel"`
	RAMModules  []sysinfo.RAMModule `json:"ram_modules"`
	RAMType     string              `json:"ram_type"`
	RAMMHz      int                 `json:"ram_mhz"`
	GPUSharedGB float64             `json:"gpu_shared_gb"`
	DiskModel   string              `json:"disk_model"`
	DiskType    string              `json:"disk_type"`
	Unified     bool                `json:"unified"`
	MemoryMore  bool                `json:"memory_more"`
	InstalledGB float64             `json:"installed_gb"`
	Pending     bool                `json:"pending"`
	Version     string              `json:"version"`
}

// PrefsView is the checkbox the window remembers between launches.
type PrefsView struct {
	SkipSubmit bool `json:"skip_submit"`
}

// System reads the machine once and returns it.
func (a *App) System() SystemView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ready {
		return systemView(a.info)
	}
	if !a.fastReady {
		a.fast = sysinfo.CollectFast()
		a.fastReady = true
	}
	view := systemView(a.fast)
	view.Pending = true
	return view
}

// ReadMemory asks Linux for DIMM details. It may show a password prompt
// and does not run as part of the benchmark.
func (a *App) ReadMemory() SystemView {
	hw, ok := sysinfo.RefreshMemory()
	a.mu.Lock()
	if ok {
		a.memHW = hw
		a.memOK = true
		if a.ready {
			a.info.Apply(hw)
		}
	}
	ready := a.ready
	a.mu.Unlock()
	if !ready && a.readyCh != nil {
		select {
		case <-a.readyCh:
		case <-time.After(15 * time.Second):
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ready {
		return systemView(a.info)
	}
	if a.fastReady {
		view := systemView(a.fast)
		view.Pending = true
		return view
	}
	return systemView(sysinfo.CollectFast())
}

func systemView(info sysinfo.Info) SystemView {
	return SystemView{
		CPU:         info.CPUBrand,
		Threads:     info.Threads,
		RAMGB:       info.RAMGB,
		OS:          info.OS,
		Arch:        info.Arch,
		GPU:         info.GPU,
		GPUs:        info.GPUs,
		OnBattery:   info.OnBattery,
		IsVM:        info.IsVM,
		PCores:      info.PCores,
		ECores:      info.ECores,
		MaxMHz:      info.MaxMHz,
		OSName:      info.OSName,
		OSVersion:   info.OSVersion,
		Kernel:      info.Kernel,
		RAMModules:  modulesOrEmpty(info.RAMModules),
		RAMType:     info.RAMType,
		RAMMHz:      info.RAMMHz,
		GPUSharedGB: info.GPUSharedGB,
		DiskModel:   info.DiskModel,
		DiskType:    info.DiskType,
		Unified:     info.Unified,
		MemoryMore:  info.MemoryMore,
		InstalledGB: info.InstalledGB,
		Version:     version,
	}
}

func modulesOrEmpty(mods []sysinfo.RAMModule) []sysinfo.RAMModule {
	if mods == nil {
		return []sysinfo.RAMModule{}
	}
	return mods
}

// Prefs returns the saved "don't send" choice. The default is to send.
func (a *App) Prefs() PrefsView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.prefsReady {
		a.prefs = config.Load()
		a.prefsReady = true
	}
	return PrefsView{SkipSubmit: a.prefs.SkipSubmit}
}

// SetSkipSubmit stores the checkbox in the user config directory.
func (a *App) SetSkipSubmit(skip bool) {
	a.mu.Lock()
	a.prefs.SkipSubmit = skip
	a.prefsReady = true
	a.mu.Unlock()
	_ = config.Save(config.File{SkipSubmit: skip})
}

// Progress is one subtest starting.
type Progress struct {
	Phase string `json:"phase"`
	Step  int    `json:"step"`
	Total int    `json:"total"`
}

// ScoreView is the finished run, before any upload.
type ScoreView struct {
	ST           int64    `json:"st"`
	MT           int64    `json:"mt"`
	Mem          int64    `json:"mem"`
	DiskSeqRead  int64    `json:"disk_seq_read"`
	DiskSeqWrite int64    `json:"disk_seq_write"`
	DiskRand4k   int64    `json:"disk_rand4k"`
	HasDisk      bool     `json:"has_disk"`
	Direct       bool     `json:"direct"`
	DiskErr      string   `json:"disk_err"`
	Warnings     []string `json:"warnings"`
	RAMGrade     string   `json:"ram_grade"`
	DiskGrade    string   `json:"disk_grade"`
}

// RunBench starts the measurement. Progress and the result are events.
// The call returns as soon as the run is scheduled.
func (a *App) RunBench() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ctx == nil {
		return errors.New("not ready")
	}
	if a.running {
		return errors.New("running")
	}
	var info sysinfo.Info
	if a.ready {
		info = a.info
	} else {
		if !a.fastReady {
			a.fast = sysinfo.CollectFast()
			a.fastReady = true
		}
		info = a.fast
	}
	a.running = true
	a.res = nil
	ctx := a.ctx
	go a.measure(ctx, info)
	return nil
}

func (a *App) measure(ctx context.Context, info sysinfo.Info) {
	defer func() {
		if rec := recover(); rec != nil {
			runtime.EventsEmit(ctx, "bench-error", map[string]string{
				"code":   "bench_fail",
				"detail": fmt.Sprint(rec),
			})
		}
		a.mu.Lock()
		a.running = false
		a.mu.Unlock()
	}()

	const total = 7
	step := 0
	cfg := bench.DefaultConfig(info.Threads, info.RAMBytes)
	cfg.Log = func(phase string) {
		step++
		runtime.EventsEmit(ctx, "progress", Progress{Phase: phase, Step: step, Total: total})
	}
	runCtx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	res, err := bench.Run(runCtx, cfg)
	if err != nil {
		runtime.EventsEmit(ctx, "bench-error", map[string]string{
			"code":   "bench_fail",
			"detail": err.Error(),
		})
		return
	}
	a.mu.Lock()
	a.res = &res
	a.mu.Unlock()
	runtime.EventsEmit(ctx, "result", scoreView(res))
}

func scoreView(res bench.Result) ScoreView {
	view := ScoreView{
		ST:       res.ST,
		MT:       res.MT,
		Mem:      res.Mem,
		DiskErr:  res.DiskErr,
		Warnings: res.Warnings,
	}
	if view.Warnings == nil {
		view.Warnings = []string{}
	}
	view.RAMGrade = grade.RAM(res.Mem)
	if res.Disk != nil {
		view.HasDisk = true
		view.Direct = res.Disk.Direct
		view.DiskSeqRead = res.Disk.SeqRead
		view.DiskSeqWrite = res.Disk.SeqWrite
		view.DiskRand4k = res.Disk.Rand4K
		view.DiskGrade = grade.Disk(res.Disk.SeqRead, res.Disk.Rand4K)
	}
	return view
}

// SubmitView is the server reply, or a human-readable error.
type SubmitView struct {
	OK            bool    `json:"ok"`
	Status        string  `json:"status"`
	Kx            float64 `json:"kx"`
	KxST          float64 `json:"kx_st"`
	KxMT          float64 `json:"kx_mt"`
	ShareURL      string  `json:"share_url"`
	Message       string  `json:"message"`
	CPUSlug       string  `json:"cpu_slug"`
	CPUName       string  `json:"cpu_name"`
	CPUScore      float64 `json:"cpu_score"`
	Percentile    float64 `json:"percentile"`
	HasPercentile bool    `json:"has_percentile"`
	SimilarCPU    string  `json:"similar_cpu"`
	RAMGrade      string  `json:"ram_grade"`
	DiskGrade     string  `json:"disk_grade"`
}

// Submit posts the last result. It does nothing until the user calls it.
func (a *App) Submit(lang string) SubmitView {
	l := i18n.Parse(lang)
	a.mu.Lock()
	if a.sending {
		a.mu.Unlock()
		return SubmitView{Message: i18n.T(l, "sending")}
	}
	if a.running || a.res == nil {
		a.mu.Unlock()
		return SubmitView{Message: i18n.T(l, "bench_fail")}
	}
	res := *a.res
	ch := a.readyCh
	a.sending = true
	a.mu.Unlock()
	if ch != nil {
		select {
		case <-ch:
		default:
			select {
			case <-ch:
			case <-time.After(2 * time.Second):
			}
		}
	}
	a.mu.Lock()
	info := a.fast
	if a.ready {
		info = a.info
	}
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.sending = false
		a.mu.Unlock()
	}()

	payload := buildPayload(info, res)
	postCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	server, err := submit.Post(postCtx, submit.DefaultAPI, payload, nil)
	if err != nil {
		return submitFailure(l, err)
	}
	view := SubmitView{
		OK:            true,
		Status:        server.Status,
		KxST:          server.KxST,
		KxMT:          server.KxMT,
		CPUSlug:       server.CPUSlug,
		Kx:            server.Kx,
		Percentile:    server.Percentile,
		HasPercentile: server.HasPercentile,
		SimilarCPU:    server.SimilarName,
		RAMGrade:      server.RAMGrade,
		DiskGrade:     server.DiskGrade,
	}
	if server.Status == "rejected" {
		reason := server.RejectReason
		if reason == "outlier" {
			reason = i18n.T(l, "outlier")
		}
		if reason == "" {
			reason = "rejected"
		}
		view.Message = i18n.F(l, "rejected", reason)
	} else {
		view.Message = i18n.T(l, "sent_anon")
	}
	// Overall kx still comes from GET when the POST body does not include it.
	// The same reply fills the catalogue line and any grade the POST left out.
	if server.UUID != "" && (!server.KxSet || view.CPUName == "" || view.SimilarCPU == "" || !view.HasPercentile || server.ResultURL == "") {
		if rec, err := submit.GetBench(postCtx, submit.DefaultAPI, server.UUID, nil); err == nil && rec != nil {
			if !server.KxSet && rec.Kx > 0 {
				view.Kx = rec.Kx
			}
			if rec.CPU != nil {
				if view.CPUSlug == "" && rec.CPU.Slug != "" {
					view.CPUSlug = rec.CPU.Slug
				}
				if view.CPUName == "" {
					view.CPUName = rec.CPU.Name
				}
				if view.CPUScore == 0 {
					view.CPUScore = rec.CPU.Score
				}
			}
			if view.SimilarCPU == "" && rec.Similar != nil {
				view.SimilarCPU = rec.Similar.Name
			}
			if !view.HasPercentile && rec.Percentile.Set {
				view.HasPercentile = true
				view.Percentile = rec.Percentile.Value
			}
			if view.RAMGrade == "" {
				view.RAMGrade = rec.RAMGrade
			}
			if view.DiskGrade == "" {
				view.DiskGrade = rec.DiskGrade
			}
			if server.ResultURL == "" {
				server.ResultURL = rec.ResultURL
			}
		}
	}
	view.ShareURL = submit.ResultLink(server.ResultURL, server.UUID)
	return view
}

func submitFailure(lang i18n.Lang, err error) SubmitView {
	if le, ok := submit.AsLocal(err); ok {
		if le.Code == "size" {
			return SubmitView{Message: i18n.T(lang, "local_size")}
		}
		return SubmitView{Message: i18n.F(lang, "local_invalid", i18n.ErrorText(lang, le.Code))}
	}
	var api *submit.APIError
	if errors.As(err, &api) {
		return SubmitView{Message: i18n.F(lang, "err_http", api.Status, i18n.ErrorText(lang, api.Code))}
	}
	return SubmitView{Message: i18n.F(lang, "net", err)}
}

// OpenLink opens an https kremnix.com link in the system browser.
func (a *App) OpenLink(url string) {
	if a.ctx == nil || !submit.AllowedKremnixURL(url) {
		return
	}
	runtime.BrowserOpenURL(a.ctx, url)
}

// CopyText puts a kremnix.com link on the clipboard.
func (a *App) CopyText(text string) {
	if a.ctx == nil || !submit.AllowedKremnixURL(text) {
		return
	}
	_ = runtime.ClipboardSetText(a.ctx, text)
}
