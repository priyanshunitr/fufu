import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import Discover from "./discover";
import Communities from "./communities";
import Likes from "./likes";
import Chats from "./chats";
import Profile from "./profile";
const Tabs = createBottomTabNavigator();
const components = { discover: Discover, communities: Communities, likes: Likes, chats: Chats, profile: Profile };
import { Redirect } from "../../navigation";
import { Platform, View } from "react-native";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { colors as c } from "../../theme";
import { useAuth } from "../../features/auth/AuthProvider";
import { IconName, Loading } from "../../components/ui";
import { DatingOnboardingGate } from "../../features/dating/DatingOnboardingGate";

export default function TabNavigator() {
  const { user, loading } = useAuth();
  const insets = useSafeAreaInsets();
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
      name: "likes",
      title: "Likes",
      icon: "heart",
      outline: "heart-outline",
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
        backBehavior={Platform.OS === "web" ? "fullHistory" : "firstRoute"}
        screenOptions={{
          headerShown: false,
          tabBarLabelPosition: "below-icon",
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
