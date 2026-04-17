package sl

import (
	"log/slog"

	_ "github.com/jackc/pgx/v5/pgxpool"
)

func Err(err error) slog.Attr {
	return slog.Attr{
		Key:   "error",
		Value: slog.StringValue(err.Error()),
	}
}
