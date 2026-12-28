package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/ssemenyakin-git/kremnix-bench/internal/bench"
	"github.com/ssemenyakin-git/kremnix-bench/internal/i18n"
	"github.com/ssemenyakin-git/kremnix-bench/internal/submit"
	"github.com/ssemenyakin-git/kremnix-bench/internal/sysinfo"
)

// version is the app_version sent to the server. Release builds may
// override it with -X main.version=...
var version = "0.4.0"

func main() {
	args := os.Args[1:]
	if wantCLI(args) {
		attachParentConsole()
		os.Exit(run(args, os.Stdin, os.Stdout, os.Stderr))
	}
	os.Exit(runGUI())
}

// wantCLI reports whether this process was started as a script.
// A double-clicked GUI launch has no arguments. macOS may pass -psn_.
func wantCLI(args []string) bool {
	for _, a := range args {
		if strings.HasPrefix(a, "-psn_") {
			continue
		}
		return true
	}
	return false
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	prepareConsole()
	fs := flag.NewFlagSet("kremnix-bench", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	langFlag := fs.String("lang", "ru", "")
	dry := fs.Bool("dry-run", false, "")
	api := fs.String("api", submit.DefaultAPI, "")
	showVersion := fs.Bool("version", false, "")
	_ = fs.Bool("cli", false, "")
	if err := fs.Parse(args); err != nil {
		lang := i18n.RU
		if langFlag != nil && strings.TrimSpace(*langFlag) != "" {
			lang = i18n.Parse(*langFlag)
		}
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, i18n.T(lang, "usage"))
			return 0
		}
		fmt.Fprintln(stderr, err.Error())
		fmt.Fprint(stderr, i18n.T(lang, "usage"))
		return 2
	}
	lang := i18n.Parse(*langFlag)
	if *showVersion {
		fmt.Fprintf(stdout, "kremnix-bench %s\n", version)
		return 0
	}
	if fs.NArg() != 0 {
		fmt.Fprint(stderr, i18n.T(lang, "usage"))
		return 2
	}
	apiURL := strings.TrimSpace(*api)
	if !validAPI(apiURL) {
		fmt.Fprintln(stderr, i18n.T(lang, "bad_api"))
		return 2
	}

	in := bufio.NewReader(stdin)
	code := execute(lang, apiURL, *dry, in, stdin, stdout, stderr)
	if runtime.GOOS == "windows" && isTerminal(stdin) {
		fmt.Fprintln(stdout, i18n.T(lang, "press_enter"))
		_, _ = in.ReadString('\n')
	}
	return code
}

func execute(lang i18n.Lang, apiURL string, dry bool, in *bufio.Reader, stdin io.Reader, stdout, stderr io.Writer) int {
	fmt.Fprintln(stdout, i18n.F(lang, "banner", version))
	info := sysinfo.Collect()
	cpu := info.CPUBrand
	if cpu == "" {
		cpu = i18n.T(lang, "cpu_unknown")
	}
	gpu := info.GPU
	if gpu == "" {
		gpu = i18n.T(lang, "gpu_unknown")
	}
	fmt.Fprintln(stdout, i18n.F(lang, "label_cpu", cpu))
	fmt.Fprintln(stdout, i18n.F(lang, "label_threads", info.Threads))
	fmt.Fprintln(stdout, i18n.F(lang, "label_ram", info.RAMGB))
	printMemory(lang, info, stdout)
	osName, osTail := osLabel(lang, info)
	fmt.Fprintln(stdout, i18n.F(lang, "label_os", osName, osTail))
	fmt.Fprintln(stdout, i18n.F(lang, "label_gpu", gpu))
	if info.GPUSharedGB > 0 && !info.Unified {
		fmt.Fprintln(stdout, i18n.F(lang, "label_gpu_mem", info.GPUSharedGB))
	}
	if info.DiskModel != "" || info.DiskType != "" {
		fmt.Fprintln(stdout, i18n.F(lang, "label_disk", diskLabel(info)))
	}
	if info.OnBattery {
		fmt.Fprintln(stdout, i18n.T(lang, "on_battery"))
	}
	if info.IsVM {
		fmt.Fprintln(stdout, i18n.T(lang, "is_vm"))
	}
	if info.PCores > 0 && info.ECores > 0 {
		fmt.Fprintln(stdout, i18n.F(lang, "label_cores", info.PCores, info.ECores))
	}
	if info.MaxMHz > 0 {
		fmt.Fprintln(stdout, i18n.F(lang, "label_mhz", info.MaxMHz))
	}

	cfg := bench.DefaultConfig(info.Threads, info.RAMBytes)
	cfg.Log = func(phase string) {
		key := "phase_" + phase
		msg := i18n.T(lang, key)
		if msg == key {
			msg = phase
		}
		fmt.Fprintln(stdout, msg)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	res, err := bench.Run(ctx, cfg)
	if err != nil {
		fmt.Fprintln(stderr, i18n.T(lang, "bench_fail"))
		fmt.Fprintln(stderr, err.Error())
		return 1
	}
	printResults(lang, res, stdout)

	payload := buildPayload(info, res)

	if dry {
		return printPayload(lang, payload, true, stdout, stderr)
	}
	if err := submit.Validate(payload); err != nil {
		return printLocal(lang, err, stderr)
	}
	if info.CPUBrand == "" {
		fmt.Fprintln(stdout, i18n.T(lang, "no_brand"))
	}
	if !isTerminal(stdin) {
		fmt.Fprintln(stdout, i18n.T(lang, "notty"))
		return 0
	}
	fmt.Fprint(stdout, i18n.F(lang, "ask", apiURL))
	line, err := in.ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		fmt.Fprintln(stdout)
		fmt.Fprintln(stdout, i18n.T(lang, "declined"))
		return 0
	}
	if !i18n.Affirmative(line) {
		fmt.Fprintln(stdout, i18n.T(lang, "declined"))
		return 0
	}
	fmt.Fprintln(stdout, i18n.T(lang, "sending"))
	postCtx, postCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer postCancel()
	server, err := submit.Post(postCtx, apiURL, payload, nil)
	if err != nil {
		return printPostError(lang, err, stderr)
	}
	printServer(lang, server, stdout)
	return 0
}

