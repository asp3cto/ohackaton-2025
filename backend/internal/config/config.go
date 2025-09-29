package config

type Config struct {
	Addr  string `env:"ADDR,default=:80"`
	DBURL string `env:"DB_URL,required=true"`

	RecommsInterval       int `env:"RECOMMS_INTERVAL,default=6"`
	RecommsTopHotelsLimit int `env:"RECOMMS_TOP_HOTELS_LIMIT,default=10"`

	MinIOEndpoint string `env:"MINIO_ENDPOINT,required=true"`
	MinIOID       string `env:"MINIO_ID,required=true"`
	MinIOKey      string `env:"MINIO_KEY,required=true"`
	MinIOBucket   string `env:"MINIO_BUCKET,required=true"`
}
