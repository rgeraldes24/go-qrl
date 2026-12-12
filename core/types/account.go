// Copyright 2024 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package types

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"math/big"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/common/math"
)

//go:generate go run github.com/fjl/gencodec -type Account -field-override accountMarshaling -out gen_account.go

// Account represents a QRL account and its attached data.
// This type is used to specify accounts in the genesis block state, and
// is also useful for JSON encoding/decoding of accounts.
type Account struct {
	Code    []byte                                   `json:"code,omitempty"`
	Storage map[common.Hash512]common.StorageValue64 `json:"storage,omitempty"`
	Balance *big.Int                                 `json:"balance" gencodec:"required"`
	Nonce   uint64                                   `json:"nonce,omitempty"`

	// used in tests
	Seed []byte `json:"seed,omitempty"`
}

type accountMarshaling struct {
	Code    hexutil.Bytes
	Balance *math.HexOrDecimal256
	Nonce   math.HexOrDecimal64
	Storage map[storageJSON]storageValue64JSON
	Seed    hexutil.Bytes
}

// storageJSON represents a 512-bit byte array (storage key) that allows less
// than 512 bits when unmarshaling from hex.
type storageJSON common.StorageKey

func (h *storageJSON) UnmarshalText(text []byte) error {
	text = bytes.TrimPrefix(text, []byte("0x"))
	if len(text) > 128 {
		return fmt.Errorf("too many hex characters in storage key %q", text)
	}
	offset := len(h) - len(text)/2 // pad on the left
	if _, err := hex.Decode(h[offset:], text); err != nil {
		return fmt.Errorf("invalid hex storage key %q", text)
	}
	return nil
}

func (h storageJSON) MarshalText() ([]byte, error) {
	return hexutil.Bytes(h[:]).MarshalText()
}

// storageValue64JSON represents a 512-bit byte array (storage value) that
// allows less than 512 bits when unmarshaling from hex.
type storageValue64JSON common.StorageValue64

func (v *storageValue64JSON) UnmarshalText(text []byte) error {
	text = bytes.TrimPrefix(text, []byte("0x"))
	if len(text) > 128 {
		return fmt.Errorf("too many hex characters in storage value %q", text)
	}
	offset := len(v) - len(text)/2 // pad on the left
	if _, err := hex.Decode(v[offset:], text); err != nil {
		return fmt.Errorf("invalid hex storage value %q", text)
	}
	return nil
}

func (v storageValue64JSON) MarshalText() ([]byte, error) {
	return hexutil.Bytes(v[:]).MarshalText()
}

// GenesisAlloc specifies the initial state of a genesis block.
type GenesisAlloc map[common.Address]Account

func (ga *GenesisAlloc) UnmarshalJSON(data []byte) error {
	m := make(map[common.Address]Account)
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	*ga = make(GenesisAlloc)
	maps.Copy((*ga), m)
	return nil
}
