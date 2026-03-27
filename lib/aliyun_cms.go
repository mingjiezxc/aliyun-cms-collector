// This file is auto-generated, don't edit it. Thanks.
package lib

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	cms20190101 "github.com/alibabacloud-go/cms-20190101/v8/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
)

var (
	// AppConfig holds the global application configuration.
	AppConfig YamlConfig
)

// CmsMetricList represents the metrics to be collected from a specific namespace.
type CmsMetricList struct {
	Namespace  string   `yaml:"Namespace"`
	MetricName []string `yaml:"MetricName"`
}

// YamlConfig represents the structure of the configuration file.
type YamlConfig struct {
	InfluxdbUrl    string `yaml:"InfluxdbUrl"`
	InfluxdbBucket string `yaml:"InfluxdbBucket"`
	InfluxdbOrg    string `yaml:"InfluxdbOrg"`
	InfluxdbToken  string `yaml:"InfluxdbToken"`

	AccessKeySecret string `yaml:"AccessKeySecret"`
	AccessKeyId     string `yaml:"AccessKeyId"`
	HttpProxy       string `yaml:"HttpProxy"`

	AliCmsJobLine            int             `yaml:"AliCmsJobLine"`
	AliCmsTimeRange          string          `yaml:"AliCmsTimeRange"`
	AliCmsEndpoint           string          `yaml:"AliCmsEndpoint"`
	AliCmsCron               time.Duration   `yaml:"AliCmsCron"`
	AliCmsFinds              []string        `yaml:"AliCmsFinds"`
	AliCmsDescribeMetricList []CmsMetricList `yaml:"AliCmsDescribeMetricList"`
}

// https://help.aliyun.com/document_detail/163515.htm?spm=a2c4g.11186623.0.0.44d65c58onsf7F

// AliyunCMS encapsulates the Aliyun CMS client.
type AliyunCMS struct {
	Client *cms20190101.Client
}

// AliyunCMSReturn represents the response structure from Aliyun CMS.
type AliyunCMSReturn struct {
	RequestID  string `json:"RequestId"`
	Period     string `json:"Period"`
	Datapoints string `json:"Datapoints"`
	Success    bool   `json:"Success"`
}

var (
	// AliCmsDescribeMetricListChan is a channel used to queue metrics collection jobs.
	AliCmsDescribeMetricListChan = make(chan CmsMetricList, 10000)
)

// CreateClient initializes the Aliyun CMS client using AccessKey and Secret.
func (r *AliyunCMS) CreateClient() (err error) {
	aliConfig := &openapi.Config{
		AccessKeyId:     tea.String(AppConfig.AccessKeyId),
		AccessKeySecret: tea.String(AppConfig.AccessKeySecret),
		HttpProxy:       tea.String(AppConfig.HttpProxy),
		HttpsProxy:      tea.String(AppConfig.HttpProxy),
	}
	aliConfig.Endpoint = tea.String(AppConfig.AliCmsEndpoint)
	r.Client, err = cms20190101.NewClient(aliConfig)
	if err != nil {
		log.Println(err.Error())
		return
	}
	return
}

// DescribeMetricList fetches the metric list from Aliyun CMS.
func (r *AliyunCMS) DescribeMetricList(namespace string, metricName string, runtime *util.RuntimeOptions) (cmsResult *cms20190101.DescribeMetricListResponse, err error) {
	startTimeStr, endTimeStr := GetTimes2()

	describeMetricListRequest := &cms20190101.DescribeMetricListRequest{
		Namespace:  tea.String(namespace),
		MetricName: tea.String(metricName),
		StartTime:  tea.String(startTimeStr),
		EndTime:    tea.String(endTimeStr),
	}
	cmsResult, err = r.Client.DescribeMetricListWithOptions(describeMetricListRequest, runtime)
	if err != nil {
		log.Println("DescribeMetricList ", namespace, " ,", metricName, ", err: ", err.Error())
		return
	}

	return
}

// AliyunCMSAutoJob executes the metrics collection job synchronously (currently unused).
func AliyunCMSAutoJob() (err error) {
	log.Println("AliyunCMSAutoJob Start")
	var r AliyunCMS
	err = r.CreateClient()
	if err != nil {
		log.Println(err.Error())
		return
	}

	log.Println("AliyunCMSAutoJob AliCmsDescribeMetricList", AppConfig.AliCmsDescribeMetricList)
	for _, i := range AppConfig.AliCmsDescribeMetricList {
		var db Influxdb
		db.NewClient()

		for _, m := range i.MetricName {
			log.Printf(" AliyunCMSAutoJob Start, Namespace: %s, MetricName: %s ", i.Namespace, m)

			finds := make(map[string]interface{})

			dmr, err := r.DescribeMetricList(i.Namespace, m, &util.RuntimeOptions{})
			if err != nil {
				log.Println(err.Error())
				continue
			}
			jsonStr := dmr.Body.Datapoints

			var tmpData []map[string]interface{}
			json.Unmarshal([]byte(*jsonStr), &tmpData)
			for _, t := range tmpData {

				// Extract target metrics
				for _, f := range AppConfig.AliCmsFinds {
					if val, ok := t[f]; ok {
						finds[f] = val
						delete(t, f)
					}
				}

				// Extract and convert timestamp
				var tmpTime int64
				if val, ok := t["timestamp"]; ok {
					tmpTime, err = i2num(val)
					if err != nil {
						log.Printf("timestamp err ,val type: %T info: %#v, err: %s", val, t, err.Error())
						continue
					}
					delete(t, "timestamp")
				}

				tags := mapI2string(t)
				tags["MetricName"] = m

				db.AddPoint(
					i.Namespace,
					tags,
					finds,
					time.UnixMilli(tmpTime),
				)
			}
		}
		db.Done()
	}
	return
}

