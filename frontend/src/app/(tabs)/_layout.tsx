import { Tabs } from 'expo-router';
import { Feather } from '@expo/vector-icons';
import { colors as c } from '../../theme';

export default function TabLayout() {
  return <Tabs screenOptions={{ headerShown: false, tabBarActiveTintColor: c.ink, tabBarInactiveTintColor: c.muted, tabBarStyle: { backgroundColor: c.background, borderTopColor: c.line }, tabBarLabelStyle: { fontSize: 11, fontWeight: '600' } }}>
    <Tabs.Screen name="communities" options={{ title: 'Communities', tabBarIcon: ({ color, size }) => <Feather name="users" color={typeof color === 'string' ? color : c.muted} size={size} /> }} />
    <Tabs.Screen name="discover" options={{ title: 'Discover', tabBarIcon: ({ color, size }) => <Feather name="heart" color={typeof color === 'string' ? color : c.muted} size={size} /> }} />
    <Tabs.Screen name="chats" options={{ title: 'Chats', tabBarIcon: ({ color, size }) => <Feather name="message-circle" color={typeof color === 'string' ? color : c.muted} size={size} /> }} />
    <Tabs.Screen name="profile" options={{ title: 'Profile', tabBarIcon: ({ color, size }) => <Feather name="user" color={typeof color === 'string' ? color : c.muted} size={size} /> }} />
  </Tabs>;
}
