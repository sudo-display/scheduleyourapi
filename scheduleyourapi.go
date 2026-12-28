package scheduleyourapi

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

var (
	mu      sync.Mutex
	cancels = make(map[string]context.CancelFunc)
)

func apiRequest(ctx context.Context, method string, targeturl string, payload map[string]interface{}) error {
	method = strings.ToUpper(strings.TrimSpace(method))
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodDelete:
	default:
		return fmt.Errorf("unsupported HTTP method: %s", method)
	}

	var reqBody io.Reader
	if payload != nil && method != http.MethodGet {
		body, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		reqBody = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, targeturl, reqBody)
	if err != nil {
		return err
	}
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	fmt.Println("Status:", resp.StatusCode)
	return nil
}

func waitTillTimestamp(ctx context.Context, timestamp int64) error {
	target := time.Unix(timestamp, 0)
	d := time.Until(target)
	if d <= 0 {
		return ctx.Err()
	}

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type APISchedule struct {
	ExecutionTimestamp int64
	Data               map[string]interface{}
	ScheduleName       string
	TargetURL          string
	Method             string
}

func StartSchedule(schedule APISchedule) {
	ctx, cancel := context.WithCancel(context.Background())

	mu.Lock()
	if prev, exists := cancels[schedule.ScheduleName]; exists {
		prev()
	}
	cancels[schedule.ScheduleName] = cancel
	mu.Unlock()

	defer func() {
		mu.Lock()
		delete(cancels, schedule.ScheduleName)
		mu.Unlock()
		cancel()
	}()

	if err := waitTillTimestamp(ctx, schedule.ExecutionTimestamp); err != nil {
		fmt.Println("Schedule stopped:", schedule.ScheduleName)
		return
	}

	if err := apiRequest(ctx, schedule.Method, schedule.TargetURL, schedule.Data); err != nil {
		if errors.Is(err, context.Canceled) {
			fmt.Println("Request stopped:", schedule.ScheduleName)
			return
		}
		log.Println("Request error:", err)
		return
	}

	fmt.Println("API Request Sent")
}

func StopRequest(scheduleName string) bool {
	mu.Lock()
	cancel, ok := cancels[scheduleName]
	if ok {
		delete(cancels, scheduleName)
	}
	mu.Unlock()

	if !ok {
		return false
	}
	cancel()
	return true
}
