const { withAppBuildGradle, withAndroidManifest } = require("expo/config-plugins");

module.exports = function withReleaseSigning(config) {
  config = withAndroidManifest(config, (mod) => {
    mod.modResults.manifest.application[0].$["android:usesCleartextTraffic"] = "false";
    return mod;
  });
  return withAppBuildGradle(config, (mod) => {
    if (mod.modResults.language !== "groovy") {
      throw new Error("Update fufu release signing for this Gradle template.");
    }
    const block = `
// @generated begin fufu-release-signing
def fufuSigningNames = ['FUFU_ANDROID_KEYSTORE', 'FUFU_ANDROID_KEY_ALIAS', 'FUFU_ANDROID_STORE_PASSWORD', 'FUFU_ANDROID_KEY_PASSWORD']
def fufuSigningReady = fufuSigningNames.every { System.getenv(it) }
android {
    signingConfigs {
        fufuRelease {
            if (fufuSigningReady) {
                storeFile file(System.getenv('FUFU_ANDROID_KEYSTORE'))
                storePassword System.getenv('FUFU_ANDROID_STORE_PASSWORD')
                keyAlias System.getenv('FUFU_ANDROID_KEY_ALIAS')
                keyPassword System.getenv('FUFU_ANDROID_KEY_PASSWORD')
            }
        }
    }
    buildTypes {
        release {
            signingConfig signingConfigs.fufuRelease
        }
    }
}
gradle.taskGraph.whenReady { graph ->
    if (!fufuSigningReady && graph.allTasks.any { it.project == project && it.name.toLowerCase().contains('release') }) {
        throw new GradleException('Release signing is missing. Run scripts/build-android.ps1; never distribute a debug-signed build.')
    }
}
// @generated end fufu-release-signing
`;
    mod.modResults.contents = mod.modResults.contents.replace(
      /\n\/\/ @generated begin fufu-release-signing[\s\S]*?\/\/ @generated end fufu-release-signing\n?/g,
      "",
    ) + block;
    return mod;
  });
};
