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

package cmd

import (
	"context"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/server"
	"github.com/noble-assets/noble/v11/jester"
	"golang.org/x/sync/errgroup"
)

// startCmdOptions returns Noble-specific StartCmdOptions for the nobled start command.
func startCmdOptions() server.StartCmdOptions {
	postSetup := func(svrCtx *server.Context, _ client.Context, _ context.Context, _ *errgroup.Group) error {
		address := svrCtx.Viper.GetString(jester.FlagGRPCAddress)
		svrCtx.Logger.Info("jester sidecar configured", "address", address)
		return nil
	}

	return server.StartCmdOptions{
		AddFlags:            addStartFlags,
		PostSetup:           postSetup,
		PostSetupStandalone: postSetup,
	}
}
