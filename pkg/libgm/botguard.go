// mautrix-gmessages - A Matrix-Google Messages puppeting bridge.
// Copyright (C) 2026 Tulir Asokan
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package libgm

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.mau.fi/mautrix-gmessages/pkg/libgm/gmproto"
	"go.mau.fi/mautrix-gmessages/pkg/libgm/util"
)

//go:embed botguard.js
var botGuardJS string

var BotGuardExtractJS = strings.Replace(strings.TrimSpace(botGuardJS), "__WAA_API_KEY__", util.WaaAPIKey, 1)

func ParseBotGuardToken(raw string) (*gmproto.BotGuardToken, error) {
	var result struct {
		Token string `json:"token"`
		Salt  string `json:"salt"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, fmt.Errorf("failed to parse BotGuard token: %w", err)
	} else if result.Error != "" {
		return nil, fmt.Errorf("webview failed to create BotGuard token: %s", result.Error)
	} else if result.Token == "" || result.Salt == "" {
		return nil, errors.New("BotGuard token is empty")
	}
	return &gmproto.BotGuardToken{
		Snapshot:    result.Token,
		Salt:        []byte(result.Salt),
		UnknownInt3: 1,
	}, nil
}
