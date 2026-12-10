package users

import "catears/ffs/lib/security"

type UserPermissions struct {
	AllowHousekeeping bool `json:"allowHousekeeping,omitempty"`
}

var adminResourceManager = security.NewResourceManager("Admin")
var adminWriteClaim = adminResourceManager.GetClaim(security.StandardAccess.Write())
