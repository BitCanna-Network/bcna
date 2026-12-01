package app

import (
	"context"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

// UpgradeName defines the on-chain upgrade name for the sample SimApp upgrade
// from v053 to v055, the default upgrade path for v0.55.x.
//
// NOTE: This upgrade defines a reference implementation of what an upgrade
// could look like when an application is migrating from Cosmos SDK version
// v0.53.x to v0.55.x in a single coordinated upgrade.
const UpgradeName = "v053-to-v055"

// storeUpgrades lists the store changes for each sample upgrade. The stores
// deleted when coming from v0.53.x belong to modules that App no longer
// mounts in v0.55.x.
var storeUpgrades = map[string]storetypes.StoreUpgrades{
	UpgradeName: {
		Deleted: []string{"circuit", "group", "nft", "protocolpool"},
	},
}

func (app App) RegisterUpgradeHandlers() {
	for name := range storeUpgrades {
		app.UpgradeKeeper.SetUpgradeHandler(
			name,
			func(ctx context.Context, _ upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
				sdk.UnwrapSDKContext(ctx).Logger().Debug("this is a debug level message to test that verbose logging mode has properly been enabled during a chain upgrade")
				return app.ModuleManager.RunMigrations(ctx, app.Configurator(), fromVM)
			},
		)
	}

	upgradeInfo, err := app.UpgradeKeeper.ReadUpgradeInfoFromDisk()
	if err != nil {
		panic(err)
	}

	upgrades, ok := storeUpgrades[upgradeInfo.Name]
	if ok && !app.UpgradeKeeper.IsSkipHeight(upgradeInfo.Height) {
		// configure store loader that checks if version == upgradeHeight and applies store upgrades
		app.SetStoreLoader(upgradetypes.UpgradeStoreLoader(upgradeInfo.Height, &upgrades))
	}
}
