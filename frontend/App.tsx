import {
  NavigationContainer,
  type LinkingOptions,
} from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { Platform, StatusBar } from "react-native";
import { SafeAreaProvider } from "react-native-safe-area-context";
import { AuthProvider, useAuth } from "./src/features/auth/AuthProvider";
import { Loading } from "./src/components/ui";
import {
  navigationRef,
  Redirect,
  flushNavigation,
  type RootParams,
} from "./src/navigation";
import TabNavigator from "./src/screens/tabs/TabNavigator";
import AccountScreen from "./src/screens/account";
import AdminSupportScreen from "./src/screens/admin-support";
import AdminToolsScreen from "./src/screens/admin-tools";
import AdminScreen from "./src/screens/admin";
import ChangePasswordScreen from "./src/screens/change-password";
import DatingSettingsScreen from "./src/screens/dating-settings";
import DeleteAccountScreen from "./src/screens/delete-account";
import EntryScreen from "./src/screens/EntryScreen";
import MyPostsScreen from "./src/screens/my-posts";
import MyRepliesScreen from "./src/screens/my-replies";
import NotificationSettingsScreen from "./src/screens/notification-settings";
import NotificationsScreen from "./src/screens/notifications";
import OnboardingDatingScreen from "./src/screens/onboarding-dating";
import OnboardingScreen from "./src/screens/onboarding";
import PhotosScreen from "./src/screens/photos";
import PrivacyScreen from "./src/screens/privacy";
import ReportScreen from "./src/screens/report";
import RulesScreen from "./src/screens/rules";
import SignInScreen from "./src/screens/sign-in";
import SupportScreen from "./src/screens/support";
import ChatScreen from "./src/screens/chat/ChatScreen";
import CommunityScreen from "./src/screens/community/CommunityScreen";
import DatingProfileScreen from "./src/screens/dating-profile/DatingProfileScreen";
import PostScreen from "./src/screens/post/PostScreen";
const Stack = createNativeStackNavigator<RootParams>();
const linking: LinkingOptions<RootParams> = {
  prefixes: ["fufu://"],
  config: {
    screens: {
      tabs: {
        screens: {
          discover: "discover",
          communities: "communities",
          likes: "likes",
          chats: "chats",
          profile: "profile",
        },
      },
      account: "account",
      "admin-support": "admin-support",
      "admin-tools": "admin-tools",
      admin: "admin",
      "change-password": "change-password",
      "dating-settings": "dating-settings",
      "delete-account": "delete-account",
      index: "",
      "my-posts": "my-posts",
      "my-replies": "my-replies",
      "notification-settings": "notification-settings",
      notifications: "notifications",
      "onboarding-dating": "onboarding-dating",
      onboarding: "onboarding",
      photos: "photos",
      privacy: "privacy",
      report: "report",
      rules: "rules",
      "sign-in": "sign-in",
      support: "support",
      chat: "chat/:id",
      community: "community/:id",
      "dating-profile": "dating-profile/:id",
      post: "post/:id",
    },
  },
};
function Routes() {
  const { user, loading } = useAuth();
  if (loading) return <Loading />;
  const sessionKey = user?.id ?? "guest";
  return (
    <NavigationContainer
      key={Platform.OS === "web" ? sessionKey : undefined}
      ref={navigationRef}
      onReady={flushNavigation}
      linking={linking}
      documentTitle={{ formatter: (options, route) => {
        const title = options?.title ?? route?.name?.replaceAll("-", " ");
        return title && title !== "index" ? title[0].toUpperCase() + title.slice(1) + " · fufu" : "fufu";
      } }}
    >
      <Stack.Navigator
        key={Platform.OS === "web" ? undefined : sessionKey}
        initialRouteName="index"
        screenLayout={({ route, children }) =>
          !user && !["index", "sign-in", "privacy", "rules", "support"].includes(route.name)
            ? <Redirect href="/sign-in" />
            : <>{children}</>
        }
        screenOptions={{ headerShown: false }}
      >
        <Stack.Screen name="tabs" component={TabNavigator} />
        <Stack.Screen name="account" component={AccountScreen} />
        <Stack.Screen name="admin-support" component={AdminSupportScreen} />
        <Stack.Screen name="admin-tools" component={AdminToolsScreen} />
        <Stack.Screen name="admin" component={AdminScreen} />
        <Stack.Screen name="change-password" component={ChangePasswordScreen} />
        <Stack.Screen name="dating-settings" component={DatingSettingsScreen} />
        <Stack.Screen name="delete-account" component={DeleteAccountScreen} />
        <Stack.Screen name="index" component={EntryScreen} />
        <Stack.Screen name="my-posts" component={MyPostsScreen} />
        <Stack.Screen name="my-replies" component={MyRepliesScreen} />
        <Stack.Screen name="notification-settings" component={NotificationSettingsScreen} />
        <Stack.Screen name="notifications" component={NotificationsScreen} />
        <Stack.Screen name="onboarding-dating" component={OnboardingDatingScreen} />
        <Stack.Screen name="onboarding" component={OnboardingScreen} />
        <Stack.Screen name="photos" component={PhotosScreen} />
        <Stack.Screen name="privacy" component={PrivacyScreen} />
        <Stack.Screen name="report" component={ReportScreen} />
        <Stack.Screen name="rules" component={RulesScreen} />
        <Stack.Screen name="sign-in" component={SignInScreen} />
        <Stack.Screen name="support" component={SupportScreen} />
        <Stack.Screen name="chat" component={ChatScreen} />
        <Stack.Screen name="community" component={CommunityScreen} />
        <Stack.Screen name="dating-profile" component={DatingProfileScreen} />
        <Stack.Screen name="post" component={PostScreen} />
      </Stack.Navigator>
    </NavigationContainer>
  );
}
export default function App() {
  return (
    <SafeAreaProvider>
      <AuthProvider>
        <StatusBar barStyle="dark-content" />
        <Routes />
      </AuthProvider>
    </SafeAreaProvider>
  );
}
