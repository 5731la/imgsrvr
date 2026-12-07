package dbconfig

import (
	"testing"

	"github.com/go-sql-driver/mysql"
)

func TestDSNUsesEnvironmentAndAccount(t *testing.T) {
	t.Setenv("MYSQL_HOST", "mysql")
	t.Setenv("MYSQL_PORT", "3307")
	t.Setenv("MYSQL_DATABASE", "ImgSrvrTest")

	config, err := mysql.ParseDSN(DSN("app:pa:ss@word"))
	if err != nil {
		t.Fatal(err)
	}
	if config.User != "app" || config.Passwd != "pa:ss@word" {
		t.Fatalf("unexpected credentials: user=%q password=%q", config.User, config.Passwd)
	}
	if config.Addr != "mysql:3307" || config.DBName != "ImgSrvrTest" || !config.ParseTime {
		t.Fatalf("unexpected database configuration: %+v", config)
	}
}

func TestDSNDefaults(t *testing.T) {
	t.Setenv("MYSQL_HOST", "")
	t.Setenv("MYSQL_PORT", "")
	t.Setenv("MYSQL_DATABASE", "")

	config, err := mysql.ParseDSN(DSN("app"))
	if err != nil {
		t.Fatal(err)
	}
	if config.User != "app" || config.Passwd != "" {
		t.Fatalf("unexpected credentials: user=%q password=%q", config.User, config.Passwd)
	}
	if config.Addr != "127.0.0.1:3306" || config.DBName != "ImgSrvr" {
		t.Fatalf("unexpected defaults: address=%q database=%q", config.Addr, config.DBName)
	}
}
