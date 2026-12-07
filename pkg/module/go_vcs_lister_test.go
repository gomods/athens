package module

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gomods/athens/pkg/errors"
	"github.com/gomods/athens/pkg/storage"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
)

// fakeGoDirEnv makes the test binary act as the go command, see fakeGoList.
const fakeGoDirEnv = "ATHENS_TEST_FAKE_GO_DIR"

func TestMain(m *testing.M) {
	if dir := os.Getenv(fakeGoDirEnv); dir != "" {
		os.Exit(fakeGoList(dir))
	}
	os.Exit(m.Run())
}

// fakeGoList stands in for "go list -m -versions -json": it records the run
// in dir, waits until the test creates the release file and prints a fixed
// listing. It gives up after 30 seconds so that it never outlives a failed
// test for long.
func fakeGoList(dir string) int {
	f, err := os.OpenFile(filepath.Join(dir, "runs"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return 1
	}
	_, err = f.WriteString("run\n")
	if cerr := f.Close(); err != nil || cerr != nil {
		return 1
	}
	for deadline := time.Now().Add(30 * time.Second); ; {
		if _, err := os.Stat(filepath.Join(dir, "release")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			return 1
		}
		time.Sleep(10 * time.Millisecond)
	}
	fmt.Println(`{"Path":"example.com/mod","Version":"v1.1.0","Versions":["v1.0.0","v1.1.0"],"Time":"2026-01-02T03:04:05Z"}`)
	return 0
}

type fakeGo struct {
	dir string
}

func newFakeGoLister(t *testing.T, fs afero.Fs, timeout time.Duration) (*vcsLister, fakeGo) {
	t.Helper()
	exe, err := os.Executable()
	require.NoError(t, err)
	fg := fakeGo{dir: t.TempDir()}
	t.Cleanup(fg.release)
	lister := NewVCSLister(exe, []string{fakeGoDirEnv + "=" + fg.dir}, fs, timeout)
	return lister.(*vcsLister), fg
}

// runs returns how many times the go command was started, or -1 if that
// cannot be read.
func (fg fakeGo) runs() int {
	data, err := os.ReadFile(filepath.Join(fg.dir, "runs"))
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		return -1
	}
	return strings.Count(string(data), "\n")
}

// release lets every running and future go command finish.
func (fg fakeGo) release() {
	_ = os.WriteFile(filepath.Join(fg.dir, "release"), nil, 0o644)
}

func (l *vcsLister) running(module string) *listing {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.listings[module]
}

func (l *vcsLister) waitersOf(module string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if lst := l.listings[module]; lst != nil {
		return lst.waiters
	}
	return 0
}

// gatedFs holds the removal of the listing's temporary directory until gate
// is closed, and closes entered when the removal starts.
type gatedFs struct {
	afero.Fs
	gate    chan struct{}
	entered chan struct{}
}

func (g *gatedFs) RemoveAll(path string) error {
	if strings.HasPrefix(filepath.Base(path), "go-list") {
		select {
		case <-g.entered:
		default:
			close(g.entered)
		}
		<-g.gate
	}
	return g.Fs.RemoveAll(path)
}

type listResult struct {
	rev      *storage.RevInfo
	versions []string
	err      error
}

func listAsync(ctx context.Context, l *vcsLister, module string) <-chan listResult {
	ch := make(chan listResult, 1)
	go func() {
		rev, versions, err := l.List(ctx, module)
		ch <- listResult{rev: rev, versions: versions, err: err}
	}()
	return ch
}

func receive(t *testing.T, ch <-chan listResult) listResult {
	t.Helper()
	select {
	case res := <-ch:
		return res
	case <-time.After(10 * time.Second):
		t.Fatal("List did not return")
		return listResult{}
	}
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

const testModule = "example.com/mod"

func TestVCSListerCancelledCallerDoesNotFailOthers(t *testing.T) {
	lister, fg := newFakeGoLister(t, afero.NewOsFs(), time.Minute)

	firstCtx, cancelFirst := context.WithCancel(context.Background())
	defer cancelFirst()
	first := listAsync(firstCtx, lister, testModule)
	waitFor(t, "the go command to start", func() bool { return fg.runs() == 1 })

	second := listAsync(context.Background(), lister, testModule)
	waitFor(t, "the second caller to join", func() bool { return lister.waitersOf(testModule) == 2 })

	// The first client goes away while the listing is still running: it is
	// released at once, and the listing keeps running for the second one.
	cancelFirst()
	res := receive(t, first)
	require.ErrorIs(t, res.err, context.Canceled)
	select {
	case <-second:
		t.Fatal("second caller returned before the listing was released")
	default:
	}

	fg.release()
	res = receive(t, second)
	require.NoError(t, res.err)
	require.Equal(t, "v1.1.0", res.rev.Version)
	require.Equal(t, []string{"v1.0.0", "v1.1.0"}, res.versions)
	require.Equal(t, 1, fg.runs())
}

func TestVCSListerLastWaiterWaitsForListingToStop(t *testing.T) {
	fs := &gatedFs{Fs: afero.NewOsFs(), gate: make(chan struct{}), entered: make(chan struct{})}
	lister, fg := newFakeGoLister(t, fs, time.Minute)
	openGate := func() {
		select {
		case <-fs.gate:
		default:
			close(fs.gate)
		}
	}
	t.Cleanup(openGate)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	first := listAsync(ctx, lister, testModule)
	waitFor(t, "the go command to start", func() bool { return fg.runs() == 1 })
	lst := lister.running(testModule)
	require.NotNil(t, lst)

	// The only caller leaves: its listing is canceled, and the cleanup of the
	// canceled listing is held.
	cancel()
	select {
	case <-fs.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("canceled listing did not start its cleanup")
	}

	// A new caller for the same module must not start another listing while
	// the canceled one is still stopping.
	next := listAsync(context.Background(), lister, testModule)

	// Give a wrong implementation time to return or start a second run. This
	// wait cannot make a correct implementation fail.
	time.Sleep(200 * time.Millisecond)
	select {
	case <-first:
		t.Fatal("last caller returned before its canceled listing stopped")
	default:
	}
	require.Equal(t, 1, fg.runs(), "second listing started while the canceled one was stopping")

	openGate()
	res := receive(t, first)
	require.ErrorIs(t, res.err, context.Canceled)
	select {
	case <-lst.done:
	default:
		t.Fatal("last caller returned before its canceled listing stopped")
	}

	waitFor(t, "the next listing to start", func() bool { return fg.runs() == 2 })
	fg.release()
	res = receive(t, next)
	require.NoError(t, res.err)
	require.Equal(t, "v1.1.0", res.rev.Version)
}

func TestVCSListerCancelledCallerStartsNoListing(t *testing.T) {
	lister, fg := newFakeGoLister(t, afero.NewOsFs(), time.Minute)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, err := lister.List(ctx, testModule)
	require.ErrorIs(t, err, context.Canceled)
	require.Nil(t, lister.running(testModule))
	require.Equal(t, 0, fg.runs())
}

func TestVCSListerTimeoutIsGatewayTimeout(t *testing.T) {
	lister, _ := newFakeGoLister(t, afero.NewOsFs(), 200*time.Millisecond)

	_, _, err := lister.List(context.Background(), testModule)
	require.Error(t, err)
	require.Equal(t, errors.KindGatewayTimeout, errors.Kind(err))
}
