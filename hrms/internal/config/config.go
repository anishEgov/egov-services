package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	Server      ServerConfig
	Database    DatabaseConfig
	Kafka       KafkaConfig
	Services    ExternalServices
	HRMS        HRMSConfig
	MultiTenant MultiTenantConfig
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port         int    `mapstructure:"port"`
	Host         string `mapstructure:"host"`
	ContextPath  string `mapstructure:"context_path"`
	Environment  string `mapstructure:"environment"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
	IdleTimeout  int    `mapstructure:"idle_timeout"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"dbname"`
	SSLMode         string `mapstructure:"sslmode"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

// KafkaConfig holds Kafka configuration
type KafkaConfig struct {
	BootstrapServers string       `mapstructure:"bootstrap_servers"`
	ConsumerGroup    string       `mapstructure:"consumer_group"`
	Topics           KafkaTopics  `mapstructure:"topics"`
	Producer         ProducerConfig `mapstructure:"producer"`
	Consumer         ConsumerConfig `mapstructure:"consumer"`
}

// KafkaTopics holds all Kafka topic names
type KafkaTopics struct {
	SaveEmployee       string `mapstructure:"save_employee"`
	UpdateEmployee     string `mapstructure:"update_employee"`
	HRMSUpdate         string `mapstructure:"hrms_update"`
	SMSNotification    string `mapstructure:"sms_notification"`
	EmailNotification  string `mapstructure:"email_notification"`
}

// ProducerConfig holds Kafka producer configuration
type ProducerConfig struct {
	MaxRetries int  `mapstructure:"max_retries"`
	RequiredAcks int `mapstructure:"required_acks"`
	Compression string `mapstructure:"compression"`
}

// ConsumerConfig holds Kafka consumer configuration
type ConsumerConfig struct {
	SessionTimeout int  `mapstructure:"session_timeout"`
	AutoCommit     bool `mapstructure:"auto_commit"`
}

// ExternalServices holds external service URLs
type ExternalServices struct {
	User         ServiceConfig `mapstructure:"user"`
	MDMS         ServiceConfig `mapstructure:"mdms"`
	IDGen        ServiceConfig `mapstructure:"idgen"`
	Localization ServiceConfig `mapstructure:"localization"`
	FileStore    ServiceConfig `mapstructure:"filestore"`
	Boundary     ServiceConfig `mapstructure:"boundary"`
	Individual   ServiceConfig `mapstructure:"individual"`
}

// ServiceConfig holds configuration for an external service
type ServiceConfig struct {
	Host               string `mapstructure:"host"`
	CreateEndpoint     string `mapstructure:"create_endpoint"`
	UpdateEndpoint     string `mapstructure:"update_endpoint"`
	SearchEndpoint     string `mapstructure:"search_endpoint"`
	DeleteEndpoint     string `mapstructure:"delete_endpoint"`
	Timeout            int    `mapstructure:"timeout"`
}

// HRMSConfig holds HRMS-specific configuration
type HRMSConfig struct {
	DefaultPaginationLimit int      `mapstructure:"default_pagination_limit"`
	DefaultPasswordLength  int      `mapstructure:"default_password_length"`
	AutoGeneratePassword   bool     `mapstructure:"auto_generate_password"`
	PasswordSpecialChars   string   `mapstructure:"password_special_chars"`
	OpenSearchRoles        []string `mapstructure:"open_search_roles"`
	UserServiceQualifier   string   `mapstructure:"user_service_qualifier"`
	EmployeeAppLink        string   `mapstructure:"employee_app_link"`
	NotificationEnabled    bool     `mapstructure:"notification_enabled"`
	IDGenFormat            string   `mapstructure:"idgen_format"`
	IDGenName              string   `mapstructure:"idgen_name"`
}

// MultiTenantConfig holds multi-tenancy configuration
type MultiTenantConfig struct {
	Enabled                 bool   `mapstructure:"enabled"`
	ParentTenantID          string `mapstructure:"parent_tenant_id"`
	StateLevelTenantID      string `mapstructure:"state_level_tenant_id"`
	StateLevelTenantLength  int    `mapstructure:"state_level_tenant_length"`
	StateSchemaIndexPosition int   `mapstructure:"state_schema_index_position"`
}

