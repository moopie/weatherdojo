package context

import (
	"os"
	"sync"
)

type ServiceContext struct {
	// ENV variables
	ServiceUrl       string
	PostgresUser     string
	PostgresPassword string
	PostgresHost     string
	PostgresPort     string
	PostgresDB       string
}

var instance *ServiceContext
var once sync.Once

func Instance() *ServiceContext {
	once.Do(func() {
		instance = &ServiceContext{
			ServiceUrl:       os.Getenv("SERVICE_URL"),
			PostgresUser:     os.Getenv("POSTGRES_USER"),
			PostgresPassword: os.Getenv("POSTGRES_PASSWORD"),
			PostgresHost:     os.Getenv("POSTGRES_HOST"),
			PostgresPort:     os.Getenv("POSTGRES_PORT"),
			PostgresDB:       os.Getenv("POSTGRES_DB"),
		}
	})
	return instance
}

func (c *ServiceContext) Healthcheck() bool {
	// This is a placeholder for a health check method.
	// It can be expanded to include actual health checks like database connectivity, etc.
	return c.ServiceUrl != "" &&
		c.PostgresUser != "" &&
		c.PostgresPassword != "" &&
		c.PostgresHost != "" &&
		c.PostgresPort != "" &&
		c.PostgresDB != ""
}

func (c *ServiceContext) GetPostgresConnectionString() string {
	return "host=" + c.PostgresHost +
		" user=" + c.PostgresUser +
		" password=" + c.PostgresPassword +
		" dbname=" + c.PostgresDB +
		" port=" + c.PostgresPort +
		" sslmode=disable"
}

func (c *ServiceContext) GetServiceUrl() string {
	return c.ServiceUrl
}
