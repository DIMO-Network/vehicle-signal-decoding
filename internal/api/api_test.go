package api

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func gzipBytes(t *testing.T, n int) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, err := zw.Write(make([]byte, n))
	require.NoError(t, err)
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func TestWebAppDecompressionLimit(t *testing.T) {
	app := newWebApp(zerolog.Nop())
	app.Patch("/echo", func(c *fiber.Ctx) error {
		return c.SendString(strconv.Itoa(len(c.Body())))
	})

	t.Run("gzip body over the limit is rejected", func(t *testing.T) {
		// 0 means the server-garage default limit of 10 MiB.
		req := httptest.NewRequest(http.MethodPatch, "/echo", bytes.NewReader(gzipBytes(t, 10<<20+1)))
		req.Header.Set("Content-Encoding", "gzip")
		resp, err := app.Test(req, -1)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusRequestEntityTooLarge, resp.StatusCode)
	})

	t.Run("small gzip body is accepted", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPatch, "/echo", bytes.NewReader(gzipBytes(t, 1024)))
		req.Header.Set("Content-Encoding", "gzip")
		resp, err := app.Test(req, -1)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, "1024", string(body))
	})
}
