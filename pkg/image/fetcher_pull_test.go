package image

import (
	"bytes"
	"context"
	"io"
	"iter"
	"strings"
	"testing"

	"github.com/heroku/color"
	"github.com/moby/moby/api/types/jsonstream"
	"github.com/moby/moby/client"
	"github.com/sclevine/spec"
	"github.com/sclevine/spec/report"

	"github.com/buildpacks/pack/pkg/logging"
)

type fakeImagePullResponse struct {
	io.ReadCloser
}

func (f *fakeImagePullResponse) JSONMessages(_ context.Context) iter.Seq2[jsonstream.Message, error] {
	return func(yield func(jsonstream.Message, error) bool) {}
}

func (f *fakeImagePullResponse) Wait(_ context.Context) error {
	return nil
}

type fakePullDockerClient struct {
	client.APIClient
	pullResp client.ImagePullResponse
	pullErr  error
}

func (f *fakePullDockerClient) ImagePull(_ context.Context, _ string, _ client.ImagePullOptions) (client.ImagePullResponse, error) {
	return f.pullResp, f.pullErr
}

func TestFetcherPullOutput(t *testing.T) {
	spec.Run(t, "FetcherPullOutput", testFetcherPullOutput, spec.Report(report.Terminal{}))
}

func testFetcherPullOutput(t *testing.T, when spec.G, it spec.S) {
	when("#pullImage", func() {
		it("emits newline-separated status lines without CR or ANSI cursor escapes in non-interactive mode", func() {
			color.Disable(true)
			defer color.Disable(false)
			t.Setenv("CI", "true")

			stream := strings.Join([]string{
				`{"status":"Pulling from cnbs/sample-builder","id":"bionic"}`,
				`{"status":"Pulling fs layer","progressDetail":{},"id":"247050f6b202"}`,
				`{"status":"Downloading","progressDetail":{"current":1024,"total":2048},"progress":"[=====>] 1.024kB/2.048kB","id":"247050f6b202"}`,
				`{"status":"Verifying Checksum","progressDetail":{},"id":"247050f6b202"}`,
				`{"status":"Download complete","progressDetail":{},"id":"247050f6b202"}`,
				`{"status":"Extracting","progressDetail":{"current":1024,"total":2048},"progress":"[=====>] 1.024kB/2.048kB","id":"247050f6b202"}`,
				`{"status":"Pull complete","progressDetail":{},"id":"247050f6b202"}`,
				`{"status":"Digest: sha256:0123456789abcdef"}`,
				`{"status":"Status: Downloaded newer image for cnbs/sample-builder:bionic"}`,
			}, "\n") + "\n"

			mockDocker := &fakePullDockerClient{
				pullResp: &fakeImagePullResponse{ReadCloser: io.NopCloser(strings.NewReader(stream))},
			}

			var outBuf bytes.Buffer
			fetcher := NewFetcher(logging.NewLogWithWriters(&outBuf, &outBuf), mockDocker)

			if err := fetcher.pullImage(context.Background(), "cnbs/sample-builder:bionic", nil); err != nil {
				t.Fatalf("pullImage returned unexpected error: %v", err)
			}

			out := outBuf.String()
			for _, want := range []string{
				"247050f6b202: Pulling fs layer\n",
				"247050f6b202: Verifying Checksum\n",
				"247050f6b202: Download complete\n",
				"247050f6b202: Pull complete\n",
			} {
				if !strings.Contains(out, want) {
					t.Fatalf("expected output to contain %q, got:\n%s", want, out)
				}
			}
			for _, unwanted := range []string{"\r", "\x1b[1A", "\x1b[2K", "Pulling fs layer247050f6b202:"} {
				if strings.Contains(out, unwanted) {
					t.Fatalf("expected output not to contain %q, got:\n%s", unwanted, out)
				}
			}
		})
	})

	when("colorizedWriter#Write", func() {
		it("returns len(p) even when ANSI color expansion increases written bytes", func() {
			color.Disable(false)

			var buf bytes.Buffer
			cw := &colorizedWriter{writer: &buf}
			input := []byte("247050f6b202: Downloading\n")
			n, writeErr := cw.Write(input)
			if writeErr != nil {
				t.Fatalf("Write returned unexpected error: %v", writeErr)
			}
			if n != len(input) {
				t.Fatalf("Write returned n=%d, want %d", n, len(input))
			}
			if n > len(input) {
				t.Fatalf("Write returned n=%d > len(input)=%d", n, len(input))
			}
		})
	})
}
