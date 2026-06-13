package proxy

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type ServiceConfig struct {
	Name string
	URL  string
}

type ReverseProxy struct {
	proxies map[string]*httputil.ReverseProxy
}

func NewReverseProxy(services []ServiceConfig) *ReverseProxy {
	rp := &ReverseProxy{proxies: make(map[string]*httputil.ReverseProxy)}
	for _, svc := range services {
		target, err := url.Parse(svc.URL)
		if err != nil {
			log.Fatal().Err(err).Str("service", svc.Name).Msg("invalid service URL")
		}
		proxy := httputil.NewSingleHostReverseProxy(target)
		proxy.Transport = &http.Transport{
			ResponseHeaderTimeout: 30 * time.Second,
		}
		proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			log.Error().Err(err).Str("service", svc.Name).Msg("proxy error")
			w.WriteHeader(http.StatusBadGateway)
			fmt.Fprintf(w, `{"error":"service unavailable","service":"%s"}`, svc.Name)
		}
		rp.proxies[svc.Name] = proxy
	}
	return rp
}

func (rp *ReverseProxy) Handler(serviceName string) gin.HandlerFunc {
	proxy, ok := rp.proxies[serviceName]
	if !ok {
		return func(c *gin.Context) {
			c.JSON(http.StatusBadGateway, gin.H{"error": "service not configured"})
		}
	}
	return func(c *gin.Context) {
		if reqID, exists := c.Get("request_id"); exists {
			c.Request.Header.Set("X-Request-ID", fmt.Sprintf("%v", reqID))
		}
		if userID, exists := c.Get("user_id"); exists {
			c.Request.Header.Set("X-User-ID", fmt.Sprintf("%v", userID))
			c.Request.Header.Set("X-User-Email", fmt.Sprintf("%v", c.MustGet("user_email")))
			c.Request.Header.Set("X-User-Role", fmt.Sprintf("%v", c.MustGet("user_role")))
		}
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}
