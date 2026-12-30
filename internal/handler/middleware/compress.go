package middleware

import (
	"compress/gzip"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/SysoevAndrey/gophermart/internal/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var allowedContentTypes map[string]struct{} = map[string]struct{}{
	"application/json": {},
	"text/html":        {},
}

type compressWriter struct {
	gin.ResponseWriter
	zw       *gzip.Writer
	compress *bool
}

func newCompressWriter(w gin.ResponseWriter) *compressWriter {
	return &compressWriter{
		ResponseWriter: w,
		zw:             gzip.NewWriter(w),
		compress:       nil,
	}
}

func (cw *compressWriter) Write(p []byte) (int, error) {
	cw.setCompressionIfNeeded()
	if !*cw.compress {
		return cw.ResponseWriter.Write(p)
	}
	return cw.zw.Write(p)
}

func (cw *compressWriter) WriteString(s string) (int, error) {
	cw.setCompressionIfNeeded()
	if !*cw.compress {
		return io.WriteString(cw.ResponseWriter, s)
	}
	return io.WriteString(cw.zw, s)
}

func (cw *compressWriter) Close() error {
	if cw.compress != nil && *cw.compress {
		return cw.zw.Close()
	}
	return nil
}

func (cw *compressWriter) setCompressionIfNeeded() {
	if cw.compress != nil {
		return
	}

	contentType := cw.ResponseWriter.Header().Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		cw.compress = new(false)
		return
	}

	_, allowed := allowedContentTypes[mediaType]
	if !allowed {
		cw.compress = new(false)
		return
	}

	cw.compress = new(true)
	cw.ResponseWriter.Header().Set("Content-Encoding", "gzip")
}

type compressReader struct {
	io.ReadCloser
	zr *gzip.Reader
}

func newCompressReader(r io.ReadCloser) (*compressReader, error) {
	zr, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}

	return &compressReader{
		ReadCloser: r,
		zr:         zr,
	}, nil
}

func (cr *compressReader) Read(p []byte) (int, error) {
	return cr.zr.Read(p)
}

func (cr *compressReader) Close() error {
	if err := cr.ReadCloser.Close(); err != nil {
		return err
	}
	return cr.zr.Close()
}

func Compress() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		acceptEncoding := ctx.Request.Header.Get("Accept-Encoding")
		supportsGzip := strings.Contains(acceptEncoding, "gzip")
		if supportsGzip {
			cw := newCompressWriter(ctx.Writer)
			defer cw.Close()
			ctx.Writer = cw
		}

		contentEncoding := ctx.Request.Header.Get("Content-Encoding")
		sendsGzip := strings.Contains(contentEncoding, "gzip")
		if sendsGzip {
			cr, err := newCompressReader(ctx.Request.Body)
			if err != nil {
				logger.Log.Info("failed to create reader", zap.Error(err))
				ctx.AbortWithStatus(http.StatusBadRequest)
				return
			}
			defer cr.Close()
			ctx.Request.Body = cr
		}

		ctx.Next()
	}
}
