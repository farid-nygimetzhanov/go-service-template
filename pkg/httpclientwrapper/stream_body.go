package httpclientwrapper

import (
	"bufio"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
)

const defaultStreamBufferSize = 32 * 1024 // 32KB

// DecodeOptions настройки для DecodeBase64FieldTo.
type DecodeOptions struct {
	BufferSize int // Размер буфера для чтения (default: 32KB)
}

// DecodeOption функция для настройки DecodeOptions.
type DecodeOption func(*DecodeOptions)

// WithBufferSize устанавливает размер буфера для чтения.
func WithBufferSize(size int) DecodeOption {
	return func(o *DecodeOptions) {
		if size > 0 {
			o.BufferSize = size
		}
	}
}

func defaultDecodeOptions() DecodeOptions {
	return DecodeOptions{
		BufferSize: defaultStreamBufferSize,
	}
}

// CopyTo копирует содержимое стрима в writer.
// Не закрывает стрим — вызывающая сторона должна вызвать Close().
//
// Пример:
//
//	resp := client.Get(url).DoStream(ctx)
//	if resp.HasError() { return resp.Error }
//	defer resp.Close()
//	resp.Stream.CopyTo(w)
func (s *StreamBody) CopyTo(w io.Writer) (int64, error) {
	if s == nil || s.Reader == nil {
		return 0, errors.New("stream is nil or closed")
	}
	return io.Copy(w, s.Reader)
}

// DecodeBase64FieldTo находит JSON поле fieldName с base64 значением
// и декодирует его напрямую в writer без буферизации всего ответа в память.
//
// Возвращает определённый MIME-тип файла (по первым 512 байтам, magic bytes).
// Если тип не определён, возвращает "application/octet-stream".
//
// Ожидаемый формат ответа: {"fieldName":"base64data...","other":"..."}
// Метод ищет паттерн "fieldName":" в потоке и декодирует base64 до закрывающей кавычки.
//
// Не закрывает стрим — вызывающая сторона должна вызвать Close().
//
// Пример:
//
//	resp := client.Get(url).DoStream(ctx)
//	if resp.HasError() { return "", resp.Error }
//	defer resp.Close()
//	contentType, err := resp.Stream.DecodeBase64FieldTo(w, "content")
//
// С настройками:
//
//	contentType, err := resp.Stream.DecodeBase64FieldTo(w, "content",
//	    httpclientwrapper.WithBufferSize(64*1024))
func (s *StreamBody) DecodeBase64FieldTo(w io.Writer, fieldName string, opts ...DecodeOption) (contentType string, err error) {
	if s == nil || s.Reader == nil {
		return "", errors.New("stream is nil or closed")
	}

	options := defaultDecodeOptions()
	for _, opt := range opts {
		opt(&options)
	}

	buf := bufio.NewReaderSize(s.Reader, options.BufferSize)

	// Ищем "fieldName":"
	pattern := fmt.Sprintf(`"%s":"`, fieldName)
	if err := skipUntilPattern(buf, pattern); err != nil {
		return "", fmt.Errorf("field %q not found: %w", fieldName, err)
	}

	// Читаем base64 до закрывающей кавычки и декодируем на лету
	qr := &quotedStringReader{r: buf}
	decoder := base64.NewDecoder(base64.StdEncoding, qr)

	// Читаем первые 512 байт для определения MIME-типа
	header := make([]byte, 512)
	n, _ := io.ReadFull(decoder, header)

	contentType = "application/octet-stream"
	if n > 0 {
		contentType = http.DetectContentType(header[:n])
	}

	// Пишем прочитанный header
	if n > 0 {
		if _, err := w.Write(header[:n]); err != nil {
			return contentType, fmt.Errorf("write header: %w", err)
		}
	}

	// Пишем остаток
	if _, err := io.Copy(w, decoder); err != nil {
		return contentType, fmt.Errorf("decode base64: %w", err)
	}

	return contentType, nil
}

// skipUntilPattern читает байты из reader пока не найдёт pattern.
// После нахождения позиция reader будет сразу после pattern.
func skipUntilPattern(r *bufio.Reader, pattern string) error {
	p := []byte(pattern)
	matched := 0

	for {
		b, err := r.ReadByte()
		if err != nil {
			return err
		}

		switch b {
		case p[matched]:
			matched++
			if matched == len(p) {
				return nil
			}
		case p[0]:
			matched = 1
		default:
			matched = 0
		}
	}
}

// quotedStringReader читает данные из bufio.Reader до закрывающей двойной кавычки.
// Используется для потокового чтения значения JSON строки.
type quotedStringReader struct {
	r    *bufio.Reader
	done bool
}

func (q *quotedStringReader) Read(p []byte) (int, error) {
	if q.done {
		return 0, io.EOF
	}

	n := 0
	for n < len(p) {
		b, err := q.r.ReadByte()
		if err != nil {
			q.done = true
			if n > 0 {
				return n, nil
			}
			return 0, err
		}

		if b == '"' {
			q.done = true
			if n > 0 {
				return n, io.EOF
			}
			return 0, io.EOF
		}

		p[n] = b
		n++
	}
	return n, nil
}
