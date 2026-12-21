package utils

import (
	"fmt"

	"github.com/jwalton/gchalk"
)

func Info(message string) {
	fmt.Println(gchalk.WithCyan().Bold("[INFO] ") + message)
}

func Infof(format string, args ...any) {
	Info(fmt.Sprintf(format, args...))
}

func Debug(message string) {
	fmt.Println(gchalk.WithYellow().Bold("[DEBUG] ") + message)
}

func Debugf(format string, args ...any) {
	Debug(fmt.Sprintf(format, args...))
}

func Warn(message string) {
	fmt.Println(gchalk.WithYellow().Bold("[WARN] ") + message)
}

func Warnf(format string, args ...any) {
	Warn(fmt.Sprintf(format, args...))
}

func Error(message string) {
	fmt.Println(gchalk.WithRed().Bold("[ERROR] ") + message)
}

func Errorf(format string, args ...any) {
	Error(fmt.Sprintf(format, args...))
}

func Success(message string) {
	fmt.Println(gchalk.WithGreen().Bold("[SUCCESS] ") + message)
}

func Successf(format string, args ...any) {
	Success(fmt.Sprintf(format, args...))
}
