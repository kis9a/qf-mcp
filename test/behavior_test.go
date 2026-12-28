package test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kis9a/qf-mcp/internal/nvim"
	"github.com/kis9a/qf-mcp/internal/tools"
	"github.com/rs/zerolog"
)

func evalString(t *testing.T, c *nvim.Client, expr string) string {
	t.Helper()
	var s string
	if err := c.Eval("json_encode("+expr+")", &s); err != nil {
		t.Fatalf("%s: %v", expr, err)
	}
	return s
}

func TestSetList_KeepsTitleAndContext(t *testing.T) {
	c := setupNeovimClient(t)
	ts := tools.NewTools(c, zerolog.Nop())
	items := []tools.QFItem{{File: "a.txt", Lnum: 1, Text: "x"}, {File: "b.txt", Lnum: 2, Text: "y"}}
	for _, loc := range []bool{false, true} {
		get := func(what string) string {
			if loc {
				return evalString(t, c, "getloclist(0, "+what+")")
			}
			return evalString(t, c, "getqflist("+what+")")
		}
		steps := []struct {
			params tools.SetListParams
			want   string
		}{
			{tools.SetListParams{Title: "Lint", ContextKey: "lint"}, `{"size": 2, "context": {"qfhooks": "lint"}, "title": "Lint"}`},
			{tools.SetListParams{Action: "a"}, `{"size": 4, "context": {"qfhooks": "lint"}, "title": "Lint"}`},
			{tools.SetListParams{Action: "a", Title: "More"}, `{"size": 6, "context": {"qfhooks": "lint"}, "title": "More"}`},
			{tools.SetListParams{Action: " ", Title: "New"}, `{"size": 2, "context": "", "title": "New"}`},
			{tools.SetListParams{}, `{"size": 2, "context": "", "title": ""}`}, // nothing of the old list stays
		}
		for _, s := range steps {
			s.params.Items, s.params.UseLocationList = items, loc
			if _, err := ts.SetList(s.params); err != nil {
				t.Fatal(err)
			}
			if got := get("{'title': 1, 'context': 1, 'size': 1}"); !sameJSON(t, got, s.want) {
				t.Errorf("location list %v, %+v:\n got %s\nwant %s", loc, s.params, got, s.want)
			}
		}
		if got := get("{'nr': 1, 'title': 1}"); !strings.Contains(got, "More") {
			t.Errorf("location list %v: a new list changed the title of the old one: %s", loc, got)
		}
	}
}

func sameJSON(t *testing.T, a, b string) bool {
	t.Helper()
	var x, y interface{}
	if json.Unmarshal([]byte(a), &x) != nil || json.Unmarshal([]byte(b), &y) != nil {
		t.Fatalf("not JSON: %s / %s", a, b)
	}
	p, _ := json.Marshal(x)
	q, _ := json.Marshal(y)
	return string(p) == string(q)
}

func TestAddHooks_RegistersExactlyWhatItWasGiven(t *testing.T) {
	c := setupNeovimClient(t)
	ts := tools.NewTools(c, zerolog.Nop())
	hook := tools.Hook{Cmds: []string{"copen"}, Stage: "after", Hook: "echo 'it''s'"}
	if _, err := ts.AddHooks(tools.AddHooksParams{ContextKey: "k", Hooks: []tools.Hook{hook}}); err == nil {
		t.Error("no error without vim-qfhooks")
	}
	// what vim-qfhooks sets, and a hook of the user
	for _, cmd := range []string{"let g:loaded_qfhooks = 1", "let g:qfhooks_title_hooks = {}", "let g:qfhooks_context_hooks = {'mine': [{'hook': function('len')}]}"} {
		if err := c.Command(cmd); err != nil {
			t.Fatal(err)
		}
	}
	pwned := filepath.Join(t.TempDir(), "pwned")
	keys := []string{
		"lint", "it's", "a\nb", `back\slash`, "日本語", "a|b",
		"]] vim.fn.writefile({'x'}, '" + pwned + "') local z = [[",
		"'] | call writefile(['x'], '" + pwned + "') | let g:x['",
	}
	for _, key := range keys {
		h := hook
		h.Hook = key + " ']] | quit"
		if _, err := ts.AddHooks(tools.AddHooksParams{ContextKey: key, Hooks: []tools.Hook{h}}); err != nil {
			t.Errorf("%q: %v", key, err)
			continue
		}
		var got []tools.Hook
		var entry string
		if err := c.Call("eval", &entry, "json_encode(g:qfhooks_context_hooks[json_decode('"+strings.ReplaceAll(mustJSON(t, key), "'", "''")+"')])"); err != nil {
			t.Errorf("%q is not registered: %v", key, err)
			continue
		}
		if err := json.Unmarshal([]byte(entry), &got); err != nil || len(got) != 1 || got[0].Hook != h.Hook || got[0].Stage != "after" || got[0].Priority != 10 {
			t.Errorf("%q: got %s, %v", key, entry, err)
		}
	}
	if _, err := os.Stat(pwned); err == nil {
		t.Error("the key was run as code")
	}
	if got := evalString(t, c, "type(g:qfhooks_context_hooks.mine[0].hook)"); got != "2" {
		t.Errorf("the hook of the user is no longer a function: type %s", got)
	}
	if _, err := ts.AddHooks(tools.AddHooksParams{TitlePattern: "^Lint", Hooks: []tools.Hook{hook}}); err != nil {
		t.Fatal(err)
	}
	if got := evalString(t, c, "keys(g:qfhooks_title_hooks)"); got != `["^Lint"]` {
		t.Errorf("title hooks = %s", got)
	}
}

