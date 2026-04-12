// SPDX-License-Identifier: Apache-2.0
//
// Copyright 2025 NASD Inc. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// MainnetGenesisURL is the URL of the Noble mainnet genesis file.
const MainnetGenesisURL = "https://raw.githubusercontent.com/noble-assets/docs/main/genesis_files/mainnet/genesis.json"

// DownloadGenesisBytes downloads the genesis file from the given URL and returns its contents.
func DownloadGenesisBytes(url string) ([]byte, error) {
	resp, err := http.Get(url) //nolint:gosec
	if err != nil {
		return nil, fmt.Errorf("failed to download genesis from %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d when downloading genesis from %s", resp.StatusCode, url)
	}

	bz, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read genesis response body: %w", err)
	}

	return bz, nil
}

// mergeMainnetGenesis takes a mainnet genesis (as the base) and an auto-generated test genesis,
// and returns a merged genesis that:
//   - Preserves the mainnet genesis structure (chain ID, consensus params, original app state)
//   - Replaces staking, genutil, distribution, and slashing with test-validator state
//   - Merges auth accounts and bank balances/supply from both
//   - Injects all new module states from the auto-generated genesis
func mergeMainnetGenesis(mainnetBz []byte, autoBz []byte) ([]byte, error) {
	var mainnet, auto map[string]interface{}
	if err := json.Unmarshal(mainnetBz, &mainnet); err != nil {
		return nil, fmt.Errorf("failed to unmarshal mainnet genesis: %w", err)
	}
	if err := json.Unmarshal(autoBz, &auto); err != nil {
		return nil, fmt.Errorf("failed to unmarshal auto genesis: %w", err)
	}

	mainnetAppState, ok := mainnet["app_state"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("mainnet genesis missing app_state")
	}
	autoAppState, ok := auto["app_state"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("auto genesis missing app_state")
	}

	// Replace validator-specific module states with auto-generated state so that
	// the single test validator can produce blocks.
	for _, mod := range []string{"staking", "genutil", "distribution", "slashing"} {
		if v, ok := autoAppState[mod]; ok {
			mainnetAppState[mod] = v
		}
	}

	// Merge auth accounts: keep mainnet accounts and append test accounts.
	if err := mergeAuthAccounts(mainnetAppState, autoAppState); err != nil {
		return nil, err
	}

	// Merge bank state: combine balances and supply, and use the auto-generated
	// denom_metadata (which includes the USDC metadata required for tests).
	if err := mergeBankState(mainnetAppState, autoAppState); err != nil {
		return nil, err
	}

	// Inject new module states from the auto-generated genesis. These modules were
	// added after the original mainnet launch and are not present in the mainnet genesis.
	newModules := []string{
		"authority",
		"cctp",
		"dollar",
		"fiat-tokenfactory",
		"florin",
		"forwarding",
		"halo",
		"aura",
		"orbiter",
		"wormhole",
		"ratelimit",
	}
	for _, mod := range newModules {
		if v, ok := autoAppState[mod]; ok {
			mainnetAppState[mod] = v
		}
	}

	bz, err := json.Marshal(mainnet)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal merged genesis: %w", err)
	}
	return bz, nil
}

func mergeAuthAccounts(mainnetAppState, autoAppState map[string]interface{}) error {
	mainnetAuth, ok := mainnetAppState["auth"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("mainnet genesis missing auth module")
	}
	autoAuth, _ := autoAppState["auth"].(map[string]interface{})

	var mainnetAccounts []interface{}
	if accs, ok := mainnetAuth["accounts"].([]interface{}); ok {
		mainnetAccounts = accs
	}

	var autoAccounts []interface{}
	if autoAuth != nil {
		if accs, ok := autoAuth["accounts"].([]interface{}); ok {
			autoAccounts = accs
		}
	}

	mainnetAuth["accounts"] = append(mainnetAccounts, autoAccounts...)
	return nil
}

func mergeBankState(mainnetAppState, autoAppState map[string]interface{}) error {
	mainnetBank, ok := mainnetAppState["bank"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("mainnet genesis missing bank module")
	}
	autoBank, _ := autoAppState["bank"].(map[string]interface{})
	if autoBank == nil {
		return nil
	}

	// Merge balances from both genesis files. Addresses are always unique here:
	// the mainnet genesis contains original launch accounts while the auto-generated
	// genesis contains freshly-generated test wallets with different random addresses.
	var mainnetBalances []interface{}
	if bals, ok := mainnetBank["balances"].([]interface{}); ok {
		mainnetBalances = bals
	}
	var autoBalances []interface{}
	if bals, ok := autoBank["balances"].([]interface{}); ok {
		autoBalances = bals
	}
	mainnetBank["balances"] = append(mainnetBalances, autoBalances...)

	// Merge supply from both genesis files. The mainnet launch genesis has an empty
	// supply (supply is zero at chain launch), so concatenation produces no duplicates.
	var mainnetSupply []interface{}
	if sup, ok := mainnetBank["supply"].([]interface{}); ok {
		mainnetSupply = sup
	}
	var autoSupply []interface{}
	if sup, ok := autoBank["supply"].([]interface{}); ok {
		autoSupply = sup
	}
	mainnetBank["supply"] = append(mainnetSupply, autoSupply...)

	// Use the auto-generated denom_metadata, which includes USDC metadata needed for tests.
	if v, ok := autoBank["denom_metadata"]; ok {
		mainnetBank["denom_metadata"] = v
	}

	return nil
}
