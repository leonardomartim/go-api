package db

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"

	_ "github.com/lib/pq"
)

// Config contains the PostgreSQL connection settings.
type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// Connect opens and verifies a PostgreSQL connection.
func Connect(ctx context.Context, config Config) (*sql.DB, error) {
	connectionURL := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(config.User, config.Password),
		Host:   net.JoinHostPort(config.Host, config.Port),
		Path:   config.Name,
	}
	parameters := connectionURL.Query()
	parameters.Set("sslmode", config.SSLMode)
	connectionURL.RawQuery = parameters.Encode()

	connection, err := sql.Open("postgres", connectionURL.String())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := connection.PingContext(ctx); err != nil {
		connection.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return connection, nil
}
