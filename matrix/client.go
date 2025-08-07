package matrix

import (
	"context"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/crypto/cryptohelper"
	"maunium.net/go/mautrix/id"
)

func NewClient(homeserver, username, accessToken, cryptoPickleKey, databasePath, deviceID string) (*mautrix.Client, error) {
	client, err := mautrix.NewClient(homeserver, "", "")
	if err != nil {
		return nil, err
	}

	client.UserID = id.UserID(username)
	client.DeviceID = id.DeviceID(deviceID)
	client.AccessToken = accessToken

	cryptoHelper, err := cryptohelper.NewCryptoHelper(client, []byte(cryptoPickleKey), databasePath)
	if err != nil {
		return nil, err
	}

	err = cryptoHelper.Init(context.TODO())
	if err != nil {
		return nil, err
	}
	client.Crypto = cryptoHelper

	return client, nil
}
