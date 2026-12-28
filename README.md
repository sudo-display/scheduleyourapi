# Schedule Your API

A lightweight Go package for scheduling HTTP API requests to execute at a specified Unix timestamp. Supports request cancellation, schedule replacement, and JSON payloads.

## Features

- Schedule HTTP requests for a specific timestamp.
- Supports `GET`, `POST`, and `DELETE` methods.
- Send JSON request payloads.
- Cancel scheduled requests before execution.
- Replace an existing schedule using the same schedule name.
- Uses Go's `context` package for cancellation.
- Thread-safe schedule management.

## Installation

```bash
go get github.com/sudo-display/scheduleyourapi
```

## Usage

Import the package:

```go
import "github.com/sudo-display/scheduleyourapi"
```

### Creating a Schedule

Use `StartSchedule()` to create and start a scheduled API request.

```go
package main

import (
    "time"

    "github.com/sudo-display/scheduleyourapi"
)

func main() {
    schedule := scheduleyourapi.APISchedule{
        ScheduleName:       "example-request",
        ExecutionTimestamp: time.Now().Add(10 * time.Second).Unix(),
        Method:             "POST",
        TargetURL:          "https://api.example.com/data",
        Data: map[string]interface{}{
            "message": "Hello from Schedule Your API",
        },
    }

    scheduleyourapi.StartSchedule(schedule)
}
```

The request will execute when the specified timestamp is reached.

### Stopping a Schedule

Use `StopRequest()` to cancel a scheduled request.

```go
stopped := scheduleyourapi.StopRequest("example-request")

if stopped {
    println("Schedule cancelled")
} else {
    println("Schedule not found")
}
```

`StopRequest()` returns:

- `true` if a matching schedule was found and cancellation was requested.
- `false` if no matching schedule exists.

### Supported HTTP Methods

| Method | JSON Payload |
|---|---|
| GET | No |
| POST | Yes |
| DELETE | Yes |

## APISchedule Structure

| Field | Type | Description |
|---|---|---|
| `ScheduleName` | `string` | Unique identifier used for cancellation and replacement. |
| `ExecutionTimestamp` | `int64` | Unix timestamp (seconds) for execution. |
| `TargetURL` | `string` | Destination API endpoint. |
| `Method` | `string` | HTTP request method. |
| `Data` | `map[string]interface{}` | Optional JSON request payload. |

## Schedule Replacement

Starting another schedule with an existing `ScheduleName` cancels the previous schedule and registers the new one.

```go
scheduleyourapi.StartSchedule(scheduleyourapi.APISchedule{
    ScheduleName:       "my-task",
    ExecutionTimestamp: time.Now().Add(30 * time.Second).Unix(),
    Method:             "GET",
    TargetURL:          "https://api.example.com/first",
})

scheduleyourapi.StartSchedule(scheduleyourapi.APISchedule{
    ScheduleName:       "my-task",
    ExecutionTimestamp: time.Now().Add(60 * time.Second).Unix(),
    Method:             "GET",
    TargetURL:          "https://api.example.com/second",
})
```

The second schedule replaces the first.

## Testing

Run the package tests using:

```bash
go test ./...
```

Run tests with the race detector:

```bash
go test -race ./...
```

The included tests cover:

- Successful scheduled HTTP requests.
- Cancellation before request execution.

## Notes

- `ExecutionTimestamp` uses Unix time in seconds.
- `StartSchedule()` is synchronous and blocks until the scheduled request executes or is cancelled. Run it in a goroutine if you need non-blocking execution.
- Schedule names should be unique per active schedule.
- Cancellation is supported both while waiting and during an HTTP request.
- HTTP response status codes are printed, but non-2xx responses are not currently treated as errors.
- The package currently uses `http.DefaultClient`.
- the execution cannot happen if the program is stopped (however it can run in background)

## License

MIT License. See [LICENSE](LICENSE) for details.
