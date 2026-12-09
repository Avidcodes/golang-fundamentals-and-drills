package main

// import "fmt"

// type LogEntry struct {
// 	Service string
// 	Level   string
// 	Message string
// }

// func emitLogs(in chan<- LogEntry) {
// 	Logs := []LogEntry{
// 		{Service: "Streaming", Level: "INFO", Message: "Hello there"},
// 		{Service: "Printer", Level: "INFO", Message: "Hallo"},
// 		{Service: "Networking", Level: "WARN", Message: "Be Careful"},
// 		{Service: "Coding", Level: "WARN", Message: "Slow Slow"},
// 		{Service: "Archiving", Level: "ERROR", Message: "Invalid Server"},
// 		{Service: "Deleting", Level: "INFO", Message: "Not Necessary"},
// 	}

// 	for _, logEntry := range Logs {
// 		in <- logEntry
// 	}
// 	close(in)
// }

// func filterCritical(in <-chan LogEntry, out chan<- LogEntry) {

// 	for log := range in {
// 		if log.Level == "ERROR" || log.Level == "WARN" {
// 			out <- log
// 		}
// 	}

// 	close(out)
// }

// func main() {

// 	in := make(chan LogEntry)
// 	out := make(chan LogEntry)

// 	go emitLogs(in)
// 	go filterCritical(in, out)

// 	received := out

// 	criticalErrorCount := 0

// 	for log := range received {
// 		fmt.Println(log)
// 		criticalErrorCount++
// 	}
// 	fmt.Println("Total Error Count: ", criticalErrorCount)

// }
