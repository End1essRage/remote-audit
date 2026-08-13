// agent: следит за директорией со скриптами через auditd и шлёт
// HTTP callback на open/execute.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ---------- конфиг ----------

type Config struct {
	WatchDir    string // директория со скриптами, за ней следит auditd
	CallbackURL string // куда слать POST /callback
	AuditKey    string // ключ правила auditd, чтобы фильтровать чужие события
	AuditLog    string // путь к audit.log
}

func loadConfig() Config {
	c := Config{}
	flag.StringVar(&c.WatchDir, "dir", "/opt/mgs/scripts", "directory to watch")
	flag.StringVar(&c.CallbackURL, "callback", "http://127.0.0.1:8081/callback", "callback URL")
	flag.StringVar(&c.AuditKey, "key", "mgs_agent", "auditd rule key")
	flag.StringVar(&c.AuditLog, "audit-log", "/var/log/audit/audit.log", "path to audit.log")
	flag.Parse()
	return c
}

// ---------- callback payload ----------

type CallbackEvent struct {
	User   string `json:"user"`
	Script string `json:"script"`
	Action string `json:"action"` // "open" | "execute"
	Time   string `json:"time"`   // RFC3339
}

func sendCallback(url string, ev CallbackEvent) {
	body, _ := json.Marshal(ev)
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Printf("callback error: %v", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("callback non-200: %d", resp.StatusCode)
	}
}

// ---------- настройка auditd-правила ----------

// требует root (CAP_AUDIT_CONTROL). Ставит правило на директорию:
// r - open на чтение, x - exec, w/a опустил, чтобы не шуметь записью.
func ensureAuditRule(dir, key string) error {
	// стартуем auditd, если не запущен (best effort, разные init-системы)
	_ = exec.Command("service", "auditd", "start").Run()
	_ = exec.Command("systemctl", "start", "auditd").Run()

	cmd := exec.Command("auditctl", "-w", dir, "-p", "rx", "-k", key)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("auditctl failed: %v, out: %s", err, out)
	}
	log.Printf("audit rule installed on %s (key=%s)", dir, key)
	return nil
}

// ---------- парсинг audit.log ----------

var (
	reAuditID = regexp.MustCompile(`msg=audit\(([\d.]+):(\d+)\)`)
	reSyscall = regexp.MustCompile(`\bsyscall=(\d+)\b`)
	reSuccess = regexp.MustCompile(`\bsuccess=(\w+)\b`)
	reUID     = regexp.MustCompile(`\bauid=(\d+)\b`)
	reKey     = regexp.MustCompile(`\bkey="([^"]*)"`)
	reName    = regexp.MustCompile(`\bname="([^"]*)"`)
)

const (
	syscallOpen   = "2"   // open
	syscallOpenat = "257" // openat
	syscallExecve = "59"  // execve
)

type auditGroup struct {
	syscallLine string
	pathLines   []string
}

// tailAuditLog эквивалент `tail -F`, читает новые строки из audit.log
func tailAuditLog(path string) (<-chan string, error) {
	cmd := exec.Command("tail", "-F", "-n", "0", path)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	lines := make(chan string, 256)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		for scanner.Scan() {
			if scanner.Err() != nil {
				// log
				return
			}
			lines <- scanner.Text()
		}
	}()
	return lines, nil
}

func extractAuditID(line string) string {
	m := reAuditID.FindStringSubmatch(line)
	if m == nil {
		return ""
	}
	return m[1] + ":" + m[2] // "timestamp:serial"
}

func auidToUsername(auid string) string {
	u, err := user.LookupId(auid)
	if err != nil {
		return auid // fallback: голый uid, если не смогли резолвнуть
	}
	return u.Username
}

func auditTimeToRFC3339(id string) string {
	// id = "1690000000.123:456"
	tsPart := strings.SplitN(id, ":", 2)[0]
	sec, err := strconv.ParseFloat(tsPart, 64)
	if err != nil {
		return time.Now().UTC().Format(time.RFC3339)
	}
	return time.Unix(int64(sec), 0).UTC().Format(time.RFC3339)
}

// processGroup решает, готова ли группа записей (SYSCALL+PATH) к отправке,
// и если да — формирует событие.
func processGroup(g *auditGroup, watchKey string) (CallbackEvent, bool) {
	if g.syscallLine == "" || len(g.pathLines) == 0 {
		return CallbackEvent{}, false
	}
	if k := reKey.FindStringSubmatch(g.syscallLine); k == nil || k[1] != watchKey {
		return CallbackEvent{}, false
	}
	if s := reSuccess.FindStringSubmatch(g.syscallLine); s == nil || s[1] != "yes" {
		return CallbackEvent{}, false
	}

	sc := reSyscall.FindStringSubmatch(g.syscallLine)
	if sc == nil {
		return CallbackEvent{}, false
	}
	var action string
	switch sc[1] {
	case syscallExecve:
		action = "execute"
	case syscallOpen, syscallOpenat:
		action = "open"
	default:
		return CallbackEvent{}, false
	}

	auid := "0"
	if m := reUID.FindStringSubmatch(g.syscallLine); m != nil {
		auid = m[1]
	}

	// берём первый непустой name= из PATH-записей этой группы
	script := ""
	for _, pl := range g.pathLines {
		if m := reName.FindStringSubmatch(pl); m != nil && m[1] != "" && m[1] != "(null)" {
			script = m[1]
			break
		}
	}
	if script == "" {
		return CallbackEvent{}, false
	}

	id := extractAuditID(g.syscallLine)
	return CallbackEvent{
		User:   auidToUsername(auid),
		Script: script,
		Action: action,
		Time:   auditTimeToRFC3339(id),
	}, true
}

// watchAndDispatch читает строки audit.log, группирует по audit-id и
// как только группа готова (SYSCALL+PATH), шлёт callback.
func watchAndDispatch(lines <-chan string, cfg Config) {
	groups := make(map[string]*auditGroup)

	for line := range lines {
		id := extractAuditID(line)
		if id == "" {
			continue
		}
		g, ok := groups[id]
		if !ok {
			g = &auditGroup{}
			groups[id] = g
		}

		switch {
		case strings.Contains(line, "type=SYSCALL"):
			g.syscallLine = line
		case strings.Contains(line, "type=PATH"):
			g.pathLines = append(g.pathLines, line)
		default:
			continue
		}

		if ev, ready := processGroup(g, cfg.AuditKey); ready {
			log.Printf("event: user=%s action=%s script=%s", ev.User, ev.Action, ev.Script)
			go sendCallback(cfg.CallbackURL, ev)
			delete(groups, id)
		}

		// защита от утечки памяти на "недособранных" группах
		if len(groups) > 10000 {
			groups = make(map[string]*auditGroup)
		}
	}
}

func main() {
	cfg := loadConfig()

	if os.Geteuid() != 0 {
		log.Fatal("agent must run as root (auditctl requires CAP_AUDIT_CONTROL)")
	}
	if err := os.MkdirAll(cfg.WatchDir, 0755); err != nil {
		log.Fatalf("mkdir watch dir: %v", err)
	}
	if err := ensureAuditRule(cfg.WatchDir, cfg.AuditKey); err != nil {
		log.Fatalf("audit setup: %v", err)
	}

	lines, err := tailAuditLog(cfg.AuditLog)
	if err != nil {
		log.Fatalf("tail audit log: %v", err)
	}

	log.Printf("agent started, watching %s, callback=%s", cfg.WatchDir, cfg.CallbackURL)
	watchAndDispatch(lines, cfg)
}
