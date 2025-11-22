package logger

import (
	"go.uber.org/zap"
)

type ZapLogger struct {
	logger *zap.Logger
}

func NewZapLogger(logger *zap.Logger) *ZapLogger {
	return &ZapLogger{
		logger: logger,
	}
}

func (l *ZapLogger) Debug(msg string, args ...Field) {
	l.logger.Debug(msg, l.toZapFields(args)...)
}

func (l *ZapLogger) Info(msg string, args ...Field) {
	l.logger.Info(msg, l.toZapFields(args)...)
}

func (l *ZapLogger) Warn(msg string, args ...Field) {
	l.logger.Warn(msg, l.toZapFields(args)...)
}

func (l *ZapLogger) Error(msg string, args ...Field) {
	l.logger.Error(msg, l.toZapFields(args)...)
}

func (l *ZapLogger) toZapFields(args []Field) []zap.Field {
	res := make([]zap.Field, 0, len(args))
	for _, arg := range args {
		res = append(res, zap.Any(arg.Key, arg.Value))
	}
	return res
}

//func (l *ZapLogger) formatMsg(msg string) string {
//	pc := make([]uintptr, 10)
//	n := runtime.Callers(3, pc) // 跳过 runtime.Callers + formatMsg + Error/Info 等内部调用
//	frames := runtime.CallersFrames(pc[:n])
//
//	for {
//		frame, more := frames.Next()
//		// 忽略 logger 包内部调用
//		if !strings.Contains(frame.Function, "logger.") {
//			file := frame.File
//			//if l.root != "" {
//			//	if idx := strings.Index(file, l.root); idx >= 0 {
//			//		file = file[idx+len(l.root):]
//			//		file = strings.TrimLeft(file, "/\\")
//			//	}
//			//}
//			funcName := filepath.Base(frame.Function)
//			return fmt.Sprintf("%s:%d %s\n%s", file, frame.Line, funcName, msg)
//		}
//		if !more {
//			break
//		}
//	}
//	return msg
//}
