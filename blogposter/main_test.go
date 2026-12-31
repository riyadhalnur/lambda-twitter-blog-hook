package main

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/aws/aws-lambda-go/events"
)

type captureTweet struct {
	status string
}

func (c *captureTweet) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := req.ParseForm(); err != nil {
		return nil, err
	}
	c.status = req.Form.Get("status")
	return &http.Response{
		Request:    req,
		StatusCode: http.StatusOK,
		Body:       ioutil.NopCloser(strings.NewReader(`{"text":"ok"}`)),
		Header:     make(http.Header),
	}, nil
}

func TestPostTags(t *testing.T) {
	originalClient, originalLink := http.DefaultClient, baseLink
	defer func() { http.DefaultClient, baseLink = originalClient, originalLink }()
	baseLink = "https://example.org/"
	capture := &captureTweet{}
	http.DefaultClient = &http.Client{Transport: capture}

	post := func(title, footer string) int {
		capture.status = ""
		message := "[NEW POST]\n" + title + "\nhello\n" + footer
		body, err := json.Marshal(map[string]interface{}{
			"commits": []map[string]string{{"message": message}},
		})
		if err != nil {
			t.Fatal(err)
		}
		response, err := Handler(events.APIGatewayProxyRequest{
			Headers: map[string]string{"x-gitlab-token": hookSecret},
			Body:    string(body),
		})
		if err != nil {
			t.Fatal(err)
		}
		return response.StatusCode
	}

	if post("Hello", "ordinary commit body") != http.StatusOK ||
		!strings.HasSuffix(capture.status, "Hello https://example.org/hello") {
		t.Fatalf("unexpected untagged post %q", capture.status)
	}
	plain := capture.status
	post("Hello", "Tags: Go, #go, open source, 中文, !!!, 12\nOther: notes")
	if capture.status != plain+" #Go #opensource #中文" {
		t.Errorf("unexpected hashtags %q", capture.status)
	}
	post("Hello", "tags: "+strings.Repeat("界", 140)+", short")
	if capture.status != plain+" #short" || utf8.RuneCountInString(capture.status) > 280 {
		t.Errorf("expected only the fitting tag, got %q", capture.status)
	}
	if post(strings.Repeat("a", 281), "Tags: go") != http.StatusBadRequest || capture.status != "" {
		t.Error("an oversized base post must not be sent")
	}
}
