package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/direct-connect/go-dc/adc"

	"github.com/DCNF/dcping/hublist"
)

var testBin string

func TestMain(m *testing.M) {
	if _, err := exec.LookPath("go"); err == nil {
		dir, err := os.MkdirTemp("", "dcping-e2e-*")
		if err == nil {
			name := "dcping"
			if runtime.GOOS == "windows" {
				name += ".exe"
			}
			testBin = filepath.Join(dir, name)
			cmd := exec.Command("go", "build", "-o", testBin, ".")
			if out, err := cmd.CombinedOutput(); err != nil {
				fmt.Fprintf(os.Stderr, "build dcping: %v\n%s", err, out)
				os.Exit(1)
			}
			code := m.Run()
			_ = os.RemoveAll(dir)
			os.Exit(code)
		}
	}
	os.Exit(m.Run())
}

func runDcping(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	if testBin == "" {
		t.Skip("go toolchain not available")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, testBin, args...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("run dcping: %v", err)
		}
		code = ee.ExitCode()
	}
	return out.String(), errb.String(), code
}

// startFakeADCHub starts a minimal ADC hub that accepts one connection,
// performs the pinger handshake and then runs handle with the connection.
func startFakeADCHub(t *testing.T, handle func(conn net.Conn, r *bufio.Reader, w *adc.Writer)) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		r := bufio.NewReader(conn)
		w := adc.NewWriter(conn)

		// client SUP
		if _, err := r.ReadString('\n'); err != nil {
			done <- err
			return
		}
		// hub SUP + SID
		var sid adc.SID = adc.SID{'1', '2', '3', '4'}
		if err := w.WriteInfo(adc.Supported{Features: adc.ModFeatures{adc.FeaBASE: true, adc.FeaBAS0: true}}); err != nil {
			done <- err
			return
		}
		if err := w.WriteInfo(adc.SIDAssign{SID: sid}); err != nil {
			done <- err
			return
		}
		if err := w.Flush(); err != nil {
			done <- err
			return
		}
		// client BINF
		if _, err := r.ReadString('\n'); err != nil {
			done <- err
			return
		}
		handle(conn, r, w)
		_ = w.Flush()
		done <- nil
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, net.ErrClosed) {
				t.Logf("fake hub: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Logf("fake hub: handler did not finish")
		}
	})
	return ln
}

func TestE2EOffline(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	out, stderr, code := runDcping(t, "ping", "--out=xml-line", "--timeout=2s", "adc://"+addr)
	if code != 1 {
		t.Fatalf("exit code=%d, want 1; stdout=%q stderr=%q", code, out, stderr)
	}
	var hub hublist.Hub
	if err := xml.Unmarshal([]byte(out), &hub); err != nil {
		t.Fatalf("invalid XML %q: %v", out, err)
	}
	if hub.Status != "Offline" {
		t.Fatalf("Status=%q, want Offline (xml=%q)", hub.Status, out)
	}
	if hub.Address != "adc://"+addr {
		t.Fatalf("Address=%q, want adc://%s", hub.Address, addr)
	}
}

func TestE2EADCStatus226(t *testing.T) {
	ln := startFakeADCHub(t, func(conn net.Conn, r *bufio.Reader, w *adc.Writer) {
		_ = w.WriteInfo(adc.HubInfo{Name: "Test Hub", Version: "1.0"})
		_ = w.Flush()
		_ = w.WriteInfo(adc.Status{Sev: adc.Fatal, Code: 26, Msg: "registered users only"})
		_ = w.Flush()
	})
	defer ln.Close()

	addr := "adc://" + ln.Addr().String()
	out, stderr, code := runDcping(t, "ping", "--out=xml-line", "--timeout=5s", addr)
	if code != 2 {
		t.Fatalf("exit code=%d, want 2; stdout=%q stderr=%q", code, out, stderr)
	}
	var hub hublist.Hub
	if err := xml.Unmarshal([]byte(out), &hub); err != nil {
		t.Fatalf("invalid XML %q: %v", out, err)
	}
	if hub.Status != "Error" || hub.ErrCode != 226 {
		t.Fatalf("got Status=%q ErrCode=%d, want Error/226 (xml=%q)", hub.Status, hub.ErrCode, out)
	}
	if hub.Name != "Test Hub" {
		t.Fatalf("Name=%q, want Test Hub (xml=%q)", hub.Name, out)
	}
}

func TestE2EJSONStatus226(t *testing.T) {
	ln := startFakeADCHub(t, func(conn net.Conn, r *bufio.Reader, w *adc.Writer) {
		_ = w.WriteInfo(adc.HubInfo{Name: "Test Hub", Version: "1.0"})
		_ = w.Flush()
		_ = w.WriteInfo(adc.Status{Sev: adc.Fatal, Code: 26, Msg: "registered users only"})
		_ = w.Flush()
	})
	defer ln.Close()

	out, stderr, code := runDcping(t, "ping", "--timeout=5s", "adc://"+ln.Addr().String())
	if code != 2 {
		t.Fatalf("exit code=%d, want 2; stdout=%q stderr=%q", code, out, stderr)
	}
	var obj struct {
		Name    string `json:"name"`
		Status  string `json:"status"`
		ErrCode int    `json:"errcode"`
	}
	if err := json.Unmarshal([]byte(out), &obj); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	if obj.Status != "error" || obj.ErrCode != 226 {
		t.Fatalf("got Status=%q ErrCode=%d, want error/226 (json=%q)", obj.Status, obj.ErrCode, out)
	}
	if obj.Name != "Test Hub" {
		t.Fatalf("Name=%q, want Test Hub (json=%q)", obj.Name, out)
	}
}

func TestE2EHelpAndVersion(t *testing.T) {
	out, stderr, code := runDcping(t, "--help")
	if code != 0 {
		t.Fatalf("help exit=%d stderr=%q", code, stderr)
	}
	for _, sub := range []string{"addrs", "ping", "probe", "version"} {
		if !strings.Contains(out, sub) {
			t.Errorf("help output missing subcommand %q:\n%s", sub, out)
		}
	}

	out, stderr, code = runDcping(t, "ping", "--help")
	if code != 0 {
		t.Fatalf("ping help exit=%d stderr=%q", code, stderr)
	}
	for _, flag := range []string{"--out", "--hubs", "--slots", "--share", "--encoding", "--timeout", "--users", "--files"} {
		if !strings.Contains(out, flag) {
			t.Errorf("ping help missing flag %q:\n%s", flag, out)
		}
	}

	out, stderr, code = runDcping(t, "version")
	if code != 0 {
		t.Fatalf("version exit=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(out, "Version:") || !strings.Contains(out, "Go runtime:") {
		t.Fatalf("unexpected version output: %q", out)
	}
}

func TestE2EMultipleOffline(t *testing.T) {
	mkaddr := func() string {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		addr := ln.Addr().String()
		_ = ln.Close()
		return "adc://" + addr
	}
	a, b := mkaddr(), mkaddr()
	out, stderr, code := runDcping(t, "ping", "--out=xml-line", "--timeout=2s", "-n", "2", a, b)
	if code != 1 {
		t.Fatalf("exit code=%d, want 1; stdout=%q stderr=%q", code, out, stderr)
	}
	if n := strings.Count(out, "<Hub "); n != 2 {
		t.Fatalf("expected 2 XML lines, got %d: %q", n, out)
	}
}
