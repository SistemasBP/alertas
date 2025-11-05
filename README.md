# Alertas

A small Go package for sending email alerts when an application encounters an error.  
Useful for background services, scripts, or automated tasks that need to notify failures automatically.

## Installation

```bash
go get github.com/SistemasBP/alertas
```

## Usage Example

```go
package main

import (
	"errors"
	"log"

	"github.com/<your-username>/alertas"
)

func main() {
	cfg := alertas.ConfigEmail{
		Host: "smtp.example.com",
		Port: 587,
		User: "user@example.com",
		Pass: "password",
		From: "alerts@example.com",
		To:   "support@example.com",
	}

	err := errors.New("simulated process failure")
	if sendErr := alertas.EnviarAlerta(cfg, "MyApp", err); sendErr != nil {
		log.Println("Failed to send alert:", sendErr)
	}
}
```

## Configuration

| Field  | Description                                                                  |
| ------ | ---------------------------------------------------------------------------- |
| `Host` | SMTP server (e.g. `smtp.gmail.com`)                                          |
| `Port` | SMTP port (usually `587` or `465`)                                           |
| `User` | Username or email account used for sending                                   |
| `Pass` | Password or app-specific token                                               |
| `From` | Sender email address                                                         |
| `To`   | Recipient email address (can contain multiple addresses separated by commas) |

## How It Works

Each call to `SendAlert` sends an email containing:

- The application name (`appName`)
- The executable path
- A timestamp
- The error details

Example email:

```
[2025-11-05 11:02:45] Error in application: MyApp
Executable: /usr/local/bin/myapp

Details:
simulated process failure
```

## Notes

- Works with any SMTP server (Gmail, Outlook, custom mail servers, etc.)
- Minimal dependencies, uses `gopkg.in/gomail.v2`
- Safe for use in background or concurrent processes

## License

MIT © Business Parts
