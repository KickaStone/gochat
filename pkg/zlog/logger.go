// zap logger
package zlog

import (
	"fmt"
	"os"
	"path"
	"runtime"

	"github.com/kickastone/gochat/internal/config"
	"github.com/natefinch/lumberjack"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var logger *zap.Logger
var logPath string

// 初始化logger, 该函数在main函数之前执行
func init() {
	encoderConfig := zap.NewProductionEncoderConfig()
	// 设置日志时间格式
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	// 设置encoder=JSONEncoder
	encoder := zapcore.NewJSONEncoder(encoderConfig)
	conf := config.GetConfig()
	logPath = conf.LogPath

	// 使用支持日志轮转的文件写入器
	fileWriteSyncer := getFileLogWriter()

	// 创建zap core，将文件写入和控制台输出写入到core中
	core := zapcore.NewTee(
		zapcore.NewCore(encoder, fileWriteSyncer, zapcore.DebugLevel),            // 文件写入（支持轮转）
		zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), zapcore.DebugLevel), // 控制台输出
	)
	logger = zap.New(core)
}

func getFileLogWriter() (writeSyncer zapcore.WriteSyncer) {
	lumberJackLogger := &lumberjack.Logger{
		Filename:   logPath,
		MaxSize:    100, // 单个文件最大100M
		MaxBackups: 60,  // 多于60个日志文件后，清理较旧的日志
		MaxAge:     1,   // 一天一切割
		Compress:   false,
	}

	return zapcore.AddSync(lumberJackLogger)
}

// getCallerInfoForLog 获取调用者信息
func getCallerInfoForLog() (callerFields []zap.Field) {
	pc, file, line, ok := runtime.Caller(2) // 回溯2层，拿到写日志的调用函数信息
	if !ok {
		return
	}
	funcName := runtime.FuncForPC(pc).Name()
	funcName = path.Base(funcName)

	callerFields = append(callerFields, zap.String("func", funcName), zap.String("file", file), zap.Int("line", line))
	return
}

func Info(message string, fields ...zap.Field) {
	callerFields := getCallerInfoForLog()
	fields = append(fields, callerFields...)
	logger.Info(message, fields...)
}

func Infof(format string, args ...interface{}) {
	callerFields := getCallerInfoForLog()
	logger.Info(fmt.Sprintf(format, args...), callerFields...)
}

func Warn(message string, fields ...zap.Field) {
	callerFields := getCallerInfoForLog()
	fields = append(fields, callerFields...)
	logger.Warn(message, fields...)
}

func Warnf(format string, args ...interface{}) {
	callerFields := getCallerInfoForLog()
	logger.Warn(fmt.Sprintf(format, args...), callerFields...)
}

func Error(message string, fields ...zap.Field) {
	callerFields := getCallerInfoForLog()
	fields = append(fields, callerFields...)
	logger.Error(message, fields...)
}

func Errorf(format string, args ...interface{}) {
	callerFields := getCallerInfoForLog()
	logger.Error(fmt.Sprintf(format, args...), callerFields...)
}

func Fatal(message string, fields ...zap.Field) {
	callerFields := getCallerInfoForLog()
	fields = append(fields, callerFields...)
	logger.Fatal(message, fields...)
}

func Fatalf(format string, args ...interface{}) {
	callerFields := getCallerInfoForLog()
	logger.Fatal(fmt.Sprintf(format, args...), callerFields...)
}

func Debug(message string, fields ...zap.Field) {
	callerFields := getCallerInfoForLog()
	fields = append(fields, callerFields...)
	logger.Debug(message, fields...)
}

func Debugf(format string, args ...interface{}) {
	callerFields := getCallerInfoForLog()
	logger.Debug(fmt.Sprintf(format, args...), callerFields...)
}
