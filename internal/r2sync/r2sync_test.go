package r2sync

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestSyncer_NilSafety(t *testing.T) {
	var s *Syncer
	// All operations must gracefully no-op without panics
	if s.Enqueue(Job{}) {
		t.Errorf("Expected Enqueue on nil syncer to return false")
	}
	s.OnDone(func(Job, error) {})
	s.Start(context.Background())
}

func TestSyncer_QueueFullDrop(t *testing.T) {
	s := &Syncer{
		queue: make(chan Job, 2),
	}

	var droppedJob Job
	var droppedErr error
	var mu sync.Mutex

	s.OnDone(func(j Job, err error) {
		mu.Lock()
		droppedJob = j
		droppedErr = err
		mu.Unlock()
	})

	// Fill queue buffer
	if !s.Enqueue(Job{R2Key: "file1.zst"}) {
		t.Errorf("Failed to enqueue job 1")
	}
	if !s.Enqueue(Job{R2Key: "file2.zst"}) {
		t.Errorf("Failed to enqueue job 2")
	}

	// 3rd job must drop non-blockingly
	ok := s.Enqueue(Job{R2Key: "file3.zst"})
	if ok {
		t.Errorf("Expected 3rd enqueue to return false on full buffer")
	}

	mu.Lock()
	defer mu.Unlock()
	if droppedJob.R2Key != "file3.zst" {
		t.Errorf("Expected dropped job file3.zst, got %s", droppedJob.R2Key)
	}
	if droppedErr == nil || !strings.Contains(droppedErr.Error(), "sync queue full") {
		t.Errorf("Expected sync queue full error, got %v", droppedErr)
	}
}

func TestSyncer_EnqueueBlockingPaced(t *testing.T) {
	s := &Syncer{
		queue: make(chan Job, 1),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Fill queue
	if err := s.enqueueBlocking(ctx, Job{R2Key: "item1"}); err != nil {
		t.Fatalf("Failed to enqueue item1: %v", err)
	}

	// Second enqueue in goroutine
	enqueued := make(chan struct{})
	go func() {
		_ = s.enqueueBlocking(ctx, Job{R2Key: "item2"})
		close(enqueued)
	}()

	// Confirm it is blocked
	select {
	case <-enqueued:
		t.Fatal("enqueueBlocking should have blocked on full channel")
	case <-time.After(50 * time.Millisecond):
		// Expected: still blocked
	}

	// Drain item1
	<-s.queue

	// Now it should unblock
	select {
	case <-enqueued:
		// Success
	case <-time.After(500 * time.Millisecond):
		t.Fatal("enqueueBlocking timed out after channel drained")
	}
}

func TestSyncer_KeyNormalization(t *testing.T) {
	s := &Syncer{
		queue: make(chan Job, 10),
	}

	tests := []struct {
		inputKey string
		expected string
	}{
		{"/vBook/backup.tar.zst", "vBook/backup.tar.zst"},
		{"vBook\\nested\\file.zst", "vBook/nested/file.zst"},
		{"///books/tru_tien.epub", "books/tru_tien.epub"},
		{"clean_file.txt", "clean_file.txt"},
	}

	for _, tt := range tests {
		s.Enqueue(Job{R2Key: tt.inputKey})
		job := <-s.queue
		if job.R2Key != tt.expected {
			t.Errorf("Key normalization mismatch for %q: expected %q, got %q", tt.inputKey, tt.expected, job.R2Key)
		}
	}
}

func TestSyncer_IgnoreHiddenAndTempFiles(t *testing.T) {
	s := &Syncer{
		queue: make(chan Job, 10),
	}

	ignoredKeys := []string{
		".gitkeep",
		"data/.gitkeep",
		".DS_Store",
		"vbook_backup/.DS_Store",
		"upload.tar.zst.tmp",
		"vbook_backup/partial.tmp",
		".hidden_folder/file.zst",
	}

	for _, k := range ignoredKeys {
		enqueued := s.Enqueue(Job{R2Key: k})
		if enqueued {
			t.Errorf("Expected key %q to be ignored and dropped, but was enqueued", k)
		}
	}

	if len(s.queue) != 0 {
		t.Errorf("Queue should be empty, but has %d items", len(s.queue))
	}
}

func TestSyncer_DeletePrefix_OnlyMatchingDirectory(t *testing.T) {
	var mu sync.Mutex
	var deletedKeys []string

	client := s3.New(s3.Options{
		BaseEndpoint: aws.String("https://r2.example.invalid"),
		Region:       "auto",
		Credentials:  credentials.NewStaticCredentialsProvider("ak", "sk", ""),
		UsePathStyle: true,
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.Method == http.MethodGet && req.URL.Query().Get("list-type") == "2" {
					prefix := req.URL.Query().Get("prefix")
					if prefix != "vbook_backup/" {
						t.Errorf("expected prefix vbook_backup/, got %q", prefix)
					}
					token := req.URL.Query().Get("continuation-token")
					var xmlBody string
					if token == "" {
						xmlBody = `<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <Name>test-bucket</Name>
  <Prefix>vbook_backup/</Prefix>
  <IsTruncated>true</IsTruncated>
  <NextContinuationToken>page2</NextContinuationToken>
  <Contents><Key>vbook_backup/a.tar.zst</Key><Size>10</Size></Contents>
</ListBucketResult>`
					} else {
						xmlBody = `<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <Name>test-bucket</Name>
  <Prefix>vbook_backup/</Prefix>
  <IsTruncated>false</IsTruncated>
  <Contents><Key>vbook_backup/sub/b.tar.zst</Key><Size>20</Size></Contents>
</ListBucketResult>`
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/xml"}},
						Body:       io.NopCloser(strings.NewReader(xmlBody)),
						Request:    req,
					}, nil
				}
				if req.Method == http.MethodDelete {
					key := strings.TrimPrefix(req.URL.Path, "/test-bucket/")
					mu.Lock()
					deletedKeys = append(deletedKeys, key)
					mu.Unlock()
					return &http.Response{
						StatusCode: http.StatusNoContent,
						Body:       io.NopCloser(strings.NewReader("")),
						Request:    req,
					}, nil
				}
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Body:       io.NopCloser(strings.NewReader("")),
					Request:    req,
				}, nil
			}),
		},
	})

	s := &Syncer{
		client: client,
		bucket: "test-bucket",
		queue:  make(chan Job, 10),
	}

	if err := s.deletePrefix(context.Background(), Job{Action: ActionDeletePrefix, R2Key: "vbook_backup"}); err != nil {
		t.Fatalf("deletePrefix failed: %v", err)
	}

	// Must delete exact key "vbook_backup" plus both paginated objects under "vbook_backup/"
	expected := []string{"vbook_backup", "vbook_backup/a.tar.zst", "vbook_backup/sub/b.tar.zst"}
	if len(deletedKeys) != len(expected) {
		t.Fatalf("expected deleted keys %v, got %v", expected, deletedKeys)
	}
	for i, exp := range expected {
		if deletedKeys[i] != exp {
			t.Errorf("deletedKeys[%d] = %q; want %q", i, deletedKeys[i], exp)
		}
	}
}

