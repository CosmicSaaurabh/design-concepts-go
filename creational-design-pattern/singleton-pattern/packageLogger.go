package main

import (
	"fmt"
	"sync"
)

// define a musicLogger
type MusicLogger struct{}

var (
	once   sync.Once
	logger *MusicLogger
)

func GetLogger() *MusicLogger {
	once.Do(func() {
		logger = &MusicLogger{}
	})
	return logger
}

func (l *MusicLogger) Log(message string, log_level string) {
	fmt.Println(log_level + ":" + message)
}

func main() {
	instanc1 := GetLogger()
	instance2 := GetLogger()

	if instanc1 == instance2 {
		fmt.Println("Both instances are same")
	}

	instanc1.Log("Singleton pattern example with MusicLogger.", "INFO")
	instance2.Log("This is a warning message.", "WARN")
	instance2.Log("This is an error message.", "ERROR")
}
