package cmd

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"chezmoi.io/chezmoi/v2/internal/chezmoi"
)

const httpProgressWidth = 38

var nightriderFrames = sync.OnceValue(func() []string {
	return makeNightriderFrames("+", ' ', httpProgressWidth)
})

// An httpProgressMeter is an [http.RoundTripper] that displays the progress of
// HTTP GET round trips with a bubbletea program.
type httpProgressMeter struct {
	upstream       http.RoundTripper
	programOptions []tea.ProgramOption
}

// An httpProgressMeterBodyReadCloser intercepts reads from an
// http.Response.Body in an HTTP round trip to display progress with a
// bubbletea program. The program is only started on the first read because
// callers, notably the HTTP cache, may discard responses without closing them,
// which would otherwise leave the terminal in raw mode.
type httpProgressMeterBodyReadCloser struct {
	body      io.ReadCloser
	program   *tea.Program // program is nil if it has not been started.
	startOnce sync.Once
	start     func()
	resultCh  <-chan programRunResult
	canceled  *atomic.Bool
	cancel    context.CancelFunc
}

// An httpProgressModel is a bubbletea model that displays the progress of an
// HTTP round trip as a progress bar.
type httpProgressModel struct {
	url           string
	contentLength int
	bytesRead     int
	progress      progress.Model
	cancel        context.CancelFunc
}

// An httpSpinnerModel is a bubbletea model that displays the progress of an
// HTTP round trip as a spinner.
type httpSpinnerModel struct {
	url     string
	spinner spinner.Model
	cancel  context.CancelFunc
}

type readMsg struct {
	n   int
	err error
}

type closeMsg struct {
	err error
}

type programRunResult struct {
	model tea.Model
	err   error
}

// newHTTPProgressMeter returns a new httpProgressMeter.
func newHTTPProgressMeter(upstream http.RoundTripper, programOptions ...tea.ProgramOption) *httpProgressMeter {
	return &httpProgressMeter{
		upstream:       upstream,
		programOptions: programOptions,
	}
}

// RoundTrip implements [http.RoundTripper.RoundTrip].
func (m *httpProgressMeter) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != http.MethodGet {
		return m.upstream.RoundTrip(req)
	}

	// Use a cancelable context so that the user can interrupt blocked reads.
	ctx, cancel := context.WithCancel(req.Context())
	resp, err := m.upstream.RoundTrip(req.WithContext(ctx))
	if err != nil {
		cancel()
		return resp, err
	}
	resp.Request = req

	// If the body is empty then there is no progress to display.
	if resp.ContentLength == 0 {
		cancel()
		return resp, nil
	}

	resp.Body = newHTTPProgressMeterBodyReadCloser(resp, cancel, m.programOptions...)
	return resp, nil
}

// newHTTPProgressModel returns a new bubbletea model that displays the progress
// of an HTTP round trip.
func newHTTPProgressModel(url string, contentLength int64, cancel context.CancelFunc) tea.Model {
	if contentLength < 0 {
		// Content length unknown, use a spinner.
		return httpSpinnerModel{
			url: url,
			spinner: spinner.New(
				spinner.WithSpinner(spinner.Spinner{
					Frames: nightriderFrames(),
					FPS:    time.Second / 60,
				}),
			),
			cancel: cancel,
		}
	}

	// Content length known, use a progress bar.
	httpProgress := progress.New(
		progress.WithWidth(httpProgressWidth),
	)
	httpProgress.Full = '#'
	httpProgress.FullColor = ""
	httpProgress.Empty = ' '
	httpProgress.EmptyColor = ""
	httpProgress.ShowPercentage = false
	return httpProgressModel{
		url:           url,
		contentLength: int(contentLength),
		progress:      httpProgress,
		cancel:        cancel,
	}
}