func TestSyncer_DeletePrefix_PartialError(t *testing.T) {
	client := s3.New(s3.Options{
		BaseEndpoint: aws.String("https://r2.example.invalid"),
		Region:       "auto",
		Credentials:  credentials.NewStaticCredentialsProvider("ak", "sk", ""),
		UsePathStyle: true,
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.Method == http.MethodGet && req.URL.Query().Get("list-type") == "2" {
					xmlBody := `<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <Name>test-bucket</Name>
  <Prefix>vbook_backup/</Prefix>
  <IsTruncated>false</IsTruncated>
  <Contents><Key>vbook_backup/fail.tar.zst</Key><Size>10</Size></Contents>
</ListBucketResult>`
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/xml"}},
						Body:       io.NopCloser(strings.NewReader(xmlBody)),
						Request:    req,
					}, nil
				}
				if req.Method == http.MethodDelete && strings.HasSuffix(req.URL.Path, "fail.tar.zst") {
					return &http.Response{
						StatusCode: http.StatusInternalServerError,
						Body:       io.NopCloser(strings.NewReader("internal error")),
						Request:    req,
					}, nil
				}
				return &http.Response{
					StatusCode: http.StatusNoContent,
					Body:       io.NopCloser(strings.NewReader("")),
					Request:    req,
				}, nil
			}),
		},
	})

	s := &Syncer{
		client: client,
		bucket: "test-bucket",
		queue:  make(chan Job, 10),
	}

	err := s.deletePrefix(context.Background(), Job{Action: ActionDeletePrefix, R2Key: "vbook_backup"})
	if err == nil || !strings.Contains(err.Error(), "1 object(s) failed") {
		t.Fatalf("expected partial deletion error reporting 1 failed object, got: %v", err)
	}
}

func TestSyncer_StartupScan_ReconcilesSizeMismatch(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "vbook_r2sync_size_*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tempDir)

	_ = os.WriteFile(filepath.Join(tempDir, "same.tar.zst"), []byte("12345"), 0644)       // 5 bytes (same)
	_ = os.WriteFile(filepath.Join(tempDir, "changed.tar.zst"), []byte("12345678"), 0644) // 8 bytes (diff from R2 5)
	_ = os.WriteFile(filepath.Join(tempDir, "missing.tar.zst"), []byte("new"), 0644)      // missing on R2

	client := s3.New(s3.Options{
		BaseEndpoint: aws.String("https://r2.example.invalid"),
		Region:       "auto",
		Credentials:  credentials.NewStaticCredentialsProvider("ak", "sk", ""),
		UsePathStyle: true,
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				xmlBody := `<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <Name>test-bucket</Name>
  <IsTruncated>false</IsTruncated>
  <Contents><Key>same.tar.zst</Key><Size>5</Size></Contents>
  <Contents><Key>changed.tar.zst</Key><Size>5</Size></Contents>
</ListBucketResult>`
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/xml"}},
					Body:       io.NopCloser(strings.NewReader(xmlBody)),
					Request:    req,
				}, nil
			}),
		},
	})

	s := &Syncer{
		client:  client,
		bucket:  "test-bucket",
		baseDir: tempDir,
		queue:   make(chan Job, 10),
	}

	s.startupScan(context.Background())

	queued := make(map[string]bool)
	for len(s.queue) > 0 {
		job := <-s.queue
		queued[job.R2Key] = true
	}

	if queued["same.tar.zst"] {
		t.Errorf("same.tar.zst should not be re-queued when local and R2 sizes match")
	}
	if !queued["changed.tar.zst"] {
		t.Errorf("changed.tar.zst should be re-queued when local and R2 sizes differ")
	}
	if !queued["missing.tar.zst"] {
		t.Errorf("missing.tar.zst should be queued when absent on R2")
	}
}
