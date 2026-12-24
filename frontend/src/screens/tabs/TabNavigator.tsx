import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import Discover from "./discover";
import Communities from "./communities";
import Chats from "./chats";
import Profile from "./profile";
const Tabs = createBottomTabNavigator();
const components = { discover: Discover, communities: Communities, chats: Chats, profile: Profile };
import { Redirect } from "../../navigation";
import { Platform, Pressable, Text, useWindowDimensions, View } from "react-native";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { colors as c } from "../../theme";
import { useAuth } from "../../features/auth/AuthProvider";
import { Brand, IconName, Loading } from "../../components/ui";
import { DatingOnboardingGate } from "../../features/dating/DatingOnboardingGate";

export default function TabNavigator() {
  const { user, loading } = useAuth();
  const insets = useSafeAreaInsets();
  const { width } = useWindowDimensions();
  const desktop = Platform.OS === "web" && width >= 880;
  if (loading) return <Loading />;
  if (!user) return <Redirect href="/sign-in" />;
  if (!user.onboarded) return <Redirect href="/onboarding" />;
  const tabs: {
    name: keyof typeof components;
    title: string;
    icon: IconName;
    outline: IconName;
  }[] = [
    {
      name: "discover",
      title: "Discover",
      icon: "flame",
      outline: "flame-outline",
    },
    {
      name: "communities",
      title: "Explore",
      icon: "grid",
      outline: "grid-outline",
    },
    {
      name: "chats",
      title: "Chats",
      icon: "chatbubbles",
      outline: "chatbubbles-outline",
    },
    {
      name: "profile",
      title: "Profile",
      icon: "person",
      outline: "person-outline",
    },
  ];
  return (
    <DatingOnboardingGate>
      <Tabs.Navigator
        tabBar={desktop ? ({ state, navigation }) => (
          <View accessibilityRole="tablist" style={{ width: 236, paddingHorizontal: 16, gap: 8, backgroundColor: c.card, borderRightColor: c.line, borderRightWidth: 1 }}>
            <View style={{ marginVertical: 28, marginLeft: 18 }}><Brand /></View>
            {tabs.map((tab) => {
              const selected = state.routes[state.index].name === tab.name;
              return (
                <Pressable
                  key={tab.name}
                  accessibilityRole="tab"
                  accessibilityLabel={tab.title}
                  accessibilityState={{ selected }}
                  onPress={() => navigation.navigate(tab.name)}
                  style={({ pressed }) => ({
                    height: 54, flexDirection: "row", alignItems: "center", gap: 16,
                    paddingHorizontal: 20, borderRadius: 28,
                    backgroundColor: selected ? c.secondaryContainer : pressed ? c.soft : "transparent",
                  })}
                >
                  <Ionicons name={selected ? tab.icon : tab.outline} size={23} color={selected ? c.primary : c.muted} />
                  <Text style={{ fontSize: 16, fontWeight: selected ? "600" : "500", color: selected ? c.ink : c.muted }}>{tab.title}</Text>
                </Pressable>
              );
            })}
          </View>
        ) : undefined}
        screenOptions={{
          headerShown: false,
          tabBarPosition: desktop ? "left" : "bottom",
          tabBarActiveTintColor: c.ink,
          tabBarInactiveTintColor: c.muted,
          tabBarStyle: {
            backgroundColor: c.surfaceContainer,
            borderTopWidth: 0,
            height: 80 + insets.bottom,
            paddingTop: 12,
            paddingBottom: Math.max(insets.bottom, 12),
            elevation: 0,
          },
          tabBarLabelStyle: {
            fontSize: 12,
            lineHeight: 16,
            fontWeight: "500",
            marginTop: 4,
          },
        }}
      >
        {tabs.map((t) => (
          <Tabs.Screen
            key={t.name}
            name={t.name}
            component={components[t.name]}
            options={{
              title: t.title,
              tabBarIcon: ({ color, focused }) => (
                <View
                  style={{
                    width: 64,
                    height: 32,
                    borderRadius: 16,
                    alignItems: "center",
                    justifyContent: "center",
                    backgroundColor: focused
                      ? c.secondaryContainer
                      : "transparent",
                  }}
                >
                  <Ionicons
                    name={focused ? t.icon : t.outline}
                    color={typeof color === "string" ? color : c.muted}
                    size={24}
                  />
                </View>
              ),
            }}
          />
        ))}
      </Tabs.Navigator>
    </DatingOnboardingGate>
  );
}