func printResults(lang i18n.Lang, res bench.Result, stdout io.Writer) {
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, i18n.T(lang, "results"))
	fmt.Fprintln(stdout, i18n.F(lang, "row", "st", res.ST, i18n.T(lang, "unit_iter")))
	fmt.Fprintln(stdout, i18n.F(lang, "row", "mt", res.MT, i18n.T(lang, "unit_iter")))
	fmt.Fprintln(stdout, i18n.F(lang, "row", "mem", res.Mem, i18n.T(lang, "unit_mbs")))
	if res.Disk != nil {
		fmt.Fprintln(stdout, i18n.F(lang, "row", "disk_seq_read", res.Disk.SeqRead, i18n.T(lang, "unit_mbs")))
		fmt.Fprintln(stdout, i18n.F(lang, "row", "disk_seq_write", res.Disk.SeqWrite, i18n.T(lang, "unit_mbs")))
		fmt.Fprintln(stdout, i18n.F(lang, "row", "disk_rand4k", res.Disk.Rand4K, i18n.T(lang, "unit_iops")))
		if res.Disk.Direct {
			fmt.Fprintln(stdout, i18n.T(lang, "direct_yes"))
		} else {
			fmt.Fprintln(stdout, i18n.T(lang, "direct_no"))
			fmt.Fprintln(stdout, i18n.T(lang, "cache_warn"))
		}
	}
	if res.DiskErr != "" {
		fmt.Fprintln(stdout, i18n.F(lang, "disk_fail", res.DiskErr))
	}
	if v, ok := res.Extra["gpu"]; ok {
		fmt.Fprintln(stdout, i18n.F(lang, "row_float", "gpu", v, i18n.T(lang, "unit_gflops")))
	}
	if v, ok := res.Extra["ai_pp"]; ok {
		fmt.Fprintln(stdout, i18n.F(lang, "row_float", "ai_pp", v, i18n.T(lang, "unit_tps")))
	}
	if v, ok := res.Extra["ai_tg"]; ok {
		fmt.Fprintln(stdout, i18n.F(lang, "row_float", "ai_tg", v, i18n.T(lang, "unit_tps")))
	}
	for _, w := range res.Warnings {
		fmt.Fprintln(stdout, i18n.F(lang, "warn", w))
	}
}

func diskField(res bench.Result, which int) *int64 {
	if res.Disk == nil {
		return nil
	}
	var v int64
	switch which {
	case 0:
		v = res.Disk.SeqRead
	case 1:
		v = res.Disk.SeqWrite
	default:
		v = res.Disk.Rand4K
	}
	if v <= 0 {
		return nil
	}
	return &v
}

