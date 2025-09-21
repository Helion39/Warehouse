package configs

import "github.com/spf13/viper"

type App struct {
	AppPort string `json:"app_port"`
	AppEnv  string `json:"app_env"`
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

type Supabase struct {
	URL    string `json:"url"`
	Key    string `json:"key"`
	Bucket string `json:"bucket"`
}

type Services struct {
	APIGatewayURL string `json:"api_gateway_url"`
	JWTSecretKey  string `json:"jwt_secret_key"`
	JWTIssuer     string `json:"jwt_issuer"`
}

type Config struct {
	App      App      `json:"app"`
	Psql     PsqlDB   `json:"psql"`
	Supabase Supabase `json:"supabase"`
	Services Services `json:"services"`
}

func NewConfig() *Config {
	return &Config{
		App: App{
			AppPort: viper.GetString("APP_PORT"),
			AppEnv:  viper.GetString("APP_PORT"),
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
		Supabase: Supabase{
			URL:    viper.GetString("SUPABASE_URL"),
			Key:    viper.GetString("SUPABASE_KEY"),
			Bucket: viper.GetString("SUPABASE_BUCKET"),
		},
		Services: Services{
			APIGatewayURL: viper.GetString("API_GATEWAY_URL"),
			JWTSecretKey:  viper.GetString("JWT_SECRET_KEY"),
			JWTIssuer:     viper.GetString("JWT_ISSUER"),
		},
	}
}
