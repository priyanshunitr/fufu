const { withProjectBuildGradle } = require("expo/config-plugins");

module.exports = function withAndroidBuildLimits(config) {
  return withProjectBuildGradle(config, (mod) => {
    if (mod.modResults.language !== "groovy") {
      throw new Error("Update fufu build limits for this Gradle template.");
    }
    // Gradle's worker limit does not limit Ninja's C++ compiler processes.
    // Share a two-job pool between compilation and linking in every module.
    const block = `
// @generated begin fufu-native-build-limits
subprojects { subproject ->
    ['com.android.application', 'com.android.library'].each { pluginId ->
        subproject.pluginManager.withPlugin(pluginId) {
            subproject.extensions.getByName('android').defaultConfig.externalNativeBuild.cmake.arguments(
                '-DCMAKE_JOB_POOLS=fufu_native=2',
                '-DCMAKE_JOB_POOL_COMPILE=fufu_native',
                '-DCMAKE_JOB_POOL_LINK=fufu_native',
                '-DCMAKE_OBJECT_PATH_MAX=250'
            )
        }
    }
}
// @generated end fufu-native-build-limits
`;
    const contents = mod.modResults.contents.replace(
      /\n\/\/ @generated begin fufu-native-build-limits[\s\S]*?\/\/ @generated end fufu-native-build-limits\n?/g,
      "",
    );
    // React's root plugin eagerly evaluates :app, so register the callbacks first.
    const anchor = 'apply plugin: "com.facebook.react.rootproject"';
    if (!contents.includes(anchor)) {
      throw new Error("Cannot locate the React Native root plugin for build limits.");
    }
    mod.modResults.contents = contents.replace(anchor, block + "\n" + anchor);
    return mod;
  });
};