func extraFloat(res bench.Result, key string) *float64 {
	v, ok := res.Extra[key]
	if !ok || v <= 0 {
		return nil
	}
	return &v
}

func printPayload(lang i18n.Lang, p submit.Payload, dry bool, stdout, stderr io.Writer) int {
	if dry {
		fmt.Fprintln(stdout, i18n.T(lang, "dry"))
	}
	body, err := submit.MarshalIndent(p)
	if err != nil {
		fmt.Fprintln(stderr, err.Error())
		return 1
	}
	fmt.Fprintln(stdout, string(body))
	if err := submit.Validate(p); err != nil {
		return printLocal(lang, err, stderr)
	}
	return 0
}

func printLocal(lang i18n.Lang, err error, stderr io.Writer) int {
	if le, ok := submit.AsLocal(err); ok {
		if le.Code == "size" {
			fmt.Fprintln(stderr, i18n.T(lang, "local_size"))
			return 1
		}
		fmt.Fprintln(stderr, i18n.F(lang, "local_invalid", i18n.ErrorText(lang, le.Code)))
		return 1
	}
	fmt.Fprintln(stderr, err.Error())
	return 1
}

func printPostError(lang i18n.Lang, err error, stderr io.Writer) int {
	if le, ok := submit.AsLocal(err); ok {
		return printLocal(lang, le, stderr)
	}
	var api *submit.APIError
	if errors.As(err, &api) {
		fmt.Fprintln(stderr, i18n.F(lang, "err_http", api.Status, i18n.ErrorText(lang, api.Code)))
		return 1
	}
	fmt.Fprintln(stderr, i18n.F(lang, "net", err))
	return 1
}

func printServer(lang i18n.Lang, res *submit.ServerResult, stdout io.Writer) {
	if res.Status == "rejected" {
		reason := res.RejectReason
		if reason == "outlier" {
			reason = i18n.T(lang, "outlier")
		}
		if reason == "" {
			reason = "rejected"
		}
		fmt.Fprintln(stdout, i18n.F(lang, "rejected", reason))
	} else {
		fmt.Fprintln(stdout, i18n.T(lang, "accepted"))
	}
	fmt.Fprintln(stdout, i18n.F(lang, "kx_st", res.KxST))
	fmt.Fprintln(stdout, i18n.F(lang, "kx_mt", res.KxMT))
	if res.CPUSlug != "" {
		fmt.Fprintln(stdout, i18n.F(lang, "slug", res.CPUSlug))
	}
	if link, ok := submit.ShareURL(res.UUID); ok {
		fmt.Fprintln(stdout, i18n.F(lang, "share", link))
	}
}

func osLabel(lang i18n.Lang, info sysinfo.Info) (string, string) {
	name := info.OS
	if info.OSName != "" {
		name = info.OSName
	}
	var tail []string
	if info.Kernel != "" {
		tail = append(tail, i18n.F(lang, "kernel", info.Kernel))
	} else if info.OSVersion != "" {
		tail = append(tail, info.OSVersion)
	}
	if info.Arch != "" {
		tail = append(tail, info.Arch)
	}
	return name, strings.Join(tail, " ")
}

func printMemory(lang i18n.Lang, info sysinfo.Info, stdout io.Writer) {
	line := sysinfo.FormatModules(info.RAMModules, i18n.T(lang, "unit_gb"))
	if info.Unified {
		shared := i18n.T(lang, "unified_mem")
		if line != "" {
			line += ", " + shared
		} else if info.RAMType != "" {
			line = info.RAMType + ", " + shared
		} else {
			line = shared
		}
	}
	if line != "" {
		fmt.Fprintln(stdout, i18n.F(lang, "label_ram_mods", line))
	}
	if info.InstalledGB > 0 && math.Abs(info.InstalledGB-float64(info.RAMGB)) >= 0.75 {
		fmt.Fprintln(stdout, i18n.F(lang, "ram_split", info.InstalledGB, info.RAMGB))
	}
}

func diskLabel(info sysinfo.Info) string {
	kind := ""
	switch info.DiskType {
	case "nvme":
		kind = "NVMe"
	case "sata_ssd":
		kind = "SATA SSD"
	case "hdd":
		kind = "HDD"
	}
	if info.DiskModel == "" {
		return kind
	}
	if kind == "" {
		return info.DiskModel
	}
	return info.DiskModel + " (" + kind + ")"
}

func validAPI(s string) bool {
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return u.Host != ""
}

func isTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}
