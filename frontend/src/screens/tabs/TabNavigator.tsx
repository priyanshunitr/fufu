import {
  createBottomTabNavigator,
  type BottomTabBarProps,
} from "@react-navigation/bottom-tabs";
import Discover from "./discover";
import Communities from "./communities";
import Likes from "./likes";
import Chats from "./chats";
import Profile from "./profile";
const Tabs = createBottomTabNavigator();
const components = {
  discover: Discover,
  communities: Communities,
  likes: Likes,
  chats: Chats,
  profile: Profile,
};
import { Redirect } from "../../navigation";
import {
  Platform,
  View,
  Text,
  Pressable,
  ScrollView,
  useWindowDimensions,
} from "react-native";
import { Ionicons } from "@react-native-vector-icons/ionicons/static";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { colors as c } from "../../theme";
import { useAuth } from "../../features/auth/AuthProvider";
import { Brand, IconName, Loading } from "../../components/ui";
import { DatingOnboardingGate } from "../../features/dating/DatingOnboardingGate";

export default function TabNavigator() {
  const { user, loading } = useAuth();
  const { width, height } = useWindowDimensions();
  const desktop = Platform.OS === "web" && width >= 880;
  const short = height < 500;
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
        tabBar={desktop ? (props) => <Sidebar {...props} /> : undefined}
        backBehavior={Platform.OS === "web" ? "fullHistory" : "firstRoute"}
        screenOptions={{
          headerShown: false,
          tabBarPosition: desktop ? "left" : "bottom",
          tabBarLabelPosition: "below-icon",
          tabBarActiveTintColor: c.ink,
          tabBarInactiveTintColor: c.muted,
          tabBarStyle: {
            backgroundColor: c.background,
            borderTopColor: c.line,
            borderTopWidth: 1,
            height: (short ? 60 : 68) + insets.bottom,
            paddingTop: short ? 1 : 6,
            paddingBottom: Math.max(insets.bottom, short ? 1 : 6),
            elevation: 0,
          },
          tabBarLabelStyle: {
            fontSize: 12,
            lineHeight: 16,
            fontWeight: "600",
            marginTop: 2,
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
              tabBarAccessibilityLabel: t.title,
              tabBarIcon: ({ color, focused }) => (
                <View
                  style={{
                    width: 42,
                    height: short ? 26 : 30,
                    borderRadius: 11,
                    alignItems: "center",
                    justifyContent: "center",
                    backgroundColor: focused ? c.orange : "transparent",
                  }}
                >
                  <Ionicons
                    name={focused ? t.icon : t.outline}
                    color={typeof color === "string" ? color : c.muted}
                    size={22}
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

function Sidebar({ state, descriptors, navigation }: BottomTabBarProps) {
  return (
    <View
      style={{
        width: 210,
        borderRightWidth: 1,
        borderRightColor: c.line,
        backgroundColor: c.background,
      }}
    >
      <ScrollView
        accessibilityRole="tablist"
        contentContainerStyle={{
          paddingHorizontal: 16,
          paddingTop: 30,
          gap: 8,
        }}
      >
        <View style={{ paddingLeft: 12, marginBottom: 32 }}>
          <Brand />
        </View>
        {state.routes.map((route, index) => {
          const selected = state.index === index;
          const { title, tabBarIcon } = descriptors[route.key].options;
          return (
            <Pressable
              key={route.key}
              accessibilityRole="tab"
              accessibilityLabel={title}
              accessibilityState={{ selected }}
              aria-selected={selected}
              onPress={() => {
                const event = navigation.emit({
                  type: "tabPress",
                  target: route.key,
                  canPreventDefault: true,
                });
                if (!selected && !event.defaultPrevented)
                  navigation.navigate(route.name, route.params);
              }}
              onLongPress={() =>
                navigation.emit({ type: "tabLongPress", target: route.key })
              }
              style={({ pressed }) => ({
                flexDirection: "row",
                alignItems: "center",
                minHeight: 54,
                paddingHorizontal: 6,
                gap: 8,
                borderRadius: 12,
                backgroundColor: selected
                  ? c.ink
                  : pressed
                    ? c.soft
                    : "transparent",
                opacity: pressed ? 0.85 : 1,
              })}
            >
              {tabBarIcon?.({ focused: selected, color: c.ink, size: 24 })}
              <Text
                style={{
                  fontSize: 17,
                  letterSpacing: -0.3,
                  fontWeight: selected ? "700" : "500",
                  color: selected ? "white" : c.ink,
                }}
              >
                {title}
              </Text>
            </Pressable>
          );
        })}
      </ScrollView>
    </View>
  );
}
