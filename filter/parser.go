package filter

import (
	"log"

	xds "github.com/cncf/xds/go/xds/type/v3"
	"github.com/envoyproxy/envoy/contrib/golang/common/go/api"
	"google.golang.org/protobuf/types/known/anypb"
)

// Default configuration values
const (
	DefaultAPIKeyHeader     = "X-API-Key"
	DefaultAPIKeyQueryParam = "x-api-key"
	DefaultAPIKeyCookie     = "api-key"
	DefaultUsernameHeader   = "X-User-ID"
	DefaultKeysFile         = "/etc/envoy/api-keys.txt"
	DefaultCheckInterval    = 60                    // seconds
	DefaultAuthPriority     = "header,query,cookie" // Priority order for auth methods
	DefaultPermissiveMode   = false
)

// Config holds the filter configuration
type Config struct {
	APIKeyHeader     string
	APIKeyQueryParam string
}

// ClusterConfig holds configuration specific to a cluster
// type ClusterConfig struct {
// 	Exclude      bool
// 	ExcludePaths []string
// }

// Parser parses the filter configuration
type Parser struct {
}

// FilterFactory creates a new Filter instance
// func FilterFactory(c interface{}, callbacks api.FilterCallbackHandler) api.StreamFilter {
// 	conf, ok := c.(*Config)
// 	if !ok {
// 		panic("unexpected config type")
// 	}
// 	return &Filter{
// 		Callbacks: callbacks,
// 		Config:    conf,
// 	}
// }

// Parse parses the filter configuration from Envoy
func (p *Parser) Parse(any *anypb.Any, callbacks api.ConfigCallbackHandler) (interface{}, error) {
	configStruct := &xds.TypedStruct{}
	if err := any.UnmarshalTo(configStruct); err != nil {
		return nil, err
	}

	v := configStruct.Value
	conf := &Config{
		APIKeyHeader:     DefaultAPIKeyHeader,
		APIKeyQueryParam: DefaultAPIKeyQueryParam,
	}

	// Parse API key header name
	if header, ok := v.AsMap()["api_key_header"].(string); ok {
		conf.APIKeyHeader = header
	}

	// Parse API key query parameter name
	if queryParam, ok := v.AsMap()["api_key_query_param"].(string); ok {
		// Empty string is valid to disable query param authentication
		conf.APIKeyQueryParam = queryParam
	}

	log.Printf("Parsed config: API key header=%s, API key query param=%s", conf.APIKeyHeader, conf.APIKeyQueryParam)

	return conf, nil
}

// Merge merges parent and child configurations
func (p *Parser) Merge(parent interface{}, child interface{}) interface{} {
	parentConfig := parent.(*Config)
	childConfig := child.(*Config)

	// Create a new config to avoid modifying the parent
	newConfig := &Config{
		APIKeyHeader:     parentConfig.APIKeyHeader,
		APIKeyQueryParam: parentConfig.APIKeyQueryParam,
	}

	// Override with child values if specified
	if childConfig.APIKeyHeader != "" {
		newConfig.APIKeyHeader = childConfig.APIKeyHeader
	}

	if childConfig.APIKeyQueryParam != parentConfig.APIKeyQueryParam {
		// Use child query param even if it's empty (to disable query param auth)
		newConfig.APIKeyQueryParam = childConfig.APIKeyQueryParam
	}

	return newConfig
}