// LoadConfig loads configuration from environment and config files
func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/egov-hrms")

	// Set defaults
	setDefaults()

	// Read from environment variables
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Read config file if exists (optional)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
		// Config file not found; rely on environment variables
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	return &config, nil
}

// setDefaults sets default configuration values
func setDefaults() {
	// Server defaults
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.context_path", "/egov-hrms")
	viper.SetDefault("server.environment", "development")
	viper.SetDefault("server.read_timeout", 60)
	viper.SetDefault("server.write_timeout", 60)
	viper.SetDefault("server.idle_timeout", 120)

	// Database defaults
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.password", "postgres")
	viper.SetDefault("database.dbname", "egov_hrms")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.max_open_conns", 100)
	viper.SetDefault("database.max_idle_conns", 10)
	viper.SetDefault("database.conn_max_lifetime", 3600)

	// Kafka defaults
	viper.SetDefault("kafka.bootstrap_servers", "localhost:9092")
	viper.SetDefault("kafka.consumer_group", "employee-group1")
	viper.SetDefault("kafka.topics.save_employee", "save-hrms-employee")
	viper.SetDefault("kafka.topics.update_employee", "update-hrms-employee")
	viper.SetDefault("kafka.topics.hrms_update", "egov-hrms-update")
	viper.SetDefault("kafka.topics.sms_notification", "egov.core.notification.sms")
	viper.SetDefault("kafka.topics.email_notification", "hrms-send-email-notification")
	viper.SetDefault("kafka.producer.max_retries", 3)
	viper.SetDefault("kafka.producer.required_acks", 1)
	viper.SetDefault("kafka.producer.compression", "snappy")
	viper.SetDefault("kafka.consumer.session_timeout", 10000)
	viper.SetDefault("kafka.consumer.auto_commit", true)

	// External services defaults
	viper.SetDefault("services.user.host", "https://dev.digit.org")
	viper.SetDefault("services.user.create_endpoint", "/user/users/_createnovalidate")
	viper.SetDefault("services.user.update_endpoint", "/user/users/_updatenovalidate")
	viper.SetDefault("services.user.search_endpoint", "/user/v1/_search")
	viper.SetDefault("services.user.timeout", 30)

	viper.SetDefault("services.mdms.host", "https://dev.digit.org")
	viper.SetDefault("services.mdms.search_endpoint", "/egov-mdms-service/v1/_search")
	viper.SetDefault("services.mdms.timeout", 30)

	viper.SetDefault("services.idgen.host", "https://dev.digit.org")
	viper.SetDefault("services.idgen.create_endpoint", "/egov-idgen/id/_generate")
	viper.SetDefault("services.idgen.timeout", 30)

	viper.SetDefault("services.boundary.host", "http://localhost:8081")
	viper.SetDefault("services.boundary.search_endpoint", "/boundary-service/boundary/_search")
	viper.SetDefault("services.boundary.timeout", 30)

	// HRMS defaults
	viper.SetDefault("hrms.default_pagination_limit", 200)
	viper.SetDefault("hrms.default_password_length", 8)
	viper.SetDefault("hrms.auto_generate_password", true)
	viper.SetDefault("hrms.password_special_chars", "@#$%")
	viper.SetDefault("hrms.open_search_roles", []string{"SUPERUSER"})
	viper.SetDefault("hrms.user_service_qualifier", "defaultUserService")
	viper.SetDefault("hrms.employee_app_link", "https://digit.org/employee/user/login")
	viper.SetDefault("hrms.notification_enabled", true)
	viper.SetDefault("hrms.idgen_format", "EMP-[city]-[SEQ_EG_HRMS_EMP_CODE]")
	viper.SetDefault("hrms.idgen_name", "hrms.employeecode")

	// Multi-tenant defaults
	viper.SetDefault("multitenant.enabled", false)
	viper.SetDefault("multitenant.parent_tenant_id", "pb")
	viper.SetDefault("multitenant.state_level_tenant_id", "default")
	viper.SetDefault("multitenant.state_level_tenant_length", 1)
	viper.SetDefault("multitenant.state_schema_index_position", 0)
}

// GetDSN returns the database connection string
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}
