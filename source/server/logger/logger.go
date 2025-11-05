package logger

import "log"

// Minimal logger stub used while a full logger implementation is added.
func Info(v ...interface{}) { log.Println(v...) }
