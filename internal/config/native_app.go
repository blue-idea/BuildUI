package config

import "time"

const (
	NativeAppMarker            = ".buildui-runtime"
	NativeAppTemplate          = "react-native"
	NativeAppPackageName       = "buildui-native-app"
	NativeAppEntry             = "App.tsx"
	NativeRouterEntry          = "expo-router/entry"
	NativeRouterLayout         = "src/app/_layout.tsx"
	NativeRouterHome           = "src/app/index.tsx"
	NativeBuildAllPlatforms    = "all"
	NativeBuildPreviewPlatform = "web"
	NativeMetroWorkers         = "2"
	NativeMetroDiagnosticLimit = 8 * 1024
	NativeBundleTimeout        = 3 * time.Minute
	NativeSDKVersionsFile      = "bundledNativeModules.json"
	NativeDependencyTool       = "Expo dependencies"
	NativeWebRuntimeTool       = "Expo Web runtime"
	NativeWebProbeTimeout      = 20 * time.Second
	NativeWebProbeBudgetMS     = "3000"
	NativeWebProbeWidth        = 390
	NativeWebProbeHeight       = 844
	NativeWebProbeMessageLimit = 2000
	NativeWebProbeOutputLimit  = 64 * 1024
	NativeExpoOfflineEnv       = "EXPO_OFFLINE=1"
	NativeExpoMetroConfigEnv   = "EXPO_OVERRIDE_METRO_CONFIG"
)
