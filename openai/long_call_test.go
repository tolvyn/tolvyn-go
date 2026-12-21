package openai

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	oai "github.com/openai/openai-go"
	tolvyn "github.com/tolvyn/tolvyn-go"
)

// With fail-open on, the client gave up on a call after 30 seconds without its answer's first byte, while the
// provider worked on, and the OpenAI SDK sent it again, twice: three calls for one, and an error. A model may
// think for minutes.
func TestACallLongerThan30SecondsIsSentOnceAndAnswered(t *testing.T) {
	if testing.Short() {
		t.Skip("takes 31 seconds")
	}
	var sent atomic.Int64
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent.Add(1)
		io.Copy(io.Discard, r.Body)
		select {
		case <-time.After(31 * time.Second):
		case <-r.Context().Done():
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"1","object":"chat.completion","model":"m","choices":[{"index":0,"finish_reason":"stop",`+
			`"message":{"role":"assistant","content":"done"}}]}`)
	}))
	defer proxy.Close()
	began := time.Now()
	c := NewClient(tolvyn.ClientOptions{TolvynAPIKey: "tlv_test_x", ProviderAPIKey: "sk-x", ProxyURL: proxy.URL + "/v1/proxy/openai/"})
	answer, err := c.Chat.Completions.New(context.Background(), oai.ChatCompletionNewParams{
		Model:    oai.F("m"),
		Messages: oai.F([]oai.ChatCompletionMessageParamUnion{oai.UserMessage("hi")}),
	})
	if err != nil || sent.Load() != 1 || answer.Choices[0].Message.Content != "done" {
		t.Errorf("after %v: sent %d times, error %v; want it sent once and answered", time.Since(began).Round(time.Second), sent.Load(), err)
	}
}
