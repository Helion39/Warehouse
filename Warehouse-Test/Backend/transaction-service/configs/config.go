package configs

import (
	"fmt"

	"github.com/spf13/viper"
)

type App struct {
	AppPort string `json:"app_port"`
	AppEnv  string `json:"app_env"`

	JwtSecretKey string `json:"jwt_secret_key"`
	JwtIssuer    string `json:"jwt_issuer"`
}

type PsqlDB struct {
	Host      string `json:"host"`
	Port      string `json:"port"`
	User      string `json:"user"`
	Password  string `json:"password"`
	DBName    string `json:"db_name"`
	DBMaxOpen int    `json:"db_max_open"`
	DBMaxIdle int    `json:"db_max_idle"`
}

type RabbitMQ struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
}

// URL returns the RabbitMQ connection string
func (r *RabbitMQ) URL() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%s/", r.User, r.Password, r.Host, r.Port)
}

type Supabase struct {
	URL    string `json:"url"`
	Key    string `json:"key"`
	Bucket string `json:"bucket"`
}

type Redis struct {
	Host string `json:"host"`
	Port string `json:"port"`
}

type Midtrans struct {
	ServerKey    string `json:"server_key"`
	ClientKey    string `json:"client_key"`
	MerchantID   string `json:"merchant_id"`
	IsProduction bool   `json:"is_production"`
}

type Config struct {
	App      App      `json:"app"`
	Psql     PsqlDB   `json:"psql"`
	RabbitMQ RabbitMQ `json:"rabbitmq"`
	Storage  Supabase `json:"storage"`
	Redis    Redis    `json:"redis"`
	Midtrans Midtrans `json:"midtrans"`
	Services Services `json:"services"`
}

type Services struct {
	ProductServiceURL string `json:"product_service_url"`
	APIGatewayURL     string `json:"api_gateway_url"`
	JWTSecretKey      string `json:"jwt_secret_key"`
	JWTIssuer         string `json:"jwt_issuer"`
}

func NewConfig() *Config {
	return &Config{
		App: App{
			AppPort: viper.GetString("APP_PORT"),
			AppEnv:  viper.GetString("APP_PORT"),

			JwtSecretKey: viper.GetString("JWT_SECRET_KEY"),
			JwtIssuer:    viper.GetString("JWT_ISSUER"),
		},
		Psql: PsqlDB{
			Host:      viper.GetString("DATABASE_HOST"),
			Port:      viper.GetString("DATABASE_PORT"),
			User:      viper.GetString("DATABASE_USER"),
			Password:  viper.GetString("DATABASE_PASSWORD"),
			DBName:    viper.GetString("DATABASE_NAME"),
			DBMaxOpen: viper.GetInt("DATABASE_MAX_OPEN_CONNECTION"),
			DBMaxIdle: viper.GetInt("DATABASE_MAX_IDLE_CONNECTION"),
		},
		RabbitMQ: RabbitMQ{
			Host:     viper.GetString("RABBITMQ_HOST"),
			Port:     viper.GetString("RABBITMQ_PORT"),
			User:     viper.GetString("RABBITMQ_USER"),
			Password: viper.GetString("RABBITMQ_PASSWORD"),
		},
		Storage: Supabase{
			URL:    viper.GetString("SUPABASE_URL"),
			Key:    viper.GetString("SUPABASE_KEY"),
			Bucket: viper.GetString("SUPABASE_BUCKET"),
		},
		Redis: Redis{
			Host: viper.GetString("REDIS_HOST"),
			Port: viper.GetString("REDIS_PORT"),
		},
		Midtrans: Midtrans{
			ServerKey:    viper.GetString("MIDTRANS_SERVER_KEY"),
			ClientKey:    viper.GetString("MIDTRANS_CLIENT_KEY"),
			MerchantID:   viper.GetString("MIDTRANS_MERCHANT_ID"),
			IsProduction: viper.GetBool("MIDTRANS_IS_PRODUCTION"),
		},
		Services: Services{
			ProductServiceURL: viper.GetString("PRODUCT_SERVICE_URL"),
			APIGatewayURL:     viper.GetString("API_GATEWAY_URL"),
			JWTSecretKey:      viper.GetString("JWT_SECRET_KEY"),
			JWTIssuer:         viper.GetString("JWT_ISSUER"),
		},
	}
}