// AliyunCMSChanStartJob pushes all metric lists into the job channel for processing.
func AliyunCMSChanStartJob() (err error) {
	for _, i := range AppConfig.AliCmsDescribeMetricList {
		AliCmsDescribeMetricListChan <- i
	}
	return
}

// AliyunCMSChanRun continuously reads from the job channel and processes metrics.
func AliyunCMSChanRun() {
	for a := range AliCmsDescribeMetricListChan {
		AliyunCMSChanJobHandle(a)
	}
}

// AliyunCMSChanJobHandle handles a single metrics collection job with a timeout context.
func AliyunCMSChanJobHandle(a CmsMetricList) {
	ctx, cancel := context.WithTimeout(context.Background(), AppConfig.AliCmsCron*time.Second)
	defer cancel()
	resp := make(chan int, 1)

	go AliyunCMSChanJob(ctx, a, resp)

	select {
	case <-ctx.Done():
		log.Printf("AliyunCMSChanJobHandle TimeOut Namespace: %s, MetricName: %s , err: %s", a.Namespace, a.MetricName, ctx.Err())
	case <-resp:
		log.Printf("AliyunCMSChanJobHandle Done Namespace: %s, MetricName: %s ", a.Namespace, a.MetricName)
	}
}

// AliyunCMSChanJob executes the actual API calls to Aliyun CMS and pushes data to InfluxDB and Prometheus.
func AliyunCMSChanJob(ctx context.Context, i CmsMetricList, resp chan int) (err error) {
	var r AliyunCMS
	err = r.CreateClient()
	if err != nil {
		log.Println(err.Error())
		return
	}

	var db Influxdb
	db.NewClient()

	for _, m := range i.MetricName {
		finds := make(map[string]interface{})

		dmr, err := r.DescribeMetricList(i.Namespace, m, &util.RuntimeOptions{})
		if err != nil {
			log.Println("DescribeMetricList error: ", err.Error())
			continue
		}
		jsonStr := dmr.Body.Datapoints

		var tmpData []map[string]interface{}
		json.Unmarshal([]byte(*jsonStr), &tmpData)

		for _, t := range tmpData {
			// Extract target metrics
			for _, f := range AppConfig.AliCmsFinds {
				if val, ok := t[f]; ok {
					finds[f] = val
					delete(t, f)
				}
			}

			// Extract and convert timestamp
			var tmpTime int64
			if val, ok := t["timestamp"]; ok {
				tmpTime, err = i2num(val)
				if err != nil {
					log.Printf("timestamp err ,val type: %T info: %#v, err: %s", val, t, err.Error())
					continue
				}
				delete(t, "timestamp")
			}

			tags := mapI2string(t)
			tags["MetricName"] = m

			// Write to InfluxDB
			db.AddPoint(
				i.Namespace,
				tags,
				finds,
				time.UnixMilli(tmpTime),
			)

			// Write to Prometheus
			PrometheusRegistryChan <- PrometheusRegistryItem{
				Namespace: i.Namespace,
				Name:      m,
				Tags:      mapI2string(t),
				Finds:     mapI2float64(finds),
				Time:      time.UnixMilli(tmpTime),
			}
		}
	}
	db.Done()

	resp <- 0
	return
}

// Helper functions for type conversions
func mapI2string(tmpI map[string]interface{}) (tmpS map[string]string) {
	tmpS = make(map[string]string)
	for k, v := range tmpI {
		tmpStr, err := i2str(v)
		if err != nil {
			continue
		}
		tmpS[k] = tmpStr
	}
	return
}

func mapI2float64(tmpI map[string]interface{}) (tmpS map[string]float64) {
	tmpS = make(map[string]float64)
	for k, v := range tmpI {
		tmpfloat, err := i2float64(v)
		if err != nil {
			continue
		}
		tmpS[k] = tmpfloat
	}
	return
}

func i2float64(i interface{}) (float64, error) {

	switch v := i.(type) {
	case int64:
		return float64(v), nil
	case int:
		return float64(v), nil
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	case string:
		float, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, fmt.Errorf("string to float64 error: %s , %T, %v", err.Error(), v, v)
		}
		return float, nil
	default:
		return 0, fmt.Errorf("type error: %T , %v", v, v)
	}
}

func i2num(i interface{}) (int64, error) {

	switch v := i.(type) {
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	case float64:
		return int64(v), nil
	case float32:
		return int64(v), nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	default:
		return 0, fmt.Errorf("type error: %T , %v", v, v)
	}
}

func i2str(i interface{}) (string, error) {

	switch v := i.(type) {
	case int64:
		return strconv.FormatInt(v, 10), nil
	case int:
		return strconv.Itoa(v), nil
	case bool:
		return fmt.Sprintf("%t", v), nil
	case string:
		return v, nil
	default:
		return "", errors.New("type error")
	}
}

func GetTimes2() (startTimeStr string, endTimeStr string) {
	UTCTimeFormat := "2006-01-02T15:04:05Z"
	timeNow := time.Now().UTC()
	startTime, _ := time.ParseDuration(AppConfig.AliCmsTimeRange)
	startTimeStr = timeNow.Add(startTime).Format(UTCTimeFormat)
	endTimeStr = timeNow.Format(UTCTimeFormat)
	return
}
