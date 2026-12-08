// bambuprint sends a sliced 3MF to a Bambu Lab printer on the local network
// and starts the print, without Bambu Studio. Built for the A1 mini.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const usage = `使い方:
  bambuprint print  [オプション] FILE.gcode.3mf   アップロードして印刷を開始
  bambuprint upload [オプション] FILE.gcode.3mf   SDカードへアップロードのみ
  bambuprint status [オプション]                  プリンタの状態を表示
  bambuprint stop | pause | resume [オプション]   印刷の中止・一時停止・再開

接続先は -host / -serial / -code、環境変数 BAMBU_HOST / BAMBU_SERIAL /
BAMBU_ACCESS_CODE、または設定ファイル %s
の順に探します。-serial を省くとプリンタの証明書から読み取ります。

各コマンドのオプションは bambuprint <コマンド> -h で表示します。
`

type config struct {
	Host       string `json:"host"`
	Serial     string `json:"serial"`
	AccessCode string `json:"access_code"`
}

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "bambuprint.json"
	}
	return filepath.Join(dir, "bambuprint", "config.json")
}

func loadConfig() (config, error) {
	var c config
	b, err := os.ReadFile(configPath())
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, fmt.Errorf("%s: %w", configPath(), err)
	}
	return c, nil
}

// connFlags are the options every command takes.
type connFlags struct {
	host, serial, code string
	timeout            time.Duration
}

func (f *connFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&f.host, "host", "", "プリンタのIPアドレス")
	fs.StringVar(&f.serial, "serial", "", "プリンタのシリアル番号(省略時は証明書から取得)")
	fs.StringVar(&f.code, "code", "", "LANアクセスコード(シェル履歴に残るので環境変数か設定ファイルを推奨)")
	fs.DurationVar(&f.timeout, "timeout", 30*time.Second, "通信のタイムアウト")
}

// resolve fills unset values from the environment and the config file.
func (f *connFlags) resolve() error {
	c, err := loadConfig()
	if err != nil {
		return err
	}
	pick := func(flagVal, env, file string) string {
		if flagVal != "" {
			return flagVal
		}
		if v := os.Getenv(env); v != "" {
			return v
		}
		return file
	}
	f.host = pick(f.host, "BAMBU_HOST", c.Host)
	f.serial = strings.ToUpper(pick(f.serial, "BAMBU_SERIAL", c.Serial))
	f.code = pick(f.code, "BAMBU_ACCESS_CODE", c.AccessCode)
	if f.host == "" || f.code == "" {
		return fmt.Errorf("プリンタのIPアドレスとアクセスコードが必要です(-host と -code、環境変数、または %s)", configPath())
	}
	return nil
}

func (f *connFlags) connect() (*printer, error) {
	if f.serial == "" {
		s, err := serialFromCert(f.host, mqttPort, f.timeout)
		if err != nil {
			return nil, fmt.Errorf("シリアル番号を取得できません。-serial で指定してください: %w", err)
		}
		f.serial = s
	}
	return connectPrinter(f.host, mqttPort, f.serial, f.code, f.timeout)
}

// parse parses flags that may come before or after the positional arguments.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return pos, nil
		}
		if args[0] == "--" {
			return append(pos, args[1:]...), nil
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, usage, configPath())
		os.Exit(2)
	}
	var err error
	switch cmd, args := os.Args[1], os.Args[2:]; cmd {
	case "print":
		err = runPrint(args, true)
	case "upload":
		err = runPrint(args, false)
	case "status":
		err = runStatus(args)
	case "stop", "pause", "resume":
		err = runControl(cmd, args)
	case "-h", "-help", "--help", "help":
		fmt.Fprintf(os.Stdout, usage, configPath())
	default:
		fmt.Fprintf(os.Stderr, "不明なコマンド: %s\n\n", cmd)
		fmt.Fprintf(os.Stderr, usage, configPath())
		os.Exit(2)
	}
	if errors.Is(err, flag.ErrHelp) {
		os.Exit(0)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}

func logf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

func parseAMS(s string) ([]int, error) {
	if s == "" {
		return nil, nil
	}
	var m []int
	for _, part := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < -1 || (n > 15 && n != 254) {
			return nil, fmt.Errorf("-ams の値 %q が不正です(0〜3: AMS liteのスロット、-1: 使わない、254: 外部スプール)", part)
		}
		m = append(m, n)
	}
	return m, nil
}

func parseTristate(name, v string) error {
	if v != "auto" && v != "on" && v != "off" {
		return fmt.Errorf("-%s は auto / on / off のどれかです", name)
	}
	return nil
}

func runPrint(args []string, start bool) error {
	name := "upload"
	if start {
		name = "print"
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	var cf connFlags
	cf.register(fs)
	remote := fs.String("name", "", "SDカード上のファイル名(省略時は元のファイル名)")
	ftpData := fs.String("ftp-data", "auto", "FTPのデータ通路: auto(TLS→平文の順に試す) / tls / clear")
	plate := fs.Int("plate", 1, "印刷するプレート番号")
	var job printJob
	var ams string
	var follow bool
	if start {
		fs.BoolVar(&job.Timelapse, "timelapse", false, "タイムラプスを撮る")
		fs.StringVar(&job.BedLevel, "bed-level", "auto", "ベッドレベリング: auto / on / off")
		fs.StringVar(&job.FlowCali, "flow-cali", "auto", "流量キャリブレーション: auto / on / off")
		fs.BoolVar(&job.VibrationCali, "vibration-cali", true, "振動補正のキャリブレーション")
		fs.StringVar(&ams, "ams", "", "AMS liteの割り当て。フィラメント順にスロット番号をカンマ区切り(例: 0,2)。省略時は外部スプール")
		fs.BoolVar(&follow, "wait", false, "印刷が終わるまで進捗を表示し続ける")
	}
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return fmt.Errorf("ファイルを1つ指定してください: bambuprint %s [オプション] FILE.gcode.3mf", name)
	}
	file := pos[0]
	if err := cf.resolve(); err != nil {
		return err
	}
	if err := checkPlate(file, *plate); err != nil {
		return err
	}
	if start {
		if err := parseTristate("bed-level", job.BedLevel); err != nil {
			return err
		}
		if err := parseTristate("flow-cali", job.FlowCali); err != nil {
			return err
		}
		if job.AMSMapping, err = parseAMS(ams); err != nil {
			return err
		}
	}
	modes, err := ftpModes(*ftpData, cf.host)
	if err != nil {
		return err
	}
	remoteName := *remote
	if remoteName == "" {
		remoteName = filepath.Base(file)
	}
	if strings.ContainsAny(remoteName, "/\\\r\n") {
		return fmt.Errorf("-name %q にはスラッシュや改行を含められません", remoteName)
	}

	// Check the printer before uploading: a print sent to a busy A1 mini can
	// cancel the job that is running.
	var p *printer
	if start {
		if p, err = cf.connect(); err != nil {
			return err
		}
		defer p.Close()
		s, err := p.requestStatus(15 * time.Second)
		if err != nil {
			return err
		}
		if busyStates[s.GcodeState] {
			return fmt.Errorf("プリンタは使用中です(%s)。終わってから実行してください", stateJa(s.GcodeState))
		}
		if s.SDCard != nil && !*s.SDCard {
			return errors.New("プリンタにSDカードが入っていません")
		}
	}

	logf("%s を %s へ送信します", filepath.Base(file), cf.host)
	began := time.Now()
	mode, err := upload(file, remoteName, uploadOptions{
		Host: cf.host, Port: ftpsPort, AccessCode: cf.code,
		Modes: modes, Timeout: cf.timeout,
		Progress: progressPrinter(began),
		Logf:     func(f string, a ...any) { fmt.Fprintln(os.Stderr); logf(f, a...) },
	})
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return fmt.Errorf("アップロードに失敗しました: %w", err)
	}
	saveFTPMode(cf.host, mode)
	logf("アップロード完了(%s、%.0f秒)", mode, time.Since(began).Seconds())
	if !start {
		return nil
	}

	job.FileName = remoteName
	job.Plate = *plate
	if err := p.startPrint(job, 30*time.Second); err != nil {
		return err
	}
	logf("印刷を開始しました: %s (プレート%d)", subtaskName(remoteName), *plate)
	if follow {
		return followPrint(p)
	}
	return nil
}

func progressPrinter(began time.Time) func(sent, total int64) {
	var last time.Time
	return func(sent, total int64) {
		if time.Since(last) < 200*time.Millisecond && sent != total {
			return
		}
		last = time.Now()
		rate := float64(sent) / max(time.Since(began).Seconds(), 0.001)
		fmt.Fprintf(os.Stderr, "\r送信中 %3d%%  %.1f / %.1f MB  %.0f KB/s ",
			sent*100/max(total, 1), float64(sent)/1e6, float64(total)/1e6, rate/1e3)
	}
}

// ftpModes decides the data channel modes to try. In auto mode the mode that
// worked last time for this printer goes first, so an A1 that needs the clear
// channel does not wait out a failing TLS attempt on every print.
func ftpModes(v, host string) ([]dataMode, error) {
	switch v {
	case "tls":
		return []dataMode{dataTLS}, nil
	case "clear":
		return []dataMode{dataClear}, nil
	case "auto":
		if loadFTPMode(host) == dataClear {
			return []dataMode{dataClear, dataTLS}, nil
		}
		return []dataMode{dataTLS, dataClear}, nil
	}
	return nil, fmt.Errorf("-ftp-data は auto / tls / clear のどれかです")
}

func ftpModeFile(host string) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "bambuprint", "ftp-mode-"+strings.NewReplacer(":", "_", "/", "_").Replace(host))
}

func loadFTPMode(host string) dataMode {
	if p := ftpModeFile(host); p != "" {
		if b, err := os.ReadFile(p); err == nil && strings.TrimSpace(string(b)) == "clear" {
			return dataClear
		}
	}
	return dataTLS
}

func saveFTPMode(host string, m dataMode) {
	p := ftpModeFile(host)
	if p == "" {
		return
	}
	v := "tls"
	if m == dataClear {
		v = "clear"
	}
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte(v+"\n"), 0o644)
}

func stateJa(s string) string {
	ja := map[string]string{
		"IDLE": "待機中", "PREPARE": "準備中", "SLICING": "スライス中", "RUNNING": "印刷中",
		"PAUSE": "一時停止中", "FINISH": "完了", "FAILED": "失敗/中止",
	}
	if v, ok := ja[s]; ok {
		return v + " " + s
	}
	return s
}

func formatStatus(s status) string {
	var b strings.Builder
	fmt.Fprintf(&b, "状態: %s", stateJa(s.GcodeState))
	if s.SubtaskName != "" {
		fmt.Fprintf(&b, "\nジョブ: %s", s.SubtaskName)
	}
	if busyStates[s.GcodeState] || s.GcodeState == "FINISH" {
		fmt.Fprintf(&b, "\n進捗: %d%%  レイヤー %d/%d  残り %d分", s.Percent, s.Layer, s.TotalLayers, s.RemainingMin)
	}
	fmt.Fprintf(&b, "\nノズル: %.0f℃  ベッド: %.0f℃", s.NozzleTemp, s.BedTemp)
	if s.PrintError != 0 {
		fmt.Fprintf(&b, "\nエラーコード: %08X", s.PrintError)
	}
	return b.String()
}

func runStatus(args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	var cf connFlags
	cf.register(fs)
	follow := fs.Bool("wait", false, "印刷が終わるまで進捗を表示し続ける")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	if err := cf.resolve(); err != nil {
		return err
	}
	p, err := cf.connect()
	if err != nil {
		return err
	}
	defer p.Close()
	s, err := p.requestStatus(15 * time.Second)
	if err != nil {
		return err
	}
	fmt.Println(formatStatus(s))
	if *follow && busyStates[s.GcodeState] {
		return followPrint(p)
	}
	return nil
}

func runControl(cmd string, args []string) error {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	var cf connFlags
	cf.register(fs)
	if _, err := parse(fs, args); err != nil {
		return err
	}
	if err := cf.resolve(); err != nil {
		return err
	}
	p, err := cf.connect()
	if err != nil {
		return err
	}
	defer p.Close()
	if err := p.simpleCommand(cmd); err != nil {
		return err
	}
	logf("%s を送信しました", cmd)
	return nil
}

// followPrint shows progress until the print ends or Ctrl+C. Interrupting
// only stops watching; the print goes on.
func followPrint(p *printer) error {
	intr := make(chan os.Signal, 1)
	signal.Notify(intr, os.Interrupt)
	defer signal.Stop(intr)
	seenBusy := false
	lastLine := ""
	for {
		s, changed := p.snapshot()
		if busyStates[s.GcodeState] {
			seenBusy = true
			line := fmt.Sprintf("%s  %d%%  レイヤー %d/%d  残り %d分", stateJa(s.GcodeState), s.Percent, s.Layer, s.TotalLayers, s.RemainingMin)
			if line != lastLine {
				fmt.Fprintf(os.Stderr, "\r%-60s", line)
				lastLine = line
			}
		} else if seenBusy && s.GcodeState != "" {
			fmt.Fprintln(os.Stderr)
			logf("%s", formatStatus(s))
			if s.GcodeState == "FAILED" {
				return errors.New("印刷が失敗または中止されました")
			}
			return nil
		}
		select {
		case <-changed:
		case <-intr:
			fmt.Fprintln(os.Stderr)
			logf("表示を終了します(印刷は続いています)")
			return nil
		case <-time.After(2 * time.Minute):
			// The printer reports only on change; check now and then that
			// the connection is still up.
			if !p.client.IsConnected() {
				return errors.New("プリンタとの接続が切れました")
			}
		}
	}
}
