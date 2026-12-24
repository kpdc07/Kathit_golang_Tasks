package main
import "fmt"
type Notifier interface{ Notify(message string) }

type EmailNotifier struct{ Address string }
func (e EmailNotifier) Notify(message string) {
	fmt.Println("Email to", e.Address+":", message)
}

type SMSNotifier struct{ Number string }
func (s SMSNotifier) Notify(message string) {
	fmt.Println("SMS to", s.Number+":", message)
}

func sendNotification(n Notifier, message string) { n.Notify(message) }

func main() {
	sendNotification(EmailNotifier{Address: "student@example.com"}, "Task created")
	sendNotification(SMSNotifier{Number: "0000000000"}, "Task created")
}
