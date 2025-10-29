package interaceunittest

import "fmt"

// import "fmt"

// /* -----------------------------------------
// 🧩 Exercise 1 — Logger Interface
// Goal
// Write a program where a function logs messages using an injected Logger interface.
// --------------------------------------------*/
// type Logger interface {
// 	Log(msg string)
// }

// type SimpleLog struct {
// 	Name string
// }

// func (s SimpleLog) Log(msg string) {
// 	fmt.Printf("Logger type : %s, Message : %s\n", s.Name, msg)
// }

// type AdvancedLog struct {
// 	Name string
// }

// func (a AdvancedLog) Log(msg string) {
// 	fmt.Printf("Logger type : %s, Message : %s\n", a.Name, msg)
// }

// func PrintMsg(l Logger, msg string) {
// 	l.Log(msg)
// }

// func InterfaceUnitTest() {
// 	fmt.Println("interface test")

// 	simple := SimpleLog{Name: "Simple Logger"}
// 	advance := AdvancedLog{Name: "Advance Logger"}
// 	PrintMsg(simple, "this is simple message")
// 	PrintMsg(advance, "this is advance message")
// }

func main1() {
	fmt.Println("test")
}
