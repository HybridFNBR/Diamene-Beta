package loosefiles

import (
	"Diamene/managers"
	"fmt"
	"os"
	"strings"

	"github.com/go-resty/resty/v2"
	"github.com/goccy/go-json"
)

var Keychain []string

// DO NOT EDIT THE FUNC NAME OR THE PACKAGE NAME OR IT WILL NOT LOAD
func CompareAndUpdateKeychain() {
	keychainFile, _ := os.ReadFile("./responses/keychain.json")
	_ = json.Unmarshal(keychainFile, &Keychain)

	response, _ := resty.New().R().Get("https://export-service.dillyapis.com/v1/aes")
	if response.StatusCode() == 200 {
		_ = json.Unmarshal(response.Body(), &dillyApiDynamicKeys)

		missingCount := 0
		keychainArray := []string{}

		for _, keys := range dillyApiDynamicKeys.DynamicKeys {
			if !strings.HasSuffix(keys.Name, ".utoc") {
				continue
			}

			exists := false
			for _, existing := range append(Keychain, keychainArray...) {
				if existing == keys.Keychain {
					exists = true
					break
				}
			}
			if exists == false {
				missingCount++
				keychainArray = append(keychainArray, keys.Keychain)

				managers.Log(fmt.Sprintf("New Keychain added: %s (%s, %d files)", keys.Name, keys.Size.Formatted, keys.FileCount))
			}
		}

		Keychain = append(Keychain, keychainArray...)
		file, _ := json.MarshalIndent(Keychain, "", "  ")
		_ = os.WriteFile("./responses/keychain.json", file, 0644)

	} else if response.StatusCode() != 200 {
		response, _ := resty.New().R().Get("https://fnapi.cbn.lol/api/v1/aeskeys")
		if response.StatusCode() == 200 {
			_ = json.Unmarshal(response.Body(), &fnapicdn)

			missingCount := 0
			keychainArray := []string{}

			for _, keys := range fnapicdn.Keys {
				if !strings.HasSuffix(keys.Name, ".utoc") {
					continue
				}

				exists := false

				for _, existing := range append(Keychain, keychainArray...) {
					if existing == keys.Keychain {
						exists = true
						break
					}
				}

				if exists == false {
					missingCount++
					keychainArray = append(keychainArray, keys.Keychain)
					managers.Log(fmt.Sprintf("New Keychain added: %s (%d files)", keys.Name, keys.FilesCount))
				}
			}

			Keychain = append(Keychain, keychainArray...)
			file, _ := json.MarshalIndent(Keychain, "", "  ")
			_ = os.WriteFile("./responses/keychain.json", file, 0644)

		} else {
			managers.Error("Unable to connect to keychain endpoints! Falling back to existing keychains on your local disk. Some assets may not be decrypted!")
		}
	}
}

var dillyApiDynamicKeys struct {
	DynamicKeys []struct {
		Name      string `json:"name"`
		Key       string `json:"key"`
		Guid      string `json:"guid"`
		Keychain  string `json:"keychain"`
		FileCount int    `json:"fileCount"`
		Size      struct {
			Raw       int    `json:"raw"`
			Formatted string `json:"formatted"`
		} `json:"size"`
	} `json:"dynamicKeys"`
}

var fnapicdn struct {
	Keys []struct {
		Name       string `json:"name"`
		Keychain   string `json:"keyChain"`
		FilesCount int    `json:"filesCount"`
	} `json:"keys"`
}

func init() {
	managers.KeychainUpdater = CompareAndUpdateKeychain
}

//Dont remove or edit this ^