// newHTTPProgressMeterBodyReadCloser returns a new
// httpProgressMeterBodyReadCloser that displays the progress of reading from
// resp's Body. cancel must cancel the context of the request that produced
// resp.
func newHTTPProgressMeterBodyReadCloser(
	resp *http.Response,
	cancel context.CancelFunc,
	programOptions ...tea.ProgramOption,
) *httpProgressMeterBodyReadCloser {
	canceled := new(atomic.Bool)
	model := newHTTPProgressModel(resp.Request.URL.String(), resp.ContentLength, func() {
		canceled.Store(true)
		cancel()
	})

	rc := &httpProgressMeterBodyReadCloser{
		body:     resp.Body,
		canceled: canceled,
		cancel:   cancel,
	}
	rc.start = func() {
		// Start the bubbletea program in a separate goroutine.
		program := tea.NewProgram(model, programOptions...)
		resultCh := make(chan programRunResult, 1)
		go func() {
			defer close(resultCh)
			model, err := program.Run()
			resultCh <- programRunResult{
				model: model,
				err:   err,
			}
		}()
		rc.program = program
		rc.resultCh = resultCh
	}
	return rc
}

// Close implements io.ReadCloser.Close. It closes the response's body and
// terminates the bubbletea program.
func (rc *httpProgressMeterBodyReadCloser) Close() error {
	err := rc.body.Close()
	rc.cancel()

	// Prevent the program from starting if it has not already started.
	rc.startOnce.Do(func() {})
	if rc.program == nil {
		return err
	}

	rc.program.Send(closeMsg{
		err: err,
	})
	switch programRunResult := <-rc.resultCh; {
	case rc.canceled.Load():
		return chezmoi.NewExitWithCodeError(0)
	case err != nil:
		return err
	default:
		return programRunResult.err
	}
}

// Read implements io.ReadCloser.Read. It communicates progress to the bubbletea
// program. If the user cancels then it returns an error other than [io.EOF] so
// that callers do not mistake truncated data for a complete response.
func (rc *httpProgressMeterBodyReadCloser) Read(p []byte) (int, error) {
	if rc.canceled.Load() {
		return 0, chezmoi.NewExitWithCodeError(0)
	}
	rc.startOnce.Do(rc.start)
	n, err := rc.body.Read(p)
	if rc.program != nil {
		rc.program.Send(readMsg{
			n:   n,
			err: err,
		})
	}
	if err != nil && rc.canceled.Load() {
		return n, chezmoi.NewExitWithCodeError(0)
	}
	return n, err
}

func (m httpProgressModel) Init() tea.Cmd {
	return nil
}

func (m httpProgressModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case readMsg:
		if msg.err != nil {
			return m, tea.Quit
		}
		m.bytesRead += msg.n
		cmd := m.progress.SetPercent(float64(m.bytesRead) / float64(m.contentLength))
		return m, cmd
	case closeMsg:
		return m, tea.Quit
	case progress.FrameMsg:
		model, cmd := m.progress.Update(msg)
		m.progress = model.(progress.Model) //nolint:forcetypeassert,revive
		return m, cmd
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.cancel()
			return m, tea.Quit
		default:
			return m, nil
		}
	default:
		return m, nil
	}
}

func (m httpProgressModel) View() string {
	return "[" + m.progress.View() + "] " + m.url
}

func (m httpSpinnerModel) Init() tea.Cmd {
	return nil
}

func (m httpSpinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case readMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(m.spinner.Tick())
		return m, cmd
	case closeMsg:
		return m, tea.Quit
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.cancel()
			return m, tea.Quit
		default:
			return m, nil
		}
	default:
		return m, nil
	}
}

func (m httpSpinnerModel) View() string {
	return "[" + m.spinner.View() + "] " + m.url
}

func makeNightriderFrames(shape string, padding rune, width int) []string {
	delta := width - len(shape)
	if delta <= 0 {
		return []string{shape[:width]}
	}
	frames := make([]string, 2*delta)
	paddingStr := string([]rune{padding})
	for i := 0; i <= delta; i++ {
		frames[i] = strings.Repeat(paddingStr, i) + shape + strings.Repeat(paddingStr, delta-i)
	}
	for i := delta + 1; i < 2*delta; i++ {
		frames[i] = frames[2*delta-i]
	}
	return frames
}
