package scheduleyourapi

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestStartSchedule_SendsRequest(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	StartSchedule(APISchedule{
		ScheduleName:       "send-test",
		ExecutionTimestamp: time.Now().Add(1 * time.Second).Unix(),
		Method:             "POST",
		TargetURL:          srv.URL,
		Data:               map[string]interface{}{"item": "potion"},
	})

	if hits.Load() != 1 {
		t.Fatalf("expected 1 request, got %d", hits.Load())
	}
}

func TestStopRequest_CancelsBeforeSend(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		StartSchedule(APISchedule{
			ScheduleName:       "cancel-test",
			ExecutionTimestamp: time.Now().Add(10 * time.Second).Unix(),
			Method:             "GET",
			TargetURL:          srv.URL,
		})
	}()

	time.Sleep(150 * time.Millisecond)

	if !StopRequest("cancel-test") {
		t.Fatal("expected StopRequest to return true")
	}

	<-done

	if hits.Load() != 0 {
		t.Fatalf("expected 0 requests after stop, got %d", hits.Load())
	}
}
