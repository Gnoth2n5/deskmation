package nodes

import (
	"testing"

	"deskmation/internal/model"
)

func TestCatalogExposesHandlerCredentials(t *testing.T) {
	expected := map[string]string{"deskmation.postgres": "postgresAuth", "deskmation.mysql": "mysqlAuth", "deskmation.telegram": "telegramApi", "deskmation.discord": "discordWebhook", "deskmation.slack": "slackWebhook", "deskmation.emailSend": "smtp"}
	forms := map[string]bool{}
	for _, credential := range model.CredentialTypes() {
		forms[credential.Type] = true
	}
	for _, descriptor := range DefaultRegistry().ListDescriptors() {
		if credential, exists := expected[descriptor.Type]; exists {
			if len(descriptor.SupportedCredentials) != 1 || descriptor.SupportedCredentials[0] != credential {
				t.Errorf("%s must expose %s", descriptor.Type, credential)
			}
		}
		for _, credential := range descriptor.SupportedCredentials {
			if !forms[credential] {
				t.Errorf("Credential form %s is unavailable", credential)
			}
		}
	}
}
