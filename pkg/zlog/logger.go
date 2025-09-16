// zap logger
package zlog

import (
	"fmt"
	"os"
	"path"
	"runtime"
	"time"

	"github.com/kickastone/gochat/internal/config"
	"github.com/natefinch/lumberjack"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	logTmFmtWithMS = "2006-01-02 15:04:05.000"
	logger         *zap.Logger
	logPath        string
)

// 初始化logger, 该函数在main函数之前执行
func InitLogger(conf *config.Config) {
	if conf == nil {
		InitDefaultLogger()
		return
	}
	// 设置encoder
	encoder := getCustomEncoder()
	logPath = conf.LogPath

	// 使用支持日志轮转的文件写入器
	fileWriteSyncer := getFileLogWriter()

	// 创建zap core，将文件写入和控制台输出写入到core中
	core := zapcore.NewTee(
		zapcore.NewCore(encoder, fileWriteSyncer, zapcore.DebugLevel),            // 文件写入（支持轮转）
		zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), zapcore.DebugLevel), // 控制台输出
	)
	logger = zap.New(core)
	logger.Info("logger initialized")
}

func InitDefaultLogger() {
	// 设置encoder
	encoder := getCustomEncoder()

	// 只输出到控制台
	core := zapcore.NewTee(
		zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), zapcore.DebugLevel), // 控制台输出
	)
	logger = zap.New(core)
	logger.Info("Default logger initialized")
}

func getFileLogWriter() (writeSyncer zapcore.WriteSyncer) {
	lumberJackLogger := &lumberjack.Logger{
		Filename:   logPath,
		MaxSize:    100, // 单个文件最大100M
		MaxBackups: 60,  // 多于60个日志文件后，清理较旧的日志
		MaxAge:     7,   // 最多保存7天
		Compress:   false,
	}
	return zapcore.AddSync(lumberJackLogger)
}

func getCustomEncoder() zapcore.Encoder {
	// 自定义时间输出格式
	customTimeEncoder := func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString("[" + t.Format(logTmFmtWithMS) + "]")
	}
	// 自定义日志级别显示
	customLevelEncoder := func(level zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString("[" + level.CapitalString() + "]")
	}

	// 自定义文件：行号输出项
	customCallerEncoder := func(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
		// enc.AppendString("[" + l.traceId + "]")
		enc.AppendString("[" + caller.TrimmedPath() + "]")
	}

	encoderConf := zapcore.EncoderConfig{
		CallerKey:      "caller_line", // 打印文件名和行数
		LevelKey:       "level_name",
		MessageKey:     "msg",
		TimeKey:        "ts",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeTime:     customTimeEncoder,   // 自定义时间格式
		EncodeLevel:    customLevelEncoder,  // 小写编码器
		EncodeCaller:   customCallerEncoder, // 全路径编码器
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeName:     zapcore.FullNameEncoder,
	}

	// 开启level大写染色
	encoderConf.EncodeLevel = zapcore.CapitalColorLevelEncoder
	return zapcore.NewConsoleEncoder(encoderConf)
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
