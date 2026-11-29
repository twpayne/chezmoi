package cmd

import (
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

var nightridgerFrames = sync.OnceValue(func() []string {
	return makeNightriderFrames("+", ' ', httpProgressWidth)
})

// An httpProgressMeter is an [http.RoundTripper] that displays the progress of
// HTTP GET round trips with a bubbletea program.
type httpProgressMeter struct {
	upstream http.RoundTripper
}

// An httpProgressMeterBodyReadCloser intercepts reads from an
// http.Response.Body in an HTTP round trip to display progress with a
// bubbletea program.
type httpProgressMeterBodyReadCloser struct {
	body     io.ReadCloser
	program  *tea.Program
	resultCh <-chan programRunResult
	canceled *atomic.Bool
}

// An httpProgressModel is a bubbletea model that displays the progress of an
// HTTP round trip as a progress bar.
type httpProgressModel struct {
	url           string
	contentLength int
	bytesRead     int
	progress      progress.Model
	canceled      *atomic.Bool
}

// An httpSpinnerModel is a bubbletea model that displays the progress of an
// HTTP round trip as a spinner.
type httpSpinnerModel struct {
	url      string
	spinner  spinner.Model
	canceled *atomic.Bool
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
func newHTTPProgressMeter(upstream http.RoundTripper) *httpProgressMeter {
	return &httpProgressMeter{
		upstream: upstream,
	}
}

// RoundTrip implements [http.RoundTripper.RoundTrip].
func (m *httpProgressMeter) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := m.upstream.RoundTrip(req)
	if err != nil || req.Method != http.MethodGet {
		return resp, err
	}
	resp.Body = newHTTPProgressMeterBodyReadCloser(resp)
	return resp, nil
}

// newHTTPProgressMeterBodyReadCloser returns a new
// httpProgressMeterBodyReadCloser that displays the progress of reading from
// resp's Body.
func newHTTPProgressMeterBodyReadCloser(resp *http.Response) *httpProgressMeterBodyReadCloser {
	url := resp.Request.URL.String()
	canceled := new(atomic.Bool)

	// Choose the model based on whether the content length is known.
	var model tea.Model
	if resp.ContentLength == 0 {
		// Content length unknown, use a spinner.
		httpSpinner := spinner.New(
			spinner.WithSpinner(spinner.Spinner{
				Frames: nightridgerFrames(),
				FPS:    time.Second / 60,
			}),
		)
		model = httpSpinnerModel{
			url:      url,
			spinner:  httpSpinner,
			canceled: canceled,
		}
	} else {
		// Content length known, use a progress bar.
		httpProgress := progress.New(
			progress.WithWidth(httpProgressWidth),
		)
		httpProgress.Full = '#'
		httpProgress.FullColor = ""
		httpProgress.Empty = ' '
		httpProgress.EmptyColor = ""
		httpProgress.ShowPercentage = false
		model = httpProgressModel{
			url:           url,
			contentLength: int(resp.ContentLength),
			progress:      httpProgress,
			canceled:      canceled,
		}
	}

	// Start the bubbletea program in a separate goroutine.
	program := tea.NewProgram(model)
	resultCh := make(chan programRunResult, 1)
	go func(resultCh chan<- programRunResult) {
		defer close(resultCh)
		model, err := program.Run()
		resultCh <- programRunResult{
			model: model,
			err:   err,
		}
	}(resultCh)

	return &httpProgressMeterBodyReadCloser{
		body:     resp.Body,
		program:  program,
		resultCh: resultCh,
		canceled: canceled,
	}
}

// Close implements io.ReadCloser.Close. It closes the response's body and
// terminates the bubbletea program.
func (rc *httpProgressMeterBodyReadCloser) Close() error {
	err := rc.body.Close()
	rc.program.Send(closeMsg{
		err: err,
	})
	switch programRunResult := <-rc.resultCh; {
	case err != nil:
		return err
	case rc.canceled.Load():
		return chezmoi.NewExitWithCodeError(0)
	default:
		return programRunResult.err
	}
}

// Read implements io.ReadCloser.Read. It communicates progress to the
// bubbletea program.
func (rc *httpProgressMeterBodyReadCloser) Read(p []byte) (int, error) {
	if rc.canceled.Load() {
		return 0, io.EOF
	}
	n, err := rc.body.Read(p)
	rc.program.Send(readMsg{
		n:   n,
		err: err,
	})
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
			m.canceled.Store(true)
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
			m.canceled.Store(true)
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
