package interaceunittest

import (
	"fmt"
	"os"
)

/*
	-----------------------------------------

🧩 Exercise 1 — Logger Interface
Goal
Write a program where a function logs messages using an injected Logger interface.

02. Extend your logger example to write logs into a file.

03. Error Handling Logger

04. multiple loggers
--------------------------------------------
*/
type Logger interface {
	Log(msg string) error
}

type MultiLogger struct {
	Loggers []Logger
}

type SimpleLogger struct {
	Name string
}

func (s SimpleLogger) Log(msg string) error {
	if msg == "" {
		return fmt.Errorf("simple log : empty msg")
	}
	fmt.Printf("Logger type : %s, Message : %s\n", s.Name, msg)
	return nil
}

type AdvancedLogger struct {
	Name string
}

func (a AdvancedLogger) Log(msg string) error {
	if msg == "" {
		return fmt.Errorf("advanced log : empty msg")
	}
	fmt.Printf("Logger type : %s, Message : %s\n", a.Name, msg)
	return nil
}

//new fileLogger

type FileLogger struct {
	Name string
	Path string
}

func (f FileLogger) Log(msg string) error {
	file, err := os.OpenFile(f.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	// Write to file
	if _, err := fmt.Fprintf(file, "Logger type: %s, Message: %s\n", f.Name, msg); err != nil {
		return fmt.Errorf("failed to write log: %v", err)
	}

	// Optional: also print to console
	fmt.Printf("Logger type: %s, Message: %s\n", f.Name, msg)
	return nil
}

func PrintMsg(l Logger, msg string) {
	if err := l.Log(msg); err != nil {
		fmt.Println("Log error:", err)
	}
}

func (m MultiLogger) Log(msg string) error {
	for _, logger := range m.Loggers {
		if err := logger.Log(msg); err != nil {
			// Option 1: continue logging others even if one fails
			fmt.Println("Logger error:", err)

			// Optionally, you can return immediately to stop on first error
			// return err
		}
	}
	return nil
}

func InterfaceUnitTest02() {
	fmt.Println("interface test 02")

	simple := SimpleLogger{Name: "Simple Logger"}
	advanced := AdvancedLogger{Name: "Advance Logger"}
	file := FileLogger{Name: "File Logger", Path: "app.log"}
	PrintMsg(simple, "this is simple message")
	PrintMsg(advanced, "")
	PrintMsg(file, "this is file logger")

	multi := MultiLogger{Loggers: []Logger{simple, advanced, file}}

	PrintMsg(multi, "This is a multi-logger message")
	PrintMsg(multi, "")
}
