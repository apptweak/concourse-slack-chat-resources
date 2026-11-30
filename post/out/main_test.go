package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/apptweak/concourse-slack-chat-resources/utils"
	"github.com/slack-go/slack"
)

// fakeSlack answers every Web API call with the given JSON body.
func fakeSlack(t *testing.T, body string) *slack.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return slack.New("xoxb-test", slack.OptionAPIURL(srv.URL+"/"))
}

func uploadRequest(t *testing.T) (*utils.OutRequest, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "report.csv"), []byte("a,b\n1,2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	req := &utils.OutRequest{}
	req.Source.ChannelId = "C123"
	req.Params.Upload = &utils.Upload{File: "report.csv", Title: "Report"}
	return req, dir
}

func TestUploadFileReturnsSlackError(t *testing.T) {
	client := fakeSlack(t, `{"ok":false,"error":"not_in_channel"}`)
	req, dir := uploadRequest(t)
	resp := &utils.OutResponse{Version: utils.Version{"timestamp": "1.2"}}

	err := uploadFile(resp, req, client, dir)

	if err == nil {
		t.Fatal("expected an error when Slack refuses the upload, got nil")
	}
	if !strings.Contains(err.Error(), "not_in_channel") {
		t.Fatalf("error should carry Slack's reason, got %q", err)
	}
}

func TestUploadFileWithoutFileOrContentIsNotAnError(t *testing.T) {
	client := fakeSlack(t, `{"ok":true}`)
	req := &utils.OutRequest{}
	req.Source.ChannelId = "C123"
	req.Params.Upload = &utils.Upload{Title: "Nothing"}
	resp := &utils.OutResponse{Version: utils.Version{"timestamp": "1.2"}}

	if err := uploadFile(resp, req, client, t.TempDir()); err != nil {
		t.Fatalf("missing file/content should only warn, got %v", err)
	}
}
