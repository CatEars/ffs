package usermanager

import (
	"catears/ffs/goapp/config"
	"catears/ffs/lib/ffslog"
	"catears/ffs/lib/security"
	"catears/ffs/lib/users"
	"catears/ffs/lib/users/storage/all"
	"catears/ffs/lib/users/storage/file"
	"os"
	"path"
)

var mgr *users.UserManager = nil
var userResourceManager *security.ResourceManager = nil

var logger = ffslog.NewLogger("users")

func LetAllUsersThrough() error {
	mgr = users.NewUserManager(all.New(false))
	return mgr.Configure()
}

func initializeManager() *users.UserManager {
	usersFilePath := config.Config.UsersFile()
	fileSource := file.NewUserFromFile(os.DirFS(path.Dir(usersFilePath)), path.Base(usersFilePath))
	manager := users.NewUserManager(fileSource)
	err := manager.Configure()
	if err != nil {
		if config.Config.DevMode() {
			logger.Warnf("unable to configure users from file(s), will let everyone through since we are in DEV mode: %s", err)
			letAllThrough := all.New(false)
			manager2 := users.NewUserManager(letAllThrough)
			manager2.Configure()
			return manager2
		} else {
			logger.Warnf("WARN: Unable to configure users from file(s): %s", err)
		}
	}

	return manager
}

func UserManager() *users.UserManager {
	if mgr == nil {
		mgr = initializeManager()
	}
	return mgr
}

func UserResources() *security.ResourceManager {
	if userResourceManager == nil {
		userResourceManager = security.NewResourceManager("user")
	}
	return userResourceManager
}
