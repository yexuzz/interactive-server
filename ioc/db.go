package ioc

import (
	"fmt"
	prometheusSDK "github.com/prometheus/client_golang/prometheus"
	"github.com/spf13/viper"
	"github.com/yexuzz/interactive/internal/model"
	"github.com/yexuzz/interactive/pkg/logger"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	glogger "gorm.io/gorm/logger"
	"gorm.io/plugin/opentelemetry/tracing"
	"gorm.io/plugin/prometheus"
	"time"
)

func InitDB() *gorm.DB {
	type Config struct {
		DSN string `yaml:"dsn"`
	}
	var cfg = Config{
		DSN: "root:root@tcp(localhost:3306)/coinhub",
	}
	err := viper.UnmarshalKey("db", &cfg)
	if err != nil {
		fmt.Println(fmt.Errorf("初始化配置失败 %v, 原因 %w", cfg, err))
		panic(err)
	}
	db, err := gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{
		Logger: glogger.Default.LogMode(glogger.Info),
		//Logger: glogger.New(gormLoggerFunc(logger.Info), glogger.Config{
		//	//慢查询阈值，只有执行时间超过这个阈值，才会使用
		//	SlowThreshold:             time.Millisecond * 100,
		//	IgnoreRecordNotFoundError: true,
		//	LogLevel:                  glogger.Info,
		//}),
	})
	if err != nil {
		panic(err)
	}

	// 监控
	err = db.Use(prometheus.New(prometheus.Config{
		DBName:          "coinhub",
		RefreshInterval: 15,
		StartServer:     false,
		MetricsCollector: []prometheus.MetricsCollector{
			&prometheus.MySQL{
				VariableNames: []string{"thread_running"},
			},
		},
	}))
	if err != nil {
		panic(err)
	}
	pcb := newCallbacks()
	db.Use(pcb)
	db.Use(tracing.NewPlugin(
		tracing.WithDBSystem("cionhub"),
		tracing.WithQueryFormatter(
			func(query string) string {

				return query
			}),
		//不要记录metrics
		tracing.WithoutMetrics(),
		//不要记录查询参数
		tracing.WithoutQueryVariables(),
	))
	//pcb.registerAll(db)

	//db.Callback().Update().Before("*")
	//db.Callback().Delete().Before("*")
	//db.Callback().Query().Before("*")

	if err = model.InitTable(db); err != nil {
		panic(err)
	}

	return db
}

type Callbacks struct {
	vector *prometheusSDK.SummaryVec
}

func newCallbacks() *Callbacks {
	vector := prometheusSDK.NewSummaryVec(prometheusSDK.SummaryOpts{
		Namespace: "zgf",
		Subsystem: "coinhub",
		Name:      "gorm_query_time",
		Help:      "统计gorm的执行时间",
		ConstLabels: map[string]string{
			"db": "coinhub",
		},
		Objectives: map[float64]float64{
			0.5:   0.01,
			0.9:   0.01,
			0.99:  0.001,
			0.999: 0.0001,
		},
	},
		[]string{"type", "table"})
	prometheusSDK.MustRegister(vector)
	return &Callbacks{
		vector: vector,
	}
}

func (c *Callbacks) Name() string {
	return "prometheus_query"
}

func (c *Callbacks) Initialize(db *gorm.DB) error {
	c.registerAll(db)
	return nil
}

func (c *Callbacks) registerAll(db *gorm.DB) {
	//监控查询的时间
	err := db.Callback().Create().Before("*").Register("prometheus_create_before", c.before())
	if err != nil {
		panic(err)
	}
	err = db.Callback().Create().After("*").Register("prometheus_create_after", c.after("create"))
	if err != nil {
		panic(err)
	}

	err = db.Callback().Update().Before("*").Register("prometheus_update_before", c.before())
	if err != nil {
		panic(err)
	}
	err = db.Callback().Update().After("*").Register("prometheus_update_after", c.after("update"))
	if err != nil {
		panic(err)
	}

	err = db.Callback().Delete().Before("*").Register("prometheus_delete_before", c.before())
	if err != nil {
		panic(err)
	}
	err = db.Callback().Delete().After("*").Register("prometheus_delete_after", c.after("delete"))
	if err != nil {
		panic(err)
	}

	err = db.Callback().Raw().Before("*").Register("prometheus_raw_before", c.before())
	if err != nil {
		panic(err)
	}
	err = db.Callback().Raw().After("*").Register("prometheus_raw_after", c.after("raw"))
	if err != nil {
		panic(err)
	}

	err = db.Callback().Row().Before("*").Register("prometheus_row_before", c.before())
	if err != nil {
		panic(err)
	}
	err = db.Callback().Row().After("*").Register("prometheus_row_after", c.after("row"))
	if err != nil {
		panic(err)
	}
}

func (c *Callbacks) before() func(db *gorm.DB) {
	return func(db *gorm.DB) {
		startTime := time.Now()
		db.Set("start_time", startTime)
	}
}

func (c *Callbacks) after(typ string) func(db *gorm.DB) {
	return func(db *gorm.DB) {
		val, _ := db.Get("start_time")
		startTime, ok := val.(time.Time)
		if !ok {
			return
		}
		//上报prometheus
		table := db.Statement.Table
		if table == "" {
			table = "unknown"
		}
		c.vector.WithLabelValues(typ, table).Observe(float64(time.Since(startTime).Milliseconds()))
	}
}

type gormLoggerFunc func(msg string, fields ...logger.Field)

func (g gormLoggerFunc) Printf(msg string, args ...interface{}) {
	// 先格式化 msg
	formattedMsg := fmt.Sprintf(msg, args...)
	g(formattedMsg, logger.Field{Key: "args", Value: args})
}
