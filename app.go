package main

import (
	"database/sql"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http/fcgi"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/5731la/imgsrvr/internal/dbconfig"
	hasholdkeys "github.com/5731la/imgsrvr/scripts/HashOldKeys"
	"github.com/5731la/imgsrvr/server"

	"github.com/gidoBOSSftw5731/log"
	_ "github.com/go-sql-driver/mysql"
)

// createImgDir creates all image storage directories
func createImgDir(imgStore string) error {
	for f := 0; f < 16; f++ {
		for s := 0; s < 16; s++ {
			if err := os.MkdirAll(filepath.Join(imgStore, fmt.Sprintf("%x/%x", f, s)), 0755); err != nil {
				return fmt.Errorf("create image directory: %w", err)
			}
		}
	}
	fmt.Println("Finished making/Verifying the directories!")
	return nil
}

func logger() error {
	log.SetCallDepth(loggingLevel)
	switch loggingLevel {
	case 0:
		log.EnableLevel("fatal")
	case 1:
		log.EnableLevel("fatal")
		log.EnableLevel("error")
	case 2:
		log.EnableLevel("fatal")
		log.EnableLevel("error")
		log.EnableLevel("info")
	case 3:
		log.EnableLevel("fatal")
		log.EnableLevel("error")
		log.EnableLevel("info")
		log.EnableLevel("debug")
	case 4:
		log.EnableLevel("fatal")
		log.EnableLevel("error")
		log.EnableLevel("info")
		log.EnableLevel("debug")
		log.EnableLevel("trace")
	}
	//Set logging path
	if err := os.MkdirAll("log", 0755); err != nil {
		return fmt.Errorf("could not create log directory: %w", err)
	}
	logPath := path.Join("log/" + time.Now().Format("20060102"))
	logLatestPath := path.Join("log/" + "latest")
	logFile, err := os.OpenFile(logPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("couldnt open Time dependent logfile(%v): %v", logPath, err)
	}
	if err := os.Remove(logLatestPath); err != nil && !os.IsNotExist(err) {
		logFile.Close()
		return fmt.Errorf("could not remove latest log file(%v): %w", logLatestPath, err)
	}
	logLatest, err := os.OpenFile(logLatestPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		logFile.Close()
		return fmt.Errorf("couldnt open non-Time dependent logfile(%v): %v", logLatestPath, err)
	}

	mw := io.MultiWriter(os.Stdout, logFile, logLatest)
	log.SetOutput(mw)
	return nil
}

func isFlagPassed() {
	legacykeys := flag.String("fixkeys", "", "correct legacy key system")
	fmt.Println(*legacykeys)
	flag.Parse()

	found := false
	flag.Visit(func(f *flag.Flag) {
		if *legacykeys != "" {
			found = true
			fmt.Println(found)
			hasholdkeys.Run(sqlAcc)
			os.Exit(0)
		}
	})

}

// When everything gets set up, all page setup above this
func main() {
	isFlagPassed()

	fmt.Println("Starting the program.")
	if err := createImgDir(imgStore); err != nil {
		fmt.Printf("image storage setup failed: %v\n", err)
		os.Exit(1)
	}
	listener, err := net.Listen("tcp", fcgiAddr)
	if err != nil {
		fmt.Printf("FastCGI listener failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Started the listener.")
	srv := server.NewFastCGIServer(urlPrefix, imgStore, baseURL, sqlAcc, recaptchaPrivKey, recaptchaPubKey, imgHash)
	fmt.Println("Starting the fcgi.")

	// I recommend blocking 3306 in your firewall unless you use the port elsewhere.
	db, err := sql.Open("mysql", dbconfig.DSN(sqlAcc))
	if err != nil {
		fmt.Printf("could not configure database connection: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		fmt.Printf("could not connect to database: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Oi, mysql did thing")

	//Enable logging
	err = logger()
	if err != nil {
		log.Fatalf("logging setup failed: %v", err)
	}

	//Debug:
	//This prints stuff in the console so i get info, just for me
	dir, err := os.Getwd()
	if err != nil {
		log.Errorf("Error happened!!! Here, take it: %v", err)
	}
	log.Debugf("DIR: %v\n", dir)
	log.Debugf("Heres the prefix for the url, dummy: %s \n", urlPrefix)
	//end of Debug

	if err := fcgi.Serve(listener, srv); err != nil {
		log.Fatalf("FastCGI server failed: %v", err)
	}
}
