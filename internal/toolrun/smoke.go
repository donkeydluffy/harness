package toolrun

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/donkeydluffy/harness/internal/shell"
)

var (
	smokeTimeout       = 15 * time.Second
	smokeRetryInterval = 200 * time.Millisecond
	smokeStopGrace     = 500 * time.Millisecond
)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func hasManagedStart(start string) bool {
	s := strings.TrimSpace(start)
	return s != "" && !strings.HasPrefix(strings.ToLower(s), "none:")
}

func runSmoke(root, startCmd, smokeCmd string) (int, []string, error) {
	if !hasManagedStart(startCmd) {
		out, code := run(root, smokeCmd)
		return code, lastLines(out, 50), nil
	}
	proc := shell.Command(context.Background(), root, strings.TrimSpace(startCmd))
	setProcessGroup(proc)
	var startOut syncBuffer
	proc.Stdout, proc.Stderr = &startOut, &startOut
	if err := proc.Start(); err != nil {
		return 0, nil, fmt.Errorf("启动 start 命令失败：%w", err)
	}
	done := make(chan struct{})
	go func() {
		_ = proc.Wait()
		close(done)
	}()
	defer stopProcessGroup(proc, done, smokeStopGrace)

	deadline := time.Now().Add(smokeTimeout)
	var lastOut string
	lastCode := 1
	for {
		rem := time.Until(deadline)
		if rem <= 0 {
			rem = time.Millisecond
		}
		ctx, cancel := context.WithTimeout(context.Background(), rem)
		out, code := runWithContext(ctx, root, smokeCmd)
		cancel()
		lastOut, lastCode = out, code
		if code == 0 {
			return 0, lastLines(out, 50), nil
		}
		select {
		case <-done:
			if sOut := strings.TrimSpace(startOut.String()); sOut != "" {
				lastOut = strings.TrimRight(lastOut, "\n") + "\n[start output]\n" + sOut
			}
			return lastCode, lastLines(lastOut, 50), nil
		default:
		}
		rem = time.Until(deadline)
		if rem <= 0 {
			return lastCode, lastLines(lastOut, 50), nil
		}
		wait := smokeRetryInterval
		if rem < wait {
			wait = rem
		}
		timer := time.NewTimer(wait)
		select {
		case <-done:
			timer.Stop()
			if sOut := strings.TrimSpace(startOut.String()); sOut != "" {
				lastOut = strings.TrimRight(lastOut, "\n") + "\n[start output]\n" + sOut
			}
			return lastCode, lastLines(lastOut, 50), nil
		case <-timer.C:
		}
	}
}

func runWithContext(ctx context.Context, dir, cmd string) (string, int) {
	c := shell.Command(ctx, dir, cmd)
	var buf bytes.Buffer
	c.Stdout, c.Stderr = &buf, &buf
	err := c.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		code = -1
		buf.WriteString(err.Error())
	}
	return buf.String(), code
}
