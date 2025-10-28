package nvim

import (
	"os"
	"strings"

	"github.com/kis9a/qf-mcp/internal/errors"
)

func DiscoverNeovim() (string, error) {
	addr := os.Getenv("NVIM_LISTEN_ADDRESS")
	if addr == "" {
		return "", errors.New(
			errors.ErrNeovimNotConnected,
			"no Neovim instance found: NVIM_LISTEN_ADDRESS environment variable is not set",
			nil,
		)
	}

	return ParseAddress(addr)
}

// ParseAddress validates and normalizes a Neovim address
// Supports:
//   - Unix socket paths (e.g., /tmp/nvim.sock)
//   - TCP addresses (e.g., localhost:6666, 127.0.0.1:6666)
//
// Returns normalized address or error if invalid
func ParseAddress(address string) (string, error) {
	if address == "" {
		return "", errors.New(
			errors.ErrInvalidAddress,
			"address cannot be empty",
			nil,
		)
	}

	address = strings.TrimSpace(address)

	if strings.Contains(address, ":") {
		parts := strings.Split(address, ":")
		if len(parts) != 2 {
			return "", errors.Newf(
				errors.ErrInvalidAddress,
				nil,
				"invalid TCP address format: %s (expected host:port)",
				address,
			)
		}

		host := parts[0]
		port := parts[1]

		if host == "" {
			return "", errors.New(
				errors.ErrInvalidAddress,
				"TCP address host cannot be empty",
				nil,
			)
		}

		if port == "" {
			return "", errors.New(
				errors.ErrInvalidAddress,
				"TCP address port cannot be empty",
				nil,
			)
		}

		return address, nil
	}

	if _, err := os.Stat(address); os.IsNotExist(err) {
		return "", errors.Newf(
			errors.ErrInvalidAddress,
			err,
			"Unix socket does not exist: %s",
			address,
		)
	}

	return address, nil
}
