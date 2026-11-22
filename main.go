package main

import (
	"fmt"
	"github.com/maxpt95/gator/internal/config"
)
func main() {
	cfg, err := config.Read()	
	if err != nil {
		fmt.Println(err)
	}
	cfg.SetUser("max")
	cfgUpdated, err := config.Read()	
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(cfgUpdated)
	
}
