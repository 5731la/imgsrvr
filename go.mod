module github.com/5731la/imgsrvr

go 1.26.0

require (
	github.com/bwmarrin/discordgo v0.29.0 // indirect
	github.com/gidoBOSSftw5731/log v0.0.0-20210527210830-1611311b4b64
	github.com/go-sql-driver/mysql v1.11.0
	github.com/haisum/recaptcha v0.0.0-20170327142240-7d3b8053900e
	github.com/jinzhu/configor v1.2.2 // indirect
	golang.org/x/crypto v0.60.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/5731la/log v0.0.0-20210527210830-1611311b4b64 // indirect
	github.com/BurntSushi/toml v1.2.0 // indirect
	github.com/gorilla/websocket v1.4.2 // indirect
	golang.org/x/sys v0.50.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

require (
	github.com/5731la/ProjectMoocow/tools v0.0.0-00010101000000-000000000000
	github.com/5731la/imgsrvr/server/selector/modules/ProjectMoocow/web v0.0.0-00010101000000-000000000000
)

replace github.com/5731la/imgsrvr/server/selector/modules/ProjectMoocow/web => ./server/selector/modules/ProjectMoocow/web

replace github.com/5731la/ProjectMoocow/tools => ./server/selector/modules/ProjectMoocow/tools
