package lib

import (
	"context"
	"time"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
)

type Influxdb struct {
	Api    api.WriteAPIBlocking
	Client influxdb2.Client
}

// NewClient initializes a new InfluxDB client and blocking write API.
func (db *Influxdb) NewClient() {
	client := influxdb2.NewClient(AppConfig.InfluxdbUrl, AppConfig.InfluxdbToken)
	// Get blocking write client
	db.Api = client.WriteAPIBlocking(AppConfig.InfluxdbOrg, AppConfig.InfluxdbBucket)
}

// AddPoint writes a single data point to InfluxDB.
func (db *Influxdb) AddPoint(_measurement string, tags map[string]string, finds map[string]interface{}, t time.Time) {
	p := influxdb2.NewPoint(_measurement, tags, finds, t)
	db.Api.WritePoint(context.Background(), p)
}

// Done is a placeholder for cleanup operations.
func (db *Influxdb) Done() {
	// db.Api.Flush()
	// // Ensures background processes finishes
	// err := db.Api.Errors()
	// if err != nil {
	// 	log.Printf("Error writing points to InfluxDB: %v", err)
	// }
	// db.Client.Close()
}
