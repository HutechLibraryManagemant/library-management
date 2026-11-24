package auth

import "github.com/gin-gonic/gin"

const principalKey = "principal"

// Principal là người dùng đã xác thực của request cùng tập mã quyền hiệu lực.
type Principal struct {
	UserID      int64
	Permissions map[string]struct{}
}

func (p Principal) Can(code string) bool {
	_, ok := p.Permissions[code]
	return ok
}

func SetPrincipal(c *gin.Context, p Principal) { c.Set(principalKey, p) }

func CurrentPrincipal(c *gin.Context) (Principal, bool) {
	v, ok := c.Get(principalKey)
	if !ok {
		return Principal{}, false
	}
	p, ok := v.(Principal)
	return p, ok
}
