package shared

import (
	"os"
)

func GetStringEnvVarOr(name string, defaultValue string) string {
	if value, exists := os.LookupEnv(name); exists {
		return value
	}
	return defaultValue
}
