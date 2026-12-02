package bench

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"conduit/internal/compile"
	"conduit/internal/frontend"
	"conduit/internal/gen"
	"conduit/internal/lexer"
	"conduit/internal/notimpl"
	"conduit/internal/suite"
)

type measureFn func(Env) (Measurement, error)

var measures = map[string]measureFn{
	"replay_throughput": needFlow("bench/flows/replay.cdt"),
	"xml_peak_rss":      needFlow("bench/flows/xml_to_json.cdt"),
	"xml_rss_growth":    needFlow("bench/flows/xml_to_json.cdt"),
	"xml_wall":          needFlow("bench/flows/xml_to_json.cdt"),
	"replay_peak_rss":   needFlow("bench/flows/replay.cdt"),
	"suite_check":       suiteCheck,
	"suite_compile":     suiteCompile,
	"big_check":         bigCheck,
	"lexer":             lexerThroughput,
	"xml_reader":        planned("CD-801", "streaming XML reader"),
	"json_reader":       planned("CD-821", "streaming JSON reader"),
	"csv_reader":        planned("CD-841", "streaming CSV reader"),
	"editor_check":      planned("CD-1405", "editor round-trip benchmark"),
}

func planned(task, what string) measureFn {
	return func(Env) (Measurement, error) { return Measurement{}, notimpl.New(task, what) }
}

// needFlow checks and compiles a bench flow; the engine measurements that
// follow (child process, wall time, peak RSS via RunChild) start once the
// flow compiles. Until then the first missing task is reported.
func needFlow(rel string) measureFn {
	return func(env Env) (Measurement, error) {
		src, err := os.ReadFile(filepath.Join(env.Root, rel))
		if err != nil {
			return Measurement{}, err
		}
		res, err := frontend.Check(src)
		if err != nil {
			return Measurement{}, err
		}
		if _, err := compile.Compile(res.File, res.Info); err != nil {
			return Measurement{}, err
		}
		return Measurement{}, notimpl.New("CD-1101", "engine benchmark driver for "+rel)
	}
}

func suiteCheck(env Env) (Measurement, error) {
	cases, err := suite.Build(filepath.Join(env.Root, "tests/suite/hand"))
	if err != nil {
		return Measurement{}, err
	}
	start := time.Now()
	for _, c := range cases {
		if _, err := frontend.Check(c.Src); err != nil {
			return Measurement{}, err
		}
	}
	return Measurement{Value: time.Since(start).Seconds(), Eligible: true}, nil
}

func suiteCompile(env Env) (Measurement, error) {
	cases, err := suite.Build(filepath.Join(env.Root, "tests/suite/hand"))
	if err != nil {
		return Measurement{}, err
	}
	start := time.Now()
	for _, c := range cases {
		if !c.Expect.Accept {
			continue
		}
		res, err := frontend.Check(c.Src)
		if err != nil {
			return Measurement{}, err
		}
		if _, err := compile.Compile(res.File, res.Info); err != nil {
			return Measurement{}, err
		}
	}
	return Measurement{Value: time.Since(start).Seconds(), Eligible: true}, nil
}

func bigCheck(env Env) (Measurement, error) {
	var buf bytes.Buffer
	if _, err := gen.Program(&buf, 1, 100_000); err != nil {
		return Measurement{}, err
	}
	start := time.Now()
	if _, err := frontend.Check(buf.Bytes()); err != nil {
		return Measurement{}, err
	}
	return Measurement{Value: time.Since(start).Seconds(), Eligible: true}, nil
}

func lexerThroughput(env Env) (Measurement, error) {
	size := 8 << 20
	if env.Full {
		size = 64 << 20
	}
	var buf bytes.Buffer
	for seed := uint64(1); buf.Len() < size; seed++ {
		if _, err := gen.Program(&buf, seed, 20_000); err != nil {
			return Measurement{}, err
		}
	}
	src := buf.Bytes()
	best := time.Duration(1<<63 - 1)
	for i := 0; i < 3; i++ {
		start := time.Now()
		if _, d := lexer.Tokenize(src); d != nil {
			return Measurement{}, d
		}
		best = min(best, time.Since(start))
	}
	mbps := float64(len(src)) / best.Seconds() / 1e6
	return Measurement{Value: mbps, Eligible: env.Full, Note: byteNote(len(src))}, nil
}

func byteNote(n int) string {
	return "on " + itoa(n>>20) + " MiB"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// RunChild runs a command and returns its wall time and peak resident set
// size in bytes. Linux reports ru_maxrss in KiB, macOS in bytes.
func RunChild(name string, args ...string) (time.Duration, int64, error) {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	start := time.Now()
	err := cmd.Run()
	wall := time.Since(start)
	if cmd.ProcessState == nil {
		return wall, 0, err
	}
	ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage)
	if !ok {
		return wall, 0, err
	}
	rss := int64(ru.Maxrss)
	if !maxRSSInBytes {
		rss *= 1024
	}
	return wall, rss, err
}
