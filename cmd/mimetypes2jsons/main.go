package main

import (
	"log/slog"

	mj "github.com/takanoriyanagitani/go-mimetypes2jsons"
)

func main() {
	err := mj.StdinToLinesToParsedToJSONToStdout()
	if nil != err {
		slog.Error("unexpected error", "detail", err.Error())
	}
}
