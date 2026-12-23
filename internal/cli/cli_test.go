package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/provider"
	"github.com/fish0373/argless/internal/testutil"
)

func TestGenerate(t *testing.T) {
	dir := testutil.Setup(t)
	testutil.Write(t, filepath.Join(dir, ".argless/config.yaml"), `explainCommand: true`)
	calls := make(chan provider.Request, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected endpoint or leaked key")
		}
		var data provider.Request
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Error(err)
		}
		calls <- data
		fmt.Fprint(w, `{"choices":[{"message":{"content":"testcli run"}}]}`)
	}))
	defer server.Close()
	t.Setenv("ARGLESS_BASE_URL", server.URL+"/v1/")
	for _, tc := range []struct {
		args   []string
		prompt string
		local  bool
	}{
		{[]string{"missing-argless-test", "hello"}, "missing-argless-test hello", false},
		{[]string{"列出", "所有檔案"}, "列出 所有檔案", false},
		{[]string{"get kubernetes pod list"}, "get kubernetes pod list", false},
		{[]string{"ask", "testcli", "say", "hi"}, "testcli say hi", false},
		{[]string{"testcli", "say", "hi"}, "testcli say hi", true},
	} {
		if err := Run(append([]string{"--print"}, tc.args...)); err != nil {
			t.Fatal(err)
		}
		data := <-calls
		m := data.Messages
		if strings.Contains(m[0].Content, "explanation") || data.Model != "test-model" || m[len(m)-1].Content != tc.prompt {
			t.Fatal(data)
		}
		if !tc.local && len(m) != 2 {
			t.Fatal(m)
		}
		if tc.local && (len(m) != 4 || !strings.Contains(m[2].Content, "Usage: testcli")) {
			t.Fatal(m)
		}
		if _, err := os.Stat(filepath.Join(dir, "ran")); !os.IsNotExist(err) {
			t.Fatal("print executed command")
		}
	}
}

func TestAmbiguousProgramName(t *testing.T) {
	dir := testutil.Setup(t)
	testutil.Write(t, filepath.Join(dir, "write"), "#!/bin/sh\necho 'Usage: write user'")
	testutil.MockVerification(t, func(r *http.Request) {
		var data provider.Request
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Fatal(err)
		}
		m := data.Messages
		if len(m) != 4 || m[3].Content != "write eks cluster info to kubeconfig" || !strings.Contains(m[2].Content, "Usage: write user") || strings.Contains(m[1].Content, "Start the command with") {
			t.Fatal(m)
		}
	}, 200, `{"choices":[{"message":{"content":"aws eks update-kubeconfig --name example"}}]}`)
	if err := Run([]string{"--print", "write", "eks", "cluster", "info", "to", "kubeconfig"}); err != nil {
		t.Fatal(err)
	}
}

func TestInitialUnsureFallback(t *testing.T) {
	for _, tc := range []struct {
		name, first, second string
		ask, fail           bool
	}{
		{"ignore unrelated help", "UNSURE", "aws eks update-kubeconfig --region us-west-2 --name example-eks-cluster", false, false},
		{"stop after second unsure", "UNSURE", "UNSURE", false, true},
		{"explicit ask", "UNSURE", "", true, true},
		{"invalid multiline", "echo one\necho two", "", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testutil.Setup(t)
			testutil.Write(t, filepath.Join(dir, "write"), "#!/bin/sh\necho 'Usage: write user'")
			const prompt = "write eks cluster info to kubeconfig in us-west-2 cluster name is example-eks-cluster"
			args := []string{"--print"}
			if tc.ask {
				args = append(args, "ask")
			}
			calls := 0
			old := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = old })
			http.DefaultTransport = testutil.MockTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				var req provider.Request
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Fatal(err)
				}
				m := req.Messages
				want := 2
				if calls == 1 && !tc.ask {
					want = 4
				}
				if len(m) != want || m[len(m)-1].Content != prompt || calls > 2 {
					t.Fatal(calls, m)
				}
				reply := tc.first
				if calls == 2 {
					reply = tc.second
				}
				data, _ := json.Marshal(reply)
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(fmt.Sprintf(`{"choices":[{"message":{"content":%s}}]}`, data)))}, nil
			})
			err := Run(append(args, strings.Fields(prompt)...))
			expected := 1
			if tc.second != "" {
				expected = 2
			}
			if calls != expected || (err != nil) != tc.fail {
				t.Fatal(calls, err)
			}
		})
	}
}
