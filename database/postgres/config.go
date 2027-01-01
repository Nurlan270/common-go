package postgres

import "fmt"

type Config struct {
	Host         string
	Port         uint16
	Name         string
	User         string
	Password     string
	MaxOpenConns int
	MaxIdleConns int
}

func (c Config) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		c.Host, c.Port, c.User, c.Password, c.Name,
	)
}

func (c Config) GetMaxOpenConns() int {
	return c.MaxOpenConns
}

func (c Config) GetMaxIdleConns() int {
	return c.MaxIdleConns
}
