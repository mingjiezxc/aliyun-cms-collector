// This file is auto-generated, don't edit it. Thanks.
package main

import (
	"io/ioutil"
	"log"
	"time"

	"aliyun-cms-collector/lib"

	"gopkg.in/yaml.v2"
)

func init() {
	log.SetFlags(log.Lshortfile | log.LstdFlags)

	// Read and parse configuration file
	configfile, err := ioutil.ReadFile("config.yml")
	if err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}

	if err = yaml.Unmarshal(configfile, &lib.AppConfig); err != nil {
		log.Fatalf("Failed to unmarshal config file: %v", err)
	}
}

func main() {
	// Start Prometheus metrics collector and HTTP server
	go lib.PrometheusRegistryData()
	go lib.PrometheusRun()

	// Initialize worker pool for Aliyun CMS metrics collection
	for i := 0; i < lib.AppConfig.AliCmsJobLine; i++ {
		go lib.AliyunCMSChanRun()
	}

	// Periodically trigger Aliyun CMS metrics collection jobs
	for {
		if err := lib.AliyunCMSChanStartJob(); err != nil {
			log.Printf("AliyunCMSAutoJob finished with error: %v", err)
		} else {
			log.Println("AliyunCMSAutoJob finished successfully")
		}
		time.Sleep(lib.AppConfig.AliCmsCron * time.Second)
	}
}
