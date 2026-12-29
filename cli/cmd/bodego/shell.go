package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"
)

type params map[string]any

func hubShell(host string, args []string) error {
	if len(args) < 1 || len(args) > 2 || !regexp.MustCompile("^[a-z0-9][a-z0-9_.-]*/[a-z0-9][a-z0-9_.-]*$").MatchString(args[0]) {
		return fmt.Errorf("usage: bodego hub shell atdev/IMAGE [NAME]")
	}
	if !strings.HasPrefix(host, "unix:///") {
		return fmt.Errorf("local Unix socket required")
	}
	sock := strings.TrimPrefix(host, "unix://")
	name := "hub-" + strings.ReplaceAll(args[0], "/", "-")
	if len(args) == 2 {
		name = args[1]
	}
	if !regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$").MatchString(name) {
		return fmt.Errorf("invalid container name")
	}
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", sock)
	}}
	defer tr.CloseIdleConnections()
	client := http.Client{Transport: tr, Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	api := func(method, path string, p params, out any) (int, error) {
		b, e := json.Marshal(p)
		if e != nil {
			return 0, e
		}
		if p == nil {
			b = nil
		}
		req, e := http.NewRequest(method, "http://localhost"+path, bytes.NewReader(b))
		if e != nil {
			return 0, e
		}
		req.Header.Set("Content-Type", "application/json")
		r, e := client.Do(req)
		if e != nil {
			return 0, e
		}
		defer r.Body.Close()
		if r.StatusCode >= 300 && r.StatusCode != 304 {
			msg, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
			return r.StatusCode, fmt.Errorf("%s: %s %s", path, r.Status, msg)
		}
		if out != nil {
			e = json.NewDecoder(r.Body).Decode(out)
		}
		return r.StatusCode, e
	}
	image := "nelroot/" + args[0] + ":latest"
	var c struct {
		ID     string
		Config struct{ Labels map[string]string }
		State  struct{ Running bool }
	}
	code, e := api("GET", "/containers/"+name+"/json", nil, &c)
	if code == 404 {
		if status, err := api("GET", "/images/"+image+"/json", nil, nil); status == 404 {
			if err = hubCommand(host, []string{"pull", args[0]}); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		_, e = api("POST", "/containers/create?name="+name, params{"Image": image, "Labels": params{"io.bodego.hub": image}, "Cmd": []string{"/bin/sh", "-c", "trap 'exit 0' TERM INT; while :; do sleep 3600 & wait $!; done"}}, &c)
	} else if e == nil && c.Config.Labels["io.bodego.hub"] != image {
		return fmt.Errorf("%s belongs to another environment, choose another name", name)
	}
	if e != nil {
		return e
	}
	if c.ID == "" {
		return fmt.Errorf("missing container ID")
	}
	base := "/containers/" + c.ID
	if !c.State.Running {
		if _, e = api("POST", base+"/start", nil, nil); e != nil {
			return e
		}
	}
	fmt.Fprintln(os.Stderr, "Container:", name, "| Stop with: bodego stop", name)
	var session struct{ ID string }
	_, e = api("POST", base+"/exec", params{"AttachStdin": true, "AttachStdout": true, "AttachStderr": true, "Tty": true, "Env": []string{"TERM=xterm-256color", "HOME=/root"}, "Cmd": []string{"/bin/sh", "-c", "cd /root || cd /; if [ -x /bin/bash ]; then exec /bin/bash -i; fi; exec /bin/sh -i"}}, &session)
	if e != nil {
		return e
	}
	if session.ID == "" {
		return fmt.Errorf("missing exec ID")
	}
	path := "/exec/" + session.ID
	conn, e := net.DialTimeout("unix", sock, 10*time.Second)
	if e != nil {
		return e
	}
	defer conn.Close()
	req, e := http.NewRequest("POST", "http://localhost"+path+"/start", strings.NewReader(`{"Detach":false,"Tty":true}`))
	if e != nil {
		return e
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "tcp")
	if e = req.Write(conn); e != nil {
		return e
	}
	reader := bufio.NewReader(conn)
	resp, e := http.ReadResponse(reader, req)
	if e != nil {
		return e
	}
	if resp.StatusCode != 101 && resp.StatusCode != 200 {
		return fmt.Errorf("attach: %s", resp.Status)
	}
	stty := func(a ...string) (string, error) {
		cmd := exec.Command("stty", a...)
		cmd.Stdin = os.Stdin
		b, e := cmd.Output()
		return strings.TrimSpace(string(b)), e
	}
	if prev, err := stty("-g"); err == nil {
		if _, e = stty("raw", "-echo"); e != nil {
			return e
		}
		defer stty(prev)
		changed := make(chan os.Signal, 1)
		signal.Notify(changed, syscall.SIGWINCH)
		defer signal.Stop(changed)
		done := make(chan struct{})
		defer close(done)
		go func() {
			for {
				size, _ := stty("size")
				var h, w int
				if _, err := fmt.Sscan(size, &h, &w); err == nil && h > 0 && w > 0 {
					api("POST", fmt.Sprintf("%s/resize?h=%d&w=%d", path, h, w), nil, nil)
				}
				select {
				case <-done:
					return
				case <-changed:
				}
			}
		}()
	}
	go func() { io.Copy(conn, os.Stdin); conn.(*net.UnixConn).CloseWrite() }()
	_, e = io.Copy(os.Stdout, reader)
	return e
}
