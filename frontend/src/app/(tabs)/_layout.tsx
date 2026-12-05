import { Redirect, Tabs } from "expo-router";
import { Ionicons } from "@expo/vector-icons";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { colors as c } from "../../theme";
import { useAuth } from "../../features/auth/AuthProvider";
import { IconName, Loading } from "../../components/ui";
import { DatingOnboardingGate } from "../../features/dating/DatingOnboardingGate";

export default function TabLayout() {
  const { user, loading } = useAuth();
  const insets = useSafeAreaInsets();
  if (loading) return <Loading />;
  if (!user) return <Redirect href="/sign-in" />;
  if (!user.onboarded) return <Redirect href="/onboarding" />;
  const tabs: {
    name: string;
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
      <Tabs
        screenOptions={{
          headerShown: false,
          tabBarActiveTintColor: c.primary,
          tabBarInactiveTintColor: "#8B9098",
          tabBarStyle: {
            backgroundColor: "white",
            borderTopColor: c.line,
            height: 60 + insets.bottom,
            paddingTop: 7,
            paddingBottom: Math.max(insets.bottom, 7),
            elevation: 0,
          },
          tabBarLabelStyle: { fontSize: 10, fontWeight: "600", marginTop: 2 },
        }}
      >
        {tabs.map((t) => (
          <Tabs.Screen
            key={t.name}
            name={t.name}
            options={{
              title: t.title,
              tabBarIcon: ({ color, focused }) => (
                <Ionicons
                  name={focused ? t.icon : t.outline}
                  color={typeof color === "string" ? color : c.muted}
                  size={27}
                />
              ),
            }}
          />
        ))}
      </Tabs>
    </DatingOnboardingGate>
  );
}
