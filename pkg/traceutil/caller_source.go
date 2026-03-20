package traceutil

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

// Паттерны путей, которые пропускаются при поиске source (middleware, библиотеки и т.д.)
var (
	skipPatterns   = []string{"middleware", "go-libs", "runtime/", "log/slog"}
	skipPatternsMu sync.RWMutex
)

// Конфигурация среды и имени сервиса для trimPathWithoutFullSource.
// Устанавливается через Configure() при старте приложения.
var (
	cfgEnvironment string
	cfgServiceName string
	cfgMu          sync.RWMutex
)

// Configure устанавливает окружение и имя сервиса для обрезки путей в стеке.
func Configure(environment, serviceName string) {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	cfgEnvironment = environment
	cfgServiceName = serviceName
}

// SetSkipPatterns устанавливает паттерны путей для пропуска при поиске caller.
// Паттерны проверяются через strings.Contains.
func SetSkipPatterns(patterns []string) {
	skipPatternsMu.Lock()
	defer skipPatternsMu.Unlock()
	skipPatterns = patterns
}

// AddSkipPatterns добавляет паттерны к существующим.
func AddSkipPatterns(patterns ...string) {
	skipPatternsMu.Lock()
	defer skipPatternsMu.Unlock()
	skipPatterns = append(skipPatterns, patterns...)
}

// GetSkipPatterns возвращает текущие паттерны.
func GetSkipPatterns() []string {
	skipPatternsMu.RLock()
	defer skipPatternsMu.RUnlock()
	result := make([]string, len(skipPatterns))
	copy(result, skipPatterns)
	return result
}

type SourceInfo struct {
	FilePath string
	Line     int
	FuncName string
}

// CallerSourceInfo returns information about the caller of the function
func CallerSourceInfo(skip int) SourceInfo {
	pc, file, line, ok := runtime.Caller(skip)
	if !ok {
		return SourceInfo{FilePath: "unknown"}
	}

	// Get the function name
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		return SourceInfo{FilePath: "unknown"}
	}

	// Get just the function name without the package
	funcName := funcNameWithoutPackage(fn.Name())

	file = trimPathWithoutFullSource(file)

	return SourceInfo{FilePath: file, Line: line, FuncName: funcName}
}

// CallerSourceInfoFiltered ищет первый caller, путь которого не содержит skip-паттернов.
// maxDepth — максимальная глубина поиска в стеке (рекомендуется 10-20).
func CallerSourceInfoFiltered(skip, maxDepth int) SourceInfo {
	skipPatternsMu.RLock()
	patterns := skipPatterns
	skipPatternsMu.RUnlock()

	for i := skip; i < skip+maxDepth; i++ {
		pc, file, line, ok := runtime.Caller(i)
		if !ok {
			break
		}

		// Проверяем, содержит ли путь skip-паттерны
		if shouldSkipPath(file, patterns) {
			continue
		}

		fn := runtime.FuncForPC(pc)
		if fn == nil {
			continue
		}

		funcName := funcNameWithoutPackage(fn.Name())
		file = trimPathWithoutFullSource(file)

		return SourceInfo{FilePath: file, Line: line, FuncName: funcName}
	}

	// Fallback на обычный caller
	return CallerSourceInfo(skip)
}

// CallerSourceInfoWithPatterns ищет caller, пропуская указанные паттерны (не использует глобальные).
func CallerSourceInfoWithPatterns(skip, maxDepth int, patterns []string) SourceInfo {
	for i := skip; i < skip+maxDepth; i++ {
		pc, file, line, ok := runtime.Caller(i)
		if !ok {
			break
		}

		if shouldSkipPath(file, patterns) {
			continue
		}

		fn := runtime.FuncForPC(pc)
		if fn == nil {
			continue
		}

		funcName := funcNameWithoutPackage(fn.Name())
		file = trimPathWithoutFullSource(file)

		return SourceInfo{FilePath: file, Line: line, FuncName: funcName}
	}

	return CallerSourceInfo(skip)
}

func shouldSkipPath(path string, patterns []string) bool {
	for _, pattern := range patterns {
		if strings.Contains(path, pattern) {
			return true
		}
	}
	return false
}

// ConciseStack возвращает до max кадров, пропуская первые skip (включая саму функцию).
func ConciseStack(skip, max int) []string {
	// Создаём слайс на skip+max указателей
	pcs := make([]uintptr, skip+max)
	// 0: runtime.Callers, 1: conciseStack, 2: defer-функция и т.д.
	n := runtime.Callers(skip, pcs)
	frames := runtime.CallersFrames(pcs[:n])

	var result []string
	for i := 0; i < max; i++ {
		frame, more := frames.Next()
		if !more {
			break
		}

		// Можно фильтровать кадры по пути файла, чтобы убрать runtime
		if strings.Contains(frame.File, filepath.Join("src", "runtime")) {
			continue
		}

		// Формат: имя файла:номер строки имя функции
		result = append(result, fmt.Sprintf("%s:%d  %s",
			trimPathWithoutFullSource(frame.File),
			frame.Line,
			funcNameWithoutPackage(frame.Function),
		))
	}
	return result
}

func ConciseStackSlogGroupAttr(groupName string, skip, max int) slog.Attr {
	stackSlice := ConciseStack(skip, max)
	result := make([]any, len(stackSlice))
	for i, stack := range stackSlice {
		result[i] = slog.String(strconv.Itoa(i+1), stack)
	}

	return slog.Group(groupName, result...)
}

func trimPathWithoutFullSource(path string) string {
	cfgMu.RLock()
	environment := cfgEnvironment
	serviceName := cfgServiceName
	cfgMu.RUnlock()

	if environment != "local" && serviceName != "" {
		// Обрезаем путь относительно корня проекта
		if idx := strings.Index(path, serviceName); idx != -1 {
			return path[idx+len(serviceName):]
		}
	}

	return path
}

func funcNameWithoutPackage(funcName string) string {
	if idx := strings.LastIndex(funcName, "."); idx != -1 {
		return funcName[idx+1:]
	}

	return funcName
}
