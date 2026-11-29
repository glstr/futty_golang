package utils

import "github.com/gin-gonic/gin"

func BindQueryUint64(c *gin.Context, key string, def uint64) uint64 {
	raw, ok := c.GetQuery(key)
	if !ok || raw == "" {
		return def
	}
	return ToUint64(raw)
}

func ToUint64(v interface{}) uint64 {
	switch t := v.(type) {
	case int:
		if t < 0 {
			return 0
		}
		return uint64(t)
	case int64:
		if t < 0 {
			return 0
		}
		return uint64(t)
	case uint:
		return uint64(t)
	case uint64:
		return t
	case float64:
		if t < 0 {
			return 0
		}
		return uint64(t)
	case string:
		var n uint64
		for _, ch := range t {
			if ch < '0' || ch > '9' {
				return 0
			}
			n = n*10 + uint64(ch-'0')
		}
		return n
	}
	return 0
}
