package app

import (
	"context"

	storetypes "cosmossdk.io/store/types"
	upgradetypes "cosmossdk.io/x/upgrade/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
)

const UpgradeName = "v053-to-v055"

func (app *App) RegisterUpgradeHandlers() {
	app.UpgradeKeeper.SetUpgradeHandler(
		UpgradeName,
		func(ctx context.Context, _ upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
			sdk.UnwrapSDKContext(ctx).Logger().Info("running upgrade", "name", UpgradeName)

			// // Clean VersionMap from modules that aren't in the new ModuleManager. This is for v053 to v055 upgrade, where we removed some modules. If we don't do this, the migration will fail because the module is not found in the new ModuleManager.
			// for _, name := range []string{"wasm", "ibcwasm", "capability", "feeibc"} {
			// 	delete(fromVM, name)
			// }

			return app.ModuleManager.RunMigrations(ctx, app.Configurator(), fromVM)
		},
	)

	upgradeInfo, err := app.UpgradeKeeper.ReadUpgradeInfoFromDisk()
	if err != nil {
		panic(err)
	}

	if upgradeInfo.Name == UpgradeName && !app.UpgradeKeeper.IsSkipHeight(upgradeInfo.Height) {
		storeUpgrades := storetypes.StoreUpgrades{
			Deleted: []string{
				"circuit",
				"group",
				"nft",
				"protocolpool",
			},
			// Added: []string{
			// 	"epochs", // New epoch module
			// },
		}
		app.SetStoreLoader(upgradetypes.UpgradeStoreLoader(upgradeInfo.Height, &storeUpgrades))
	}
}
