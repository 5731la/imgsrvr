package dbconfig

import (
	"net"
	"os"
	"strings"

	"github.com/go-sql-driver/mysql"
)

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// DSN builds the database URL from the legacy "user:password" account value
// and the container-friendly MYSQL_* connection settings.
func DSN(account string) string {
	user, password, hasPassword := strings.Cut(account, ":")
	if !hasPassword {
		password = ""
	}

	config := mysql.NewConfig()
	config.User = user
	config.Passwd = password
	config.Net = "tcp"
	config.Addr = net.JoinHostPort(
		envOrDefault("MYSQL_HOST", "127.0.0.1"),
		envOrDefault("MYSQL_PORT", "3306"),
	)
	config.DBName = envOrDefault("MYSQL_DATABASE", "ImgSrvr")
	config.ParseTime = true
	return config.FormatDSN()
}
