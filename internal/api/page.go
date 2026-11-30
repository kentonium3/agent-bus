package api

import (
	"bytes"
	"net/http"

	"github.com/kentonium3/agent-bus/internal/status"
)

func writePage(w http.ResponseWriter, data any) error {
	var page bytes.Buffer
	if err := status.RenderPage(&page, data.(status.StatusData)); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(page.Bytes())
	return nil
}
