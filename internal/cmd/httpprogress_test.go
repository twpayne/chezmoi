package cmd

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/alecthomas/assert/v2"

	"chezmoi.io/chezmoi/v2/internal/chezmoi"
	"chezmoi.io/chezmoi/v2/internal/chezmoiassert"
)

func TestHTTPProgressMeter(t *testing.T) {
	for _, tc := range []struct {
		name          string
		contentLength string
		body          string
		stall         bool
	}{
		{name: "empty", contentLength: "0"},
		{name: "known_length", contentLength: "4", body: "data"},
		{name: "unknown_length", body: "data"},
		{name: "cancel_known_length", contentLength: "8", body: "data", stall: true},
		{name: "cancel_unknown_length", body: "data", stall: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.contentLength != "" {
					w.Header().Set("Content-Length", tc.contentLength)
				}
				_, _ = io.WriteString(w, tc.body)
				_ = http.NewResponseController(w).Flush()
				if tc.stall {
					<-r.Context().Done()
				}
			}))
			defer server.Close()

			client := &http.Client{
				Transport: newHTTPProgressMeter(
					http.DefaultTransport,
					tea.WithInput(nil),
					tea.WithOutput(io.Discard),
				),
			}
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, http.NoBody)
			assert.NoError(t, err)
			resp, err := client.Do(req)
			assert.NoError(t, err)
			defer func() { _ = resp.Body.Close() }()

			if !tc.stall {
				data, err := io.ReadAll(resp.Body)
				assert.NoError(t, err)
				assert.Equal(t, tc.body, string(data))
				assert.NoError(t, resp.Body.Close())
				return
			}

			// Read the data sent so far, then cancel while the server is
			// stalled.
			_, err = io.ReadFull(resp.Body, make([]byte, len(tc.body)))
			assert.NoError(t, err)
			body := chezmoiassert.Type[*httpProgressMeterBodyReadCloser](t, resp.Body)
			go body.program.Send(tea.KeyPressMsg{
				Code: 'c',
				Mod:  tea.ModCtrl,
			})
			_, err = io.ReadAll(resp.Body)
			chezmoiassert.ErrorIsType[*chezmoi.ExitWithCodeError](t, err)
			chezmoiassert.ErrorIsType[*chezmoi.ExitWithCodeError](t, resp.Body.Close())
		})
	}
}

// TestHTTPProgressMeterUnreadResponse tests that the bubbletea program is not
// started for responses that are never read, as the HTTP cache discards such
// responses without closing them. See
// https://github.com/twpayne/chezmoi/issues/5338.
func TestHTTPProgressMeterUnreadResponse(t *testing.T) {
	for _, tc := range []struct {
		name       string
		statusCode int
		body       string
	}{
		{name: "not_modified", statusCode: http.StatusNotModified},
		{name: "service_unavailable", statusCode: http.StatusServiceUnavailable, body: "error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.statusCode)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()

			client := &http.Client{
				Transport: newHTTPProgressMeter(
					http.DefaultTransport,
					tea.WithInput(nil),
					tea.WithOutput(io.Discard),
				),
			}
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, http.NoBody)
			assert.NoError(t, err)
			resp, err := client.Do(req)
			assert.NoError(t, err)
			defer func() { _ = resp.Body.Close() }()

			body, ok := resp.Body.(*httpProgressMeterBodyReadCloser)
			assert.Equal(t, tc.body != "", ok)
			if ok {
				assert.Zero(t, body.program)
			}
			assert.NoError(t, resp.Body.Close())
		})
	}
}

func TestMakeNightriderFrames(t *testing.T) {
	for i, tc := range []struct {
		shape    string
		padding  rune
		width    int
		expected []string
	}{
		{
			shape:   "+",
			padding: ' ',
			width:   1,
			expected: []string{
				"+",
			},
		},
		{
			shape:   "+",
			padding: ' ',
			width:   2,
			expected: []string{
				"+ ",
				" +",
			},
		},
		{
			shape:   "+",
			padding: ' ',
			width:   3,
			expected: []string{
				"+  ",
				" + ",
				"  +",
				" + ",
			},
		},
		{
			shape:   "<=>",
			padding: ' ',
			width:   1,
			expected: []string{
				"<",
			},
		},
		{
			shape:   "<=>",
			padding: ' ',
			width:   4,
			expected: []string{
				"<=> ",
				" <=>",
			},
		},
		{
			shape:   "<=>",
			padding: ' ',
			width:   5,
			expected: []string{
				"<=>  ",
				" <=> ",
				"  <=>",
				" <=> ",
			},
		},
		{
			shape:   "<=>",
			padding: ' ',
			width:   6,
			expected: []string{
				"<=>   ",
				" <=>  ",
				"  <=> ",
				"   <=>",
				"  <=> ",
				" <=>  ",
			},
		},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			actual := makeNightriderFrames(tc.shape, tc.padding, tc.width)
			assert.Equal(t, tc.expected, actual)
		})
	}
}
