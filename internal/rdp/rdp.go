package rdp

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"latte/internal/win"
)

//go:embed setup.ps1
var setupScript string

const Host = "127.0.0.2"

const changedFile = "latte-rdp.json"

type Status struct {
	Remote        bool   `json:"remote"`
	Home          bool   `json:"home"`
	Wrapper       string `json:"wrapper"`
	Enabled       bool   `json:"enabled"`
	RebootNeeded  bool   `json:"rebootNeeded"`
	Account       string `json:"account"`
	AccountExists bool   `json:"accountExists"`
	Saved         bool   `json:"saved"`
	Hook          bool   `json:"hook"`
	Session       string `json:"session"`
	Me            string `json:"me"`
}

type Step struct {
	Step   string `json:"step"`
	State  string `json:"state"`
	Detail string `json:"detail"`
}

type Request struct {
	Mode     string `json:"mode"`
	Account  string `json:"account"`
	Password string `json:"password"`
}

func Account(name string) string {
	name = strings.TrimSpace(name)
	if strings.Contains(name, "@") && !strings.Contains(name, `\`) {
		return `MicrosoftAccount\` + name
	}
	return name
}

func shortName(account string) string {
	if i := strings.LastIndex(account, `\`); i >= 0 {
		return account[i+1:]
	}
	return account
}

func hookPath() string {
	return filepath.Join(os.Getenv("ProgramData"), `Microsoft\Windows\Start Menu\Programs\StartUp\Latte Remote Desktop.cmd`)
}

func Check(account string) Status {
	account = Account(account)
	s := Status{Remote: win.RemoteSession(), Account: account, Me: win.UserName()}
	s.Home = strings.HasPrefix(win.RegString(win.HKLM, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "EditionID"), "Core")
	dll := strings.ToLower(win.RegString(win.HKLM, `SYSTEM\CurrentControlSet\Services\TermService\Parameters`, "ServiceDll"))
	switch {
	case strings.HasSuffix(dll, `\termwrap.dll`):
		s.Wrapper = "termwrap"
	case strings.HasSuffix(dll, `\rdpwrap.dll`):
		s.Wrapper = "rdpwrap"
	case strings.HasSuffix(dll, `\termsrv.dll`):
		s.Wrapper = "none"
	default:
		s.Wrapper = "other"
	}
	deny, ok := win.RegDWORD(win.HKLM, `SYSTEM\CurrentControlSet\Control\Terminal Server`, "fDenyTSConnections")
	s.Enabled = ok && deny == 0
	s.RebootNeeded = changedSinceBoot()
	if account != "" && !strings.Contains(account, `\`) {
		s.AccountExists = win.LocalUserExists(account)
	} else {
		s.AccountExists = account != ""
	}
	s.Saved = win.HasRDPLogin(Host)
	_, err := os.Stat(hookPath())
	s.Hook = err == nil
	s.Session = "none"
	if sess, ok := FindSession(account); ok {
		s.Session = "disconnected"
		if sess.Active {
			s.Session = "active"
		}
	}
	return s
}

func changedSinceBoot() bool {
	b, err := os.ReadFile(changedFile)
	if err != nil {
		return false
	}
	var v struct{ Changed time.Time }
	if json.Unmarshal(b, &v) != nil {
		return false
	}
	boot := time.Now().Add(-time.Duration(win.Uptime()) * time.Millisecond)
	return v.Changed.After(boot)
}

func markChanged() {
	b, _ := json.Marshal(struct{ Changed time.Time }{time.Now()})
	os.WriteFile(changedFile, b, 0o644)
}

func FindSession(account string) (win.Session, bool) {
	if account == "" {
		return win.Session{}, false
	}
	list, err := win.Sessions()
	if err != nil {
		return win.Session{}, false
	}
	me, myName := win.ThisSession(), win.UserName()
	name := shortName(account)
	for _, s := range list {
		if s.ID != me && strings.EqualFold(s.User, name) {
			return s, true
		}
	}
	if strings.Contains(account, "@") {
		for _, s := range list {
			if s.ID != me && s.ID != 0 && !strings.EqualFold(s.User, myName) {
				return s, true
			}
		}
	}
	return win.Session{}, false
}

func latteDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func Setup(req Request, progress func(Step)) (reboot bool, err error) {
	req.Account = Account(req.Account)
	switch {
	case req.Account == "":
		return false, errors.New("enter an account name")
	case strings.EqualFold(shortName(req.Account), win.UserName()):
		return false, errors.New("that's the account you're using right now. The macro needs a different account, or connecting would sign you out here")
	case req.Mode == "new" && strings.ContainsAny(req.Account, `\/[]:;|=,+*?<>"@`):
		return false, errors.New(`account names can't use any of \ / [ ] : ; | = , + * ? < > " @`)
	case req.Mode == "new" && len(req.Account) > 20:
		return false, errors.New("account names can be 20 characters at most")
	case req.Mode == "new" && req.Password == "":
		return false, errors.New("the new account needs a password: Remote Desktop won't sign in without one")
	}
	params := map[string]string{"mode": req.Mode, "account": req.Account, "password": req.Password, "host": Host, "latteDir": latteDir()}
	return runScript(params, progress)
}

