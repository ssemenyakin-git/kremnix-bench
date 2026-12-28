// Package i18n holds the console strings. Russian is the default language.
package i18n

import (
	"fmt"
	"strings"
)

type Lang string

const (
	RU Lang = "ru"
	EN Lang = "en"
)

func Parse(s string) Lang {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "en", "english":
		return EN
	default:
		return RU
	}
}

func T(lang Lang, key string) string {
	if m, ok := dict[lang]; ok {
		if s, ok := m[key]; ok {
			return s
		}
	}
	if s, ok := dict[RU][key]; ok {
		return s
	}
	return key
}

func F(lang Lang, key string, args ...any) string {
	return fmt.Sprintf(T(lang, key), args...)
}

// Affirmative reports whether the answer agrees to upload.
func Affirmative(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "y", "yes", "д", "да":
		return true
	default:
		return false
	}
}

// ErrorText returns a short explanation of a server error code.
func ErrorText(lang Lang, code string) string {
	if code == "" {
		return T(lang, "err_unknown")
	}
	key := "err_" + code
	if s := T(lang, key); s != key {
		return s
	}
	return F(lang, "err_unknown_code", code)
}

var dict = map[Lang]map[string]string{
	RU: {
		"usage": `Использование: kremnix-bench [флаги]

  --cli         консольный режим для скриптов (без флагов открывается окно)
  -lang ru|en   язык интерфейса (по умолчанию ru)
  -dry-run      показать JSON и не отправлять его
  -api URL      адрес POST вместо https://kremnix.com/api/bench
  -version      напечатать версию

`,
		"banner":             "Kremnix Bench %s",
		"label_cpu":          "Процессор: %s",
		"label_threads":      "Потоки: %d",
		"label_ram":          "Память: %d ГБ",
		"label_ram_mods":     "Модули памяти: %s",
		"label_os":           "Система: %s %s",
		"label_gpu":          "Видеокарта: %s",
		"label_gpu_mem":      "Память видео: %g ГБ",
		"label_disk":         "Диск: %s",
		"kernel":             "ядро %s",
		"unit_gb":            "ГБ",
		"unified_mem":        "общая с видео",
		"ram_split":          "Установлено %.0f ГБ, системе видно %d ГБ",
		"on_battery":         "Питание от батареи: результат может быть ниже.",
		"is_vm":              "Похоже на виртуальную машину: результат не войдёт в среднее по процессору.",
		"label_cores":        "Ядра: %dP + %dE",
		"label_mhz":          "Максимальная частота: %d МГц",
		"gpu_unknown":        "не определена",
		"cpu_unknown":        "не определён",
		"phase_warmup":       "Прогрев…",
		"phase_st":           "Однопоточный тест…",
		"phase_mt":           "Многопоточный тест…",
		"phase_mem":          "Память…",
		"phase_disk_write":   "Диск: последовательная запись…",
		"phase_disk_read":    "Диск: последовательное чтение…",
		"phase_disk_rand":    "Диск: случайное чтение 4K…",
		"results":            "Результаты",
		"unit_iter":          "итер/с",
		"unit_mbs":           "МБ/с",
		"unit_iops":          "IOPS",
		"unit_gflops":        "GFLOP/s",
		"unit_tps":           "ток/с",
		"direct_yes":         "Прямой ввод-вывод: да",
		"direct_no":          "Прямой ввод-вывод: нет",
		"cache_warn":         "Прямой ввод-вывод недоступен: скорость диска может включать кэш операционной системы.",
		"disk_fail":          "Тест диска не выполнен: %s",
		"warn":               "Предупреждение: %s",
		"no_brand":           "Имя процессора не прочитано. Сервер может отклонить отправку (код cpu).",
		"ask":                "Отправить результат на %s? [y/N]: ",
		"dry":                "Пробный запуск: JSON ниже не отправляется.",
		"notty":              "Нет интерактивного терминала, результат не отправлен. Запустите программу в консоли, чтобы подтвердить отправку.",
		"declined":           "Результат не отправлен.",
		"sending":            "Отправка…",
		"accepted":           "Результат принят.",
		"sent_anon":          "Результат отправлен анонимно.",
		"rejected":           "Результат отклонён (%s).",
		"outlier":            "значение слишком далеко от каталога (меньше 0,2× или больше 3×)",
		"share":              "Ссылка: %s",
		"kx_st":              "Кремниксы, один поток: %.2f",
		"kx_mt":              "Кремниксы, все потоки: %.2f",
		"slug":               "Процессор в каталоге: %s",
		"net":                "Нет связи с сервером: %v",
		"press_enter":        "Нажмите Enter, чтобы закрыть окно.",
		"bad_api":            "Некорректный адрес API. Нужен URL со схемой http или https.",
		"bench_fail":         "Не удалось получить st, mt и mem. Отправка отменена.",
		"local_size":         "Запрос больше 32 КБ, он не отправлен.",
		"local_invalid":      "Локальная проверка не пройдена (%s), запрос не отправлен.",
		"err_json":           "Сервер не принял тело запроса как JSON-объект.",
		"err_version":        "Сервер принимает только test_version 1.",
		"err_source":         "Поле source должно быть browser или app.",
		"err_threads":        "Число потоков отсутствует или вне диапазона 1–512.",
		"err_st":             "Поле st отсутствует или вне допустимого диапазона.",
		"err_mt":             "Поле mt отсутствует или вне допустимого диапазона.",
		"err_mem":            "Поле mem отсутствует или вне допустимого диапазона.",
		"err_gpu":            "Поле gpu вне допустимого диапазона.",
		"err_disk_seq_read":  "Поле disk_seq_read вне допустимого диапазона.",
		"err_disk_seq_write": "Поле disk_seq_write вне допустимого диапазона.",
		"err_disk_rand4k":    "Поле disk_rand4k вне допустимого диапазона.",
		"err_ai_pp":          "Поле ai_pp вне допустимого диапазона.",
		"err_ai_tg":          "Поле ai_tg вне допустимого диапазона.",
		"err_cpu":            "Процессор не найден в каталоге, либо подтверждён замер без имени и без slug.",
		"err_size":           "Тело запроса больше 32 КБ.",
		"err_rate":           "С этого адреса уже было больше 6 отправок за последний час.",
		"err_unknown":        "Сервер вернул ошибку без кода.",
		"err_unknown_code":   "Сервер вернул ошибку: %s.",
		"err_http":           "Ответ сервера: HTTP %d (%s).",
		"row":                "  %-16s %d %s",
		"row_float":          "  %-16s %g %s",
	},
	EN: {
		"usage": `Usage: kremnix-bench [flags]

  --cli         console mode for scripts (no flags opens the window)
  -lang ru|en   interface language (default ru)
  -dry-run      print the JSON and do not send it
  -api URL      POST URL instead of https://kremnix.com/api/bench
  -version      print the version

`,
		"banner":             "Kremnix Bench %s",
		"label_cpu":          "CPU: %s",
		"label_threads":      "Threads: %d",
		"label_ram":          "Memory: %d GB",
		"label_ram_mods":     "Memory modules: %s",
		"label_os":           "System: %s %s",
		"label_gpu":          "GPU: %s",
		"label_gpu_mem":      "Graphics memory: %g GB",
		"label_disk":         "Disk: %s",
		"kernel":             "kernel %s",
		"unit_gb":            "GB",
		"unified_mem":        "shared with graphics",
		"ram_split":          "Installed %.0f GB, %d GB visible to the OS",
		"on_battery":         "Running on battery: the score may be lower.",
		"is_vm":              "This looks like a virtual machine: the result won't be part of the CPU average.",
		"label_cores":        "Cores: %dP + %dE",
		"label_mhz":          "Max frequency: %d MHz",
		"gpu_unknown":        "unknown",
		"cpu_unknown":        "unknown",
		"phase_warmup":       "Warm-up…",
		"phase_st":           "Single-thread test…",
		"phase_mt":           "Multi-thread test…",
		"phase_mem":          "Memory…",
		"phase_disk_write":   "Disk: sequential write…",
		"phase_disk_read":    "Disk: sequential read…",
		"phase_disk_rand":    "Disk: random 4K read…",
		"results":            "Results",
		"unit_iter":          "iter/s",
		"unit_mbs":           "MB/s",
		"unit_iops":          "IOPS",
		"unit_gflops":        "GFLOP/s",
		"unit_tps":           "tok/s",
		"direct_yes":         "Direct I/O: yes",
		"direct_no":          "Direct I/O: no",
		"cache_warn":         "Direct I/O is unavailable: disk scores may include the OS cache.",
		"disk_fail":          "Disk test failed: %s",
		"warn":               "Warning: %s",
		"no_brand":           "The CPU name could not be read. The server may reject the upload (code cpu).",
		"ask":                "Send the result to %s? [y/N]: ",
		"dry":                "Dry run: the JSON below is not sent.",
		"notty":              "No interactive terminal, so the result was not sent. Run the program in a console to confirm the upload.",
		"declined":           "Result was not sent.",
		"sending":            "Sending…",
		"accepted":           "Result accepted.",
		"sent_anon":          "Result sent anonymously.",
		"rejected":           "Result rejected (%s).",
		"outlier":            "too far from the catalogue (below 0.2× or above 3×)",
		"share":              "Link: %s",
		"kx_st":              "Kremnix points, single-thread: %.2f",
		"kx_mt":              "Kremnix points, multi-thread: %.2f",
		"slug":               "Catalogue CPU: %s",
		"net":                "Could not reach the server: %v",
		"press_enter":        "Press Enter to close this window.",
		"bad_api":            "Invalid API address. An http or https URL is required.",
		"bench_fail":         "Could not produce st, mt and mem. Upload cancelled.",
		"local_size":         "The request is larger than 32 KB and was not sent.",
		"local_invalid":      "Local check failed (%s); the request was not sent.",
		"err_json":           "The server did not accept the body as a JSON object.",
		"err_version":        "The server only accepts test_version 1.",
		"err_source":         "The source field must be browser or app.",
		"err_threads":        "The thread count is missing or outside 1–512.",
		"err_st":             "Field st is missing or out of range.",
		"err_mt":             "Field mt is missing or out of range.",
		"err_mem":            "Field mem is missing or out of range.",
		"err_gpu":            "Field gpu is out of range.",
		"err_disk_seq_read":  "Field disk_seq_read is out of range.",
		"err_disk_seq_write": "Field disk_seq_write is out of range.",
		"err_disk_rand4k":    "Field disk_rand4k is out of range.",
		"err_ai_pp":          "Field ai_pp is out of range.",
		"err_ai_tg":          "Field ai_tg is out of range.",
		"err_cpu":            "The CPU is not in the catalogue, or the run was confirmed with neither a name nor a slug.",
		"err_size":           "The request body is larger than 32 KB.",
		"err_rate":           "More than 6 uploads from this address in the last hour.",
		"err_unknown":        "The server returned an error without a code.",
		"err_unknown_code":   "The server returned an error: %s.",
		"err_http":           "Server response: HTTP %d (%s).",
		"row":                "  %-16s %d %s",
		"row_float":          "  %-16s %g %s",
	},
}
