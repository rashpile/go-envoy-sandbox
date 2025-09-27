package filter

import (
	"log"

	"github.com/envoyproxy/envoy/contrib/golang/common/go/api"
)

// Filter is the main HTTP filter that performs API key authentication
type Filter struct {
	api.PassThroughStreamFilter

	callbacks api.FilterCallbackHandler
	config    *Config
}

// NewFilter creates a new filter instance
func NewFilter(config *Config, callbacks api.FilterCallbackHandler) *Filter {
	return &Filter{
		callbacks: callbacks,
		config:    config,
	}
}

// DecodeHeaders is called when request headers are received
func (f *Filter) DecodeHeaders(header api.RequestHeaderMap, endStream bool) api.StatusType {
	// Get the request path and determine target cluster
	path := header.Path()
	clusterName := getClusterName(f.callbacks)

	// Log basic request information
	log.Printf("Request to path: %s, cluster: %s", path, clusterName)

	// f.callbacks.ClearRouteCache()
	return api.Continue

}

// EncodeHeaders is called when response headers are being sent
// This can be used to add cookies to responses after successful auth
func (f *Filter) EncodeHeaders(header api.ResponseHeaderMap, endStream bool) api.StatusType {

	return api.Continue
}

// getClusterName extracts the target cluster name from stream info
func getClusterName(callbacks api.FilterCallbackHandler) string {
	streamInfo := callbacks.StreamInfo()
	clusterName, exists := streamInfo.UpstreamClusterName()
	if !exists {
		return ""
	}
	return clusterName
}

// FilterFactory creates a new Filter instance
func FilterFactory(c interface{}, callbacks api.FilterCallbackHandler) api.StreamFilter {
	conf, ok := c.(*Config)
	if !ok {
		panic("unexpected config type")
	}
	return NewFilter(conf, callbacks)
}
