package evidence

// Dependency and embedded-library versions are constants so build manifests
// can report the reviewed storage boundary without opening a database.
const (
	ModerncSQLiteModuleVersion = "v1.56.0"
	ModerncLibcModuleVersion   = "v1.74.4"
	EmbeddedSQLiteVersion      = "3.53.3"
)
