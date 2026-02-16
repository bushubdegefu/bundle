package scheduler

import (
	"fmt"
	"os/exec"

	"github.com/bushubdegefu/blue-bundle/database"
	"github.com/bushubdegefu/blue-bundle/logs"
	"time"
)

func BlueInventoryLogClear() {
	// // Add a task to move to Logs Directory Every Interval, Interval to Be Provided From Configuration File
	databaseLoggerFile, _ := database.LoggerFile("blue_inventory")
	defer databaseLoggerFile.Close()
	//  App should not start
	log_file, _ := logs.Logfile("server")
	defer log_file.Close()

	error_log_file, _ := logs.Logfile("server-error")
	defer log_file.Close()

	// MoveBlueInventoryLogs()()

	err := databaseLoggerFile.Truncate(0)
	if err != nil {
		fmt.Println("Error truncating gorm logger file:", err)
	}
	lerr := log_file.Truncate(0)
	if lerr != nil {
		fmt.Println("Error truncating log file:", err)
	}
	eerr := error_log_file.Truncate(0)
	if eerr != nil {
		fmt.Println("Error truncating log file:", err)
	}

}

func MoveBlueInventoryLogs() {
	currentTime := time.Now()
	FileName := fmt.Sprintf("%v-%v-%v-%v-%v", currentTime.Year(), currentTime.Month(), currentTime.Day(), currentTime.Hour(), currentTime.Minute())
	//  make sure to replace the names of log files correctly here
	Command := fmt.Sprintf("cp blue_inventory_blue.log logs/blue_inventory_blue-%v.log", FileName)
	Command2 := fmt.Sprintf("cp blue_inventory_gorm.log logs/blue_inventory_gorm-%v.log", FileName)
	if _, err := exec.Command("bash", "-c", Command).Output(); err != nil {
		fmt.Printf("error: %v\n", err)
	}

	if _, err := exec.Command("bash", "-c", Command2).Output(); err != nil {
		fmt.Printf("error: %v\n", err)
	}
}
