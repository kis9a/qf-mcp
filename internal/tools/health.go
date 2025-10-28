package tools

import (
	"fmt"
)

// HealthCheck verifies Neovim connection and vim-qfhooks installation
// Returns status information without returning errors (errors are captured in result)
func (t *Tools) HealthCheck() (*HealthCheckResult, error) {
	result := &HealthCheckResult{}

	var apiInfo map[string]interface{}
	err := t.nvim.Eval("api_info()", &apiInfo)
	if err != nil {
		result.NeovimConnected = false
		result.QfHooksInstalled = false
		result.Error = fmt.Sprintf("Neovim connection failed: %v", err)
		t.logger.Error().Err(err).Msg("Health check: Neovim connection failed")
		return result, nil
	}

	result.NeovimConnected = true
	t.logger.Debug().Msg("Health check: Neovim connection successful")

	if version, ok := apiInfo["version"].(map[string]interface{}); ok {
		result.Version = make(map[string]string)
		for k, v := range version {
			result.Version[k] = fmt.Sprintf("%v", v)
		}
		t.logger.Debug().Interface("version", result.Version).Msg("Health check: Neovim version extracted")
	}

	var loaded int
	err = t.nvim.Eval("exists('g:loaded_qfhooks')", &loaded)
	if err != nil {
		result.QfHooksInstalled = false
		result.Error = fmt.Sprintf("Failed to check vim-qfhooks: %v", err)
		t.logger.Warn().Err(err).Msg("Health check: Failed to check vim-qfhooks")
		return result, nil
	}

	result.QfHooksInstalled = (loaded == 1)
	if result.QfHooksInstalled {
		t.logger.Info().Msg("Health check: vim-qfhooks plugin detected")
	} else {
		t.logger.Warn().Msg("Health check: vim-qfhooks plugin not found")
	}

	return result, nil
}

func HealthCheckInputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type":       "object",
		"properties": map[string]interface{}{},
		"required":   []string{},
	}
}
