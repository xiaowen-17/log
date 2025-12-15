package log

// A LogConf is a logging config.
type LogConf struct {
	//ServiceName  string
	//Console      bool   `json:",default=false,options=[false,true]"`
	//TimeFormat   string `json:",default=2006-01-02 15:04:05"`
	//Path         string `json:",default=logs"`
	//Level        string `json:",default=debug,options=[trace,debug,warn,info,error]"`
	//Compress     bool   `json:",optional"`
	//MaxAge       int    `json:",default=30"`
	//MaxBackups   int    `json:",default=7"`
	//MaxSize      int    `json:",default=256"`
	//CallerFilter string `json:",default=/"`
	//NoColor      bool   `json:",default=true"`

	ServiceName  string `yaml:"serviceName,omitempty"`
	Console      bool   `yaml:"console,omitempty"`
	TimeFormat   string `yaml:"time_format,omitempty"`
	Path         string `yaml:"path,omitempty"`
	Level        string `yaml:"level,omitempty"`
	Compress     bool   `yaml:"compress,omitempty"`
	MaxAge       int    `yaml:"max_age,omitempty"`
	MaxBackups   int    `yaml:"max_backups,omitempty"`
	MaxSize      int    `yaml:"max_size,omitempty"`
	CallerFilter string `yaml:"callerFilter,omitempty"`
	NoColor      bool   `yaml:"noColor,omitempty"`
}
