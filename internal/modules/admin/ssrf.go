package admin

import (
	"fmt"

	"github.com/yejie/voidxotv/internal/platform/remoteurl"
)

func validateConnectorURL(raw string) error { return ValidateRemoteURL(raw) }

func ValidateRemoteURL(raw string) error {
	if err := remoteurl.Validate(raw); err != nil {
		return fmt.Errorf("%w: 外部地址无效或目标网络被禁止", ErrInvalidInput)
	}
	return nil
}

func SetTrustedImportHosts(hosts []string) { remoteurl.SetTrustedHosts(hosts) }
