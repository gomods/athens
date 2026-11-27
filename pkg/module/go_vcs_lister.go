package module

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"sync"
	"time"

	"github.com/gomods/athens/pkg/config"
	"github.com/gomods/athens/pkg/errors"
	"github.com/gomods/athens/pkg/observ"
	"github.com/gomods/athens/pkg/storage"
	"github.com/spf13/afero"
)

type listResp struct {
	Path     string
	Version  string
	Versions []string `json:",omitempty"`
	Time     time.Time
}

type vcsLister struct {
	goBinPath string
	env       []string
	fs        afero.Fs
	timeout   time.Duration

	mu       sync.Mutex
	listings map[string]*listing
}

// listing is one upstream version listing, shared by every caller that asks
// for the same module while it runs.
type listing struct {
	waiters  int
	stopping bool // canceled because its last waiter left; not joinable
	cancel   context.CancelFunc
	done     chan struct{}

	// Set before done is closed.
	rev      *storage.RevInfo
	versions []string
	err      error
}

// NewVCSLister creates an UpstreamLister which uses VCS to fetch a list of available versions.
func NewVCSLister(goBinPath string, env []string, fs afero.Fs, timeout time.Duration) UpstreamLister {
	return &vcsLister{
		goBinPath: goBinPath,
		env:       env,
		fs:        fs,
		timeout:   timeout,
		mu:        sync.Mutex{},
		listings:  map[string]*listing{},
	}
}

func (l *vcsLister) List(ctx context.Context, module string) (*storage.RevInfo, []string, error) {
	const op errors.Op = "vcsLister.List"
	_, span := observ.StartSpan(ctx, op.String())
	defer span.End()
	lst, err := l.join(ctx, module)
	if err != nil {
		return nil, nil, errors.E(op, err)
	}
	select {
	case <-lst.done:
		return lst.rev, lst.versions, lst.err
	case <-ctx.Done():
		l.leave(lst)
		return nil, nil, errors.E(op, ctx.Err())
	}
}

// join returns the running listing of module, or starts one. A listing is
// not tied to the caller that started it: it keeps that caller's context
// values but not its cancellation, and its command runs with the l.timeout
// deadline. A listing that is stopping is waited for first, so that two
// listings of the same module never run at the same time.
func (l *vcsLister) join(ctx context.Context, module string) (*listing, error) {
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		l.mu.Lock()
		lst, ok := l.listings[module]
		if ok && lst.stopping {
			l.mu.Unlock()
			select {
			case <-lst.done:
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		if !ok {
			listCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
			lst = &listing{
				waiters:  0,
				stopping: false,
				cancel:   cancel,
				done:     make(chan struct{}),
				rev:      nil,
				versions: nil,
				err:      nil,
			}
			l.listings[module] = lst
			go func() {
				defer cancel()
				lst.rev, lst.versions, lst.err = l.list(listCtx, module)
				l.mu.Lock()
				if l.listings[module] == lst {
					delete(l.listings, module)
				}
				l.mu.Unlock()
				close(lst.done)
			}()
		}
		lst.waiters++
		l.mu.Unlock()
		return lst, nil
	}
}

// leave removes a waiter that stopped waiting. The last waiter to leave
// cancels the listing and returns only once the command has returned and its
// cleanup has run, as a single caller did before, so that the caller's own
// concurrency limits still cover the command.
func (l *vcsLister) leave(lst *listing) {
	l.mu.Lock()
	lst.waiters--
	last := lst.waiters == 0
	if last {
		lst.stopping = true
		lst.cancel()
	}
	l.mu.Unlock()
	if last {
		<-lst.done
	}
}

func (l *vcsLister) list(ctx context.Context, module string) (*storage.RevInfo, []string, error) {
	const op errors.Op = "vcsLister.List"
	tmpDir, err := afero.TempDir(l.fs, "", "go-list")
	if err != nil {
		return nil, nil, errors.E(op, err)
	}
	defer func() { _ = l.fs.RemoveAll(tmpDir) }()

	timeoutCtx, cancel := context.WithTimeout(ctx, l.timeout)
	defer cancel()

	cmd := exec.CommandContext(
		timeoutCtx,
		l.goBinPath,
		"list", "-m", "-versions", "-json",
		config.FmtModVer(module, "latest"),
	)
	cmd.Dir = tmpDir
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	gopath, err := afero.TempDir(l.fs, "", "athens")
	if err != nil {
		return nil, nil, errors.E(op, err)
	}
	defer func() { _ = clearFiles(l.fs, gopath) }()
	cmd.Env = prepareEnv(gopath, l.env)

	err = cmd.Run()
	if err != nil {
		err = fmt.Errorf("%w: %s", err, stderr)
		if errors.IsErr(timeoutCtx.Err(), context.DeadlineExceeded) {
			return nil, nil, errors.E(op, err, errors.KindGatewayTimeout)
		}

		// as of now, we can't recognize between a true NotFound
		// and an unexpected error, so we choose the more
		// hopeful path of NotFound. This way the Go command
		// will not log en error and we still get to log
		// what happened here if someone wants to dig in more.
		// Once, https://github.com/golang/go/issues/30134 is
		// resolved, we can hopefully differentiate.
		return nil, nil, errors.E(op, err, errors.KindNotFound)
	}

	var lr listResp
	err = json.NewDecoder(stdout).Decode(&lr)
	if err != nil {
		return nil, nil, errors.E(op, err)
	}
	rev := storage.RevInfo{
		Time:    lr.Time,
		Version: lr.Version,
	}
	return &rev, lr.Versions, nil
}
