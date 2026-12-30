package middleware

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	textStr = "Plain Text"
	htmlStr = "<html><body>Hello, world</body></html>"
	jsonStr = `{"value": 2}`
)

type request struct {
	method          string
	path            string
	contentType     string
	contentEncoding string
	acceptEncoding  string
	body            string
}

type response struct {
	statusCode      int
	contentEncoding string
	body            string
}

func TestCompress(t *testing.T) {
	tests := []struct {
		name     string
		request  request
		response response
	}{
		{
			name: "compress html",
			request: request{
				method:         http.MethodGet,
				path:           "/html",
				acceptEncoding: "gzip",
			},
			response: response{
				statusCode:      200,
				contentEncoding: "gzip",
				body:            htmlStr,
			},
		},
		{
			name: "compress json",
			request: request{
				method:         http.MethodGet,
				path:           "/json",
				acceptEncoding: "gzip",
			},
			response: response{
				statusCode:      200,
				contentEncoding: "gzip",
				body:            jsonStr,
			},
		},
		{
			name: "doesn't compress text",
			request: request{
				method: http.MethodGet,
				path:   "/text",
			},
			response: response{
				statusCode: 200,
				body:       textStr,
			},
		},
		{
			name: "doesn't compress html",
			request: request{
				method: http.MethodGet,
				path:   "/html",
			},
			response: response{
				statusCode: 200,
				body:       htmlStr,
			},
		},
		{
			name: "doesn't compress json",
			request: request{
				method: http.MethodGet,
				path:   "/json",
			},
			response: response{
				statusCode: 200,
				body:       jsonStr,
			},
		},
		{
			name: "decompress json, returns compressed json",
			request: request{
				method:          http.MethodPost,
				path:            "/json",
				contentType:     "application/json",
				contentEncoding: "gzip",
				acceptEncoding:  "gzip",
				body:            jsonStr,
			},
			response: response{
				statusCode:      200,
				contentEncoding: "gzip",
				body:            jsonStr,
			},
		},
		{
			name: "decompress json, returns json",
			request: request{
				method:          http.MethodPost,
				path:            "/json",
				contentType:     "application/json",
				contentEncoding: "gzip",
				body:            jsonStr,
			},
			response: response{
				statusCode: 200,
				body:       jsonStr,
			},
		},
	}

	gin.SetMode(gin.TestMode)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := strings.NewReader(tt.request.body)
			buf := bytes.NewBuffer(nil)
			if tt.request.contentEncoding == "gzip" && tt.request.body != "" {
				zw := gzip.NewWriter(buf)
				_, err := io.Copy(zw, body)
				require.NoError(t, err)
				err = zw.Close()
				require.NoError(t, err)
			} else if tt.request.body != "" {
				_, err := io.Copy(buf, body)
				require.NoError(t, err)
			}

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.request.method, tt.request.path, buf)
			if len(tt.request.contentType) > 0 {
				req.Header.Set("Content-Type", tt.request.contentType)
			}
			if len(tt.request.contentEncoding) > 0 {
				req.Header.Set("Content-Encoding", tt.request.contentEncoding)
			}
			if len(tt.request.acceptEncoding) > 0 {
				req.Header.Set("Accept-Encoding", tt.request.acceptEncoding)
			}

			r := gin.New()
			r.Use(Compress())
			r.GET("/text", textHandler)
			r.GET("/html", htmlHandler)
			r.GET("/json", jsonHandler)
			r.POST("/json", jsonHandler)

			r.ServeHTTP(rec, req)

			result := rec.Result()

			assert.Equal(t, tt.response.statusCode, result.StatusCode)

			defer result.Body.Close()
			bodyRaw := []byte{}

			if tt.response.contentEncoding == "gzip" {
				contentEncoding := result.Header.Get("Content-Encoding")
				assert.Equal(t, tt.response.contentEncoding, contentEncoding)

				zr, err := gzip.NewReader(result.Body)
				require.NoError(t, err)
				body, err := io.ReadAll(zr)
				require.NoError(t, err)
				bodyRaw = body
			}

			if len(tt.request.acceptEncoding) == 0 {
				contentEncoding := result.Header.Get("Content-Encoding")
				assert.Empty(t, contentEncoding)

				body, err := io.ReadAll(result.Body)
				require.NoError(t, err)
				bodyRaw = body
			}

			assert.Equal(t, tt.response.body, string(bodyRaw))
		})
	}
}

func textHandler(ctx *gin.Context) {
	ctx.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(textStr))
}

func htmlHandler(ctx *gin.Context) {
	ctx.Header("Content-Type", "text/html")
	ctx.Data(http.StatusOK, "text/html; charset=utf-8", []byte(htmlStr))
}

func jsonHandler(ctx *gin.Context) {
	ctx.Data(http.StatusOK, "application/json; charset=utf-8", []byte(jsonStr))
}
