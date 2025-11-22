package logger

type Logger interface {
	Debug(mes string, args ...Field)
	Info(mes string, args ...Field)
	Warn(mes string, args ...Field)
	Error(mes string, args ...Field)
}

type Field struct {
	Key   string
	Value any
}
