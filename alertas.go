package alertas

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/gomail.v2"
)

type ConfigEmail struct {
	Host string
	Port int
	User string
	Pass string
	From string
	To   string
}

func SendAlert(config ConfigEmail, appName string, err error) error {
	exe, errExe := os.Executable()
	if errExe != nil {
		exe = "(ruta desconocida)"
	}

	subject := fmt.Sprintf("Error Report: %s", appName)

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(
		"[%s] Error en la aplicación: %s\nEjecutable: %s\n\nDetalles:\n%v",
		timestamp, appName, exe, err,
	)

	m := gomail.NewMessage()
	m.SetHeader("From", config.From)
	m.SetHeader("To", config.To)
	m.SetHeader("Subject", subject)
	m.SetBody("text/plain", message)

	d := gomail.NewDialer(config.Host, config.Port, config.User, config.Pass)
	return d.DialAndSend(m)
}
