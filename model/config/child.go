package config

type Database struct {
	Type          string `json:"type" mapstructure:"type" yaml:"type"`
	SqlitePath    string `json:"sqlite_path" mapstructure:"sqlite_path" yaml:"sqlite_path"`
	MysqlHost     string `json:"mysql_host" mapstructure:"mysql_host" yaml:"mysql_host"`
	MysqlPort     string `json:"mysql_port" mapstructure:"mysql_port" yaml:"mysql_port"`
	MysqlDbname   string `json:"mysql_dbname" mapstructure:"mysql_dbname" yaml:"mysql_dbname"`
	MysqlUsername string `json:"mysql_username" mapstructure:"mysql_username" yaml:"mysql_username"`
	MysqlPassword string `json:"mysql_password" mapstructure:"mysql_password" yaml:"mysql_password"`
}

type Redis struct {
	Addr               string `json:"addr" mapstructure:"addr" yaml:"addr"`
	Password           string `json:"password" mapstructure:"password" yaml:"password"`
	DB                 int64  `json:"db" mapstructure:"db" yaml:"db"`
	LockExpiry         int64  `json:"lock_expiry" mapstructure:"lock_expiry" yaml:"lock_expiry"`
	CacheDefaultExpiry int64  `json:"cache_default_expiry" mapstructure:"cache_default_expiry" yaml:"cache_default_expiry"`
}

type Mall struct {
	Url     string `json:"url" mapstructure:"url" yaml:"url"`
	Auth    string `json:"auth" mapstructure:"auth" yaml:"auth"`
	Timeout int64  `json:"timeout" mapstructure:"timeout" yaml:"timeout"`
}

type Mcp struct {
	Auth        string   `json:"auth" mapstructure:"auth" yaml:"auth"`
	Stream      Stream   `json:"stream" mapstructure:"stream" yaml:"stream"`
	WebhookUrls []string `json:"webhook_urls" mapstructure:"webhook_urls" yaml:"webhook_urls"`
}

type Stream struct {
	Enabled bool  `json:"enabled" mapstructure:"enabled" yaml:"enabled"`
	DelayMs int64 `json:"delay_ms" mapstructure:"delay_ms" yaml:"delay_ms"`
}
