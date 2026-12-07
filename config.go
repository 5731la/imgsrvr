package main

import (
	"os"
	"strconv"
)

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func intEnvOrDefault(name string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(name))
	if err != nil {
		return fallback
	}
	return value
}

var (
	urlPrefix        = envOrDefault("URL_PREFIX", "/")
	imgHash          = 6
	sqlAcc           = envOrDefault("SQL_ACC", envOrDefault("MYSQL_USER", "imgsrvr")+":"+os.Getenv("MYSQL_PASSWORD"))
	imgStore         = envOrDefault("IMG_STORE", "/var/tmp/imgStorage/")
	baseURL          = envOrDefault("BASE_URL", "http://localhost")
	recaptchaPrivKey = os.Getenv("RECAPTCHA_PRIVATE_KEY")
	recaptchaPubKey  = os.Getenv("RECAPTCHA_PUBLIC_KEY")
	loggingLevel     = intEnvOrDefault("LOGGING_LEVEL", 2)
	fcgiAddr         = envOrDefault("FCGI_ADDR", ":9001")
)
