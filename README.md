# strelton (Go)

Error tracking and application monitoring.

## Install

```bash
go get github.com/strelton/go
```

## Usage

```go
package main

import (
	"fmt"

	strelton "github.com/strelton/go"
)

func main() {
	strelton.Init(50)
	strelton.CaptureError("checkout failed", "/checkout")

	for _, e := range strelton.Events() {
		fmt.Println(e.Message, e.Time)
	}
}
```

## API

| Function | Purpose |
|---|---|
| `Init(n)` | Enable capture and set the buffer cap. |
| `CaptureError(message, context)` | Record an error and return the `Event`. |
| `Events()` | Return a copy of the captured buffer. |
| `Reset()` | Clear the buffer and disable capture. |

This is a placeholder release that reserves the module path. The first real
release will be published under the same name.

- Homepage: https://strelton.com
- Repository: https://github.com/strelton/go
