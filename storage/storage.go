package storage

import (
	"filebrowser-practice/auth"
	"filebrowser-practice/settings"
	"filebrowser-practice/share"
	"filebrowser-practice/users"
)

type Storage struct {
	Users    users.Store
	Share    *share.Storage
	Auth     *auth.Storage
	Settings *settings.Storage
}
