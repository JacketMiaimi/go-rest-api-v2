// Как я понял, это просто функция ошибки через map

package sl

import "log/slog"

func Err(err error) slog.Attr {
	return slog.Attr{
		Key:   "error",
		Value: slog.StringValue(err.Error()),
	}
}

// "error": "valueError" (как работает StringValue)