func Remove(progress func(Step)) (bool, error) {
	return runScript(map[string]string{"mode": "remove", "host": Host}, progress)
}

func runScript(params map[string]string, progress func(Step)) (bool, error) {
	tmp := os.TempDir()
	tag := strconv.Itoa(os.Getpid()) + "-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	script := filepath.Join(tmp, "latte-rdp-"+tag+".ps1")
	paramFile := filepath.Join(tmp, "latte-rdp-"+tag+".json")
	logFile := filepath.Join(tmp, "latte-rdp-"+tag+".log")
	params["log"] = logFile
	defer os.Remove(script)
	defer os.Remove(paramFile)
	defer os.Remove(logFile)
	if err := os.WriteFile(script, append([]byte{0xEF, 0xBB, 0xBF}, setupScript...), 0o600); err != nil {
		return false, err
	}
	b, _ := json.Marshal(params)
	if err := os.WriteFile(paramFile, b, 0o600); err != nil {
		return false, err
	}
	os.WriteFile(logFile, nil, 0o600)

	done := make(chan struct{})
	var last Step
	var failed *Step
	seen := 0
	var mu sync.Mutex
	read := func() {
		mu.Lock()
		defer mu.Unlock()
		f, err := os.Open(logFile)
		if err != nil {
			return
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		for i := 0; sc.Scan(); i++ {
			if i < seen {
				continue
			}
			seen++
			var st Step
			if json.Unmarshal([]byte(strings.TrimPrefix(sc.Text(), "\xef\xbb\xbf")), &st) != nil {
				continue
			}
			last = st
			if st.State == "failed" && failed == nil && st.Step != "folder" {
				failed = &st
			}
			progress(st)
		}
	}
	go func() {
		t := time.NewTicker(300 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				read()
			}
		}
	}()
	ps := filepath.Join(os.Getenv("SystemRoot"), `System32\WindowsPowerShell\v1.0\powershell.exe`)
	args := "-NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File " + win.QuoteArg(script) + " -ParamsFile " + win.QuoteArg(paramFile)
	code, err := win.RunElevated(ps, args, tmp)
	close(done)
	time.Sleep(50 * time.Millisecond)
	read()
	if err != nil {
		return false, err
	}
	if failed != nil {
		return false, &StepError{Step: *failed}
	}
	if last.Step != "finished" {
		return false, fmt.Errorf("the setup stopped early (code %d) without saying why", code)
	}
	reboot := last.State == "reboot"
	if reboot {
		markChanged()
	}
	return reboot, nil
}

type StepError struct{ Step Step }

func (e *StepError) Error() string { return e.Step.Detail }

const rdpFile = `full address:s:127.0.0.2
username:s:%s
screen mode id:i:1
desktopwidth:i:1920
desktopheight:i:1080
smart sizing:i:1
session bpp:i:32
prompt for credentials:i:0
promptcredentialonce:i:1
authentication level:i:0
enablecredsspsupport:i:1
negotiate security layer:i:1
autoreconnection enabled:i:1
audiomode:i:2
redirectclipboard:i:1
displayconnectionbar:i:1
`

func Connect(account, password string) (*exec.Cmd, error) {
	account = Account(account)
	if account == "" {
		return nil, errors.New("enter the macro account first")
	}
	if strings.EqualFold(shortName(account), win.UserName()) {
		return nil, errors.New("that's the account you're using right now; connect to the macro account instead")
	}
	if password != "" {
		if err := win.SaveRDPLogin(Host, account, password); err != nil {
			return nil, err
		}
	} else if !win.HasRDPLogin(Host) {
		return nil, errors.New("enter the account's password once so Windows can sign in for you")
	}
	if err := win.KeepRDPDrawing(); err != nil {
		return nil, err
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	dir = filepath.Join(dir, "Latte")
	os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, "latte.rdp")
	if err := os.WriteFile(path, []byte(fmt.Sprintf(rdpFile, account)), 0o644); err != nil {
		return nil, err
	}
	cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), `System32\mstsc.exe`), path)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("opening Remote Desktop: %w", err)
	}
	return cmd, nil
}

func End(account string) error {
	s, ok := FindSession(Account(account))
	if !ok {
		return errors.New("the macro account isn't signed in")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	code, err := win.RunElevated(exe, "--logoff "+strconv.Itoa(int(s.ID)), filepath.Dir(exe))
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("Windows wouldn't sign the session out (code %d)", code)
	}
	return nil
}

func Restart() error {
	return exec.Command(filepath.Join(os.Getenv("SystemRoot"), `System32\shutdown.exe`), "/r", "/t", "5", "/c", "Restarting to finish Latte's Remote Desktop setup").Run()
}