func mustJSON(t *testing.T, v interface{}) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestServer talks to the real binary: qf.add_hooks is offered only on
// request, and the server exits when the client goes away.
func TestServer(t *testing.T) {
	address := startNeovim(t)
	bin := filepath.Join(t.TempDir(), "qf-mcp")
	if out, err := exec.Command("go", "build", "-o", bin, "../cmd/qf-mcp").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for _, allow := range []bool{false, true} {
		args := []string{"--nvim-address", address}
		if allow {
			args = append(args, "--allow-hooks")
		}
		cmd := exec.Command(bin, args...)
		in, _ := cmd.StdinPipe()
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cmd.Process.Kill() })
		r := bufio.NewReader(out)
		send := func(line string) { in.Write([]byte(line + "\n")) }
		send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`)
		if _, err := r.ReadString('\n'); err != nil {
			t.Fatal(err)
		}
		send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
		send(`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`)
		list, err := r.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(list, "qf.add_hooks"); got != allow {
			t.Errorf("allow %v: qf.add_hooks offered = %v", allow, got)
		}
		in.Close()
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("exit: %v", err)
			}
		case <-time.After(1500 * time.Millisecond): // less than it waits for a hanging Neovim
			t.Error("the server is still running after the client left")
		}
	}
}

// Jumping to a "term://" item would run a shell command, and a command that
// starts with a capital letter is one the user defined.
func TestNothingRunsArbitraryCommands(t *testing.T) {
	c := setupNeovimClient(t)
	ts := tools.NewTools(c, zerolog.Nop())
	marker := filepath.Join(t.TempDir(), "ran")
	for _, loc := range []bool{false, true} {
		for _, action := range []string{"", "a", " "} {
			for _, scheme := range []string{"term://", "Term://", "./term://"} {
				items := []tools.QFItem{{File: "a.txt", Lnum: 1, Text: "x"}, {File: scheme + "touch " + marker, Lnum: 1, Text: "x"}}
				if _, err := ts.SetList(tools.SetListParams{Items: items, Action: action, UseLocationList: loc}); err == nil {
					t.Errorf("%s accepted (location list %v, action %q)", scheme, loc, action)
					ts.VimCmd(tools.VimCmdParams{Cmd: map[bool]string{false: "cc 2", true: "ll 2"}[loc]})
				}
			}
		}
	}
	if err := c.Command("command! Quit let g:ran = 1"); err != nil {
		t.Fatal(err)
	}
	if err := ts.VimCmd(tools.VimCmdParams{Cmd: "Quit"}); err == nil {
		t.Error("the user command :Quit was accepted")
	}
	if got := evalString(t, c, "exists('g:ran')"); got != "0" {
		t.Error("the user command :Quit ran")
	}
	time.Sleep(300 * time.Millisecond)
	if _, err := os.Stat(marker); err == nil {
		t.Error("a shell command ran")
	}
}

// A request that Neovim never answers must not keep the server alive.
func TestServer_ExitsWhileNeovimHangs(t *testing.T) {
	address := startNeovim(t)
	bin := filepath.Join(t.TempDir(), "qf-mcp")
	if out, err := exec.Command("go", "build", "-o", bin, "../cmd/qf-mcp").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	c, err := nvim.Connect(address)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for _, how := range []string{"input closed", "SIGTERM"} {
		cmd := exec.Command(bin, "--nvim-address", address)
		in, _ := cmd.StdinPipe()
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cmd.Process.Kill() })
		send := func(line string) { in.Write([]byte(line + "\n")) }
		send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`)
		if _, err := bufio.NewReader(out).ReadString('\n'); err != nil {
			t.Fatal(err)
		}
		send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
		go c.Command("lua vim.uv = vim.uv or vim.loop; vim.uv.sleep(8000)") // answers nothing meanwhile
		time.Sleep(300 * time.Millisecond)
		send(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"qf.get_list","arguments":{}}}`)
		time.Sleep(300 * time.Millisecond)
		if how == "SIGTERM" {
			cmd.Process.Signal(syscall.SIGTERM)
		} else {
			in.Close()
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("%s: %v", how, err)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("%s: the server is still running", how)
		}
	}
}

// Neovim may hang while the server is still connecting to it.
func TestServer_StopsWhileConnecting(t *testing.T) {
	address := filepath.Join("/tmp", fmt.Sprintf("qf-hang-%d", os.Getpid()))
	l, err := net.Listen("unix", address) // accepts and never answers
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	bin := filepath.Join(t.TempDir(), "qf-mcp")
	if out, err := exec.Command("go", "build", "-o", bin, "../cmd/qf-mcp").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	cmd := exec.Command(bin, "--nvim-address", address)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill() })
	time.Sleep(500 * time.Millisecond)
	cmd.Process.Signal(syscall.SIGTERM)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Error("SIGTERM did not stop the server")
	}
}
